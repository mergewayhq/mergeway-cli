package mcp

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/mergewayhq/mergeway-cli/internal/config"
	"github.com/mergewayhq/mergeway-cli/internal/workspace"
)

var (
	ErrWorkspaceRequired = errors.New("mcp: workspace selection required")
	ErrUnknownWorkspace  = errors.New("mcp: unknown workspace")
)

// WorkspaceRoot defines a configured workspace and the directory eligible for discovery.
type WorkspaceRoot struct {
	Name string
	Path string
}

// WorkspaceInfo identifies a workspace exposed by the server.
type WorkspaceInfo struct {
	Name       string `json:"name"`
	Root       string `json:"root"`
	ConfigPath string `json:"config_path"`
}

type registeredWorkspace struct {
	info    WorkspaceInfo
	service *Service
}

// Registry holds independent workspace services and their configured discovery roots.
type Registry struct {
	mu         sync.RWMutex
	roots      []WorkspaceRoot
	allowed    []string
	workspaces map[string]registeredWorkspace
}

// NewRegistry validates the configured roots and optionally discovers nested workspaces.
func NewRegistry(ctx context.Context, roots []WorkspaceRoot, allowed []string, discover bool) (*Registry, error) {
	r := &Registry{roots: make([]WorkspaceRoot, 0, len(roots))}
	names := make(map[string]bool)
	for _, root := range roots {
		abs, err := filepath.Abs(root.Path)
		if err != nil {
			return nil, err
		}
		abs, err = filepath.EvalSymlinks(abs)
		if err != nil {
			return nil, err
		}
		info, err := os.Stat(abs)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("root %s is not a directory", abs)
		}
		if root.Name == "" {
			root.Name = "."
			if len(roots) > 1 {
				root.Name = filepath.Base(abs)
			}
		}
		if root.Name != "." && (strings.ContainsAny(root.Name, "/\\") || root.Name == "..") {
			return nil, fmt.Errorf("invalid workspace root name %q", root.Name)
		}
		if names[root.Name] {
			return nil, fmt.Errorf("duplicate workspace root name %q", root.Name)
		}
		names[root.Name] = true
		root.Path = abs
		r.roots = append(r.roots, root)
	}
	seen := make(map[string]bool)
	for _, raw := range allowed {
		name := strings.TrimSpace(raw)
		if name == "" {
			return nil, fmt.Errorf("--entity cannot be empty")
		}
		if !seen[name] {
			r.allowed = append(r.allowed, name)
			seen[name] = true
		}
	}
	entries, err := r.scan(ctx, discover)
	if err != nil {
		return nil, err
	}
	if len(entries) > 0 {
		for _, name := range r.allowed {
			found := false
			for _, entry := range entries {
				if entry.service.isEntityAllowed(name) {
					found = true
					break
				}
			}
			if !found {
				return nil, fmt.Errorf("unknown --entity %q", name)
			}
		}
	}
	r.workspaces = entries
	return r, nil
}

// Discover rescans the configured roots and atomically replaces the workspace registry.
func (r *Registry) Discover(ctx context.Context) ([]WorkspaceInfo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	entries, err := r.scan(ctx, true)
	if err != nil {
		return nil, err
	}
	r.workspaces = entries
	return workspaceInfos(entries), nil
}

// List returns a snapshot of registered workspaces in name order.
func (r *Registry) List() []WorkspaceInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return workspaceInfos(r.workspaces)
}

// AllowedEntities returns the configured exact-name entity filter.
func (r *Registry) AllowedEntities() []string {
	return append([]string(nil), r.allowed...)
}

func workspaceInfos(entries map[string]registeredWorkspace) []WorkspaceInfo {
	result := make([]WorkspaceInfo, 0, len(entries))
	for _, entry := range entries {
		result = append(result, entry.info)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}

func (r *Registry) service(name string) (*Service, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if name == "" && len(r.workspaces) == 1 {
		for _, entry := range r.workspaces {
			return entry.service, nil
		}
	}
	if name == "" {
		return nil, fmt.Errorf("%w: select a workspace using workspace_list or workspace_discover", ErrWorkspaceRequired)
	}
	entry, ok := r.workspaces[name]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownWorkspace, name)
	}
	return entry.service, nil
}

func (r *Registry) scan(ctx context.Context, recursive bool) (map[string]registeredWorkspace, error) {
	entries := make(map[string]registeredWorkspace)
	for _, root := range r.roots {
		visit := func(dir string) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			cfgPath, found, err := workspace.DetectConfigPath(dir)
			if err != nil || !found {
				return err
			}
			rel, err := filepath.Rel(root.Path, dir)
			if err != nil {
				return err
			}
			name := path.Join(root.Name, filepath.ToSlash(rel))
			if _, exists := entries[name]; exists {
				return fmt.Errorf("duplicate workspace name %q", name)
			}
			cfg, err := config.Load(cfgPath)
			if err != nil {
				return err
			}
			// An empty, non-nil allow-list means this workspace exposes no entities.
			service := &Service{root: dir}
			if len(r.allowed) > 0 {
				service.allowed = make(map[string]struct{})
				for _, entity := range r.allowed {
					if _, ok := cfg.Types[entity]; ok {
						service.allowed[entity] = struct{}{}
						service.entities = append(service.entities, entity)
					}
				}
			}
			entries[name] = registeredWorkspace{info: WorkspaceInfo{Name: name, Root: dir, ConfigPath: cfgPath}, service: service}
			return nil
		}
		if !recursive {
			if err := visit(root.Path); err != nil {
				return nil, err
			}
			continue
		}
		err := filepath.WalkDir(root.Path, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if !entry.IsDir() {
				return nil
			}
			if path != root.Path && entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return visit(path)
		})
		if err != nil {
			return nil, err
		}
	}
	return entries, nil
}

func registryForService(service *Service) *Registry {
	cfgPath, _, _ := workspace.DetectConfigPath(service.Root())
	return &Registry{
		roots:      []WorkspaceRoot{{Name: ".", Path: service.Root()}},
		allowed:    service.AllowedEntities(),
		workspaces: map[string]registeredWorkspace{".": {info: WorkspaceInfo{Name: ".", Root: service.Root(), ConfigPath: cfgPath}, service: service}},
	}
}
