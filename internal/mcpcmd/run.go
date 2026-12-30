package mcpcmd

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"path"
	"strings"

	mergewaymcp "github.com/mergewayhq/mergeway-cli/internal/mcp"
)

const (
	defaultRoot         = "."
	defaultTransport    = "stdio"
	defaultHTTPListen   = "127.0.0.1:8080"
	defaultHTTPBasePath = "/"
)

// Invocation captures the validated startup contract for mergeway-mcp.
type Invocation struct {
	Registry     *mergewaymcp.Registry
	Root         string
	ConfigPath   string
	Transport    string
	HTTPListen   string
	HTTPBasePath string
	Entities     []string
	Stdin        io.Reader
	Stdout       io.Writer
	Stderr       io.Writer
}

// StartFunc launches the server using a validated invocation.
type StartFunc func(context.Context, Invocation) error

// Options configures the command runner.
type Options struct {
	Start StartFunc
}

// Run parses args, validates startup config, and launches the server.
func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, opts Options) int {
	invocation, helpShown, err := parseInvocation(ctx, args, stdin, stdout, stderr)
	if helpShown {
		return 0
	}
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "mergeway-mcp: %v\n", err)
		return 2
	}

	if opts.Start == nil {
		_, _ = fmt.Fprintln(stderr, "mergeway-mcp: server implementation not configured")
		return 1
	}

	if err := opts.Start(ctx, invocation); err != nil {
		_, _ = fmt.Fprintf(stderr, "mergeway-mcp: %v\n", err)
		return 1
	}

	return 0
}

func parseInvocation(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) (Invocation, bool, error) {
	var (
		roots      stringListFlag
		discover   bool
		transport  = defaultTransport
		httpListen = defaultHTTPListen
		basePath   = defaultHTTPBasePath
		entities   stringListFlag
	)

	fs := flag.NewFlagSet("mergeway-mcp", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage: mergeway-mcp [flags]")
		_, _ = fmt.Fprintln(stderr)
		_, _ = fmt.Fprintln(stderr, "Run the Mergeway MCP server.")
		_, _ = fmt.Fprintln(stderr)
		_, _ = fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}

	fs.Var(&roots, "root", "Workspace root or name=path (repeatable; defaults to .)")
	fs.BoolVar(&discover, "discover", false, "Recursively discover workspaces under configured roots at startup")
	fs.StringVar(&transport, "transport", defaultTransport, "Transport protocol (stdio|http)")
	fs.StringVar(&httpListen, "http-listen", defaultHTTPListen, "Listen address for HTTP transport")
	fs.StringVar(&basePath, "http-base-path", defaultHTTPBasePath, "Base path for HTTP transport")
	fs.Var(&entities, "entity", "Allow only the named entity (repeatable)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return Invocation{}, true, nil
		}
		return Invocation{}, false, err
	}

	if remaining := fs.Args(); len(remaining) > 0 {
		return Invocation{}, false, fmt.Errorf("unexpected positional arguments: %s", strings.Join(remaining, " "))
	}

	visited := visitedFlags(fs)

	normalizedTransport, err := normalizeTransport(transport)
	if err != nil {
		return Invocation{}, false, err
	}

	normalizedBasePath, err := normalizeHTTPBasePath(basePath)
	if err != nil {
		return Invocation{}, false, err
	}

	if err := validateTransportFlags(normalizedTransport, visited); err != nil {
		return Invocation{}, false, err
	}
	if normalizedTransport == "http" {
		if err := validateHTTPListen(httpListen); err != nil {
			return Invocation{}, false, err
		}
	}

	if len(roots.values) == 0 {
		roots.values = []string{defaultRoot}
	}
	workspaceRoots := make([]mergewaymcp.WorkspaceRoot, 0, len(roots.values))
	for _, raw := range roots.values {
		name, root, named := strings.Cut(raw, "=")
		if !named || strings.ContainsAny(name, "/\\") {
			root, name, named = raw, "", false
		}
		if root == "" || (named && name == "") {
			return Invocation{}, false, errors.New("--root requires a path and a non-empty name when named")
		}
		workspaceRoots = append(workspaceRoots, mergewaymcp.WorkspaceRoot{Name: name, Path: root})
	}
	registry, err := mergewaymcp.NewRegistry(ctx, workspaceRoots, entities.values, discover)
	if err != nil {
		return Invocation{}, false, err
	}
	// Retain the single-workspace invocation metadata for existing callers.
	var resolvedRoot, configPath string
	if workspaces := registry.List(); len(workspaces) == 1 {
		resolvedRoot, configPath = workspaces[0].Root, workspaces[0].ConfigPath
	}
	return Invocation{
		Registry:     registry,
		Root:         resolvedRoot,
		ConfigPath:   configPath,
		Transport:    normalizedTransport,
		HTTPListen:   httpListen,
		HTTPBasePath: normalizedBasePath,
		Entities:     registry.AllowedEntities(),
		Stdin:        stdin,
		Stdout:       stdout,
		Stderr:       stderr,
	}, false, nil
}

func normalizeTransport(transport string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(transport)) {
	case "stdio":
		return "stdio", nil
	case "http":
		return "http", nil
	default:
		return "", fmt.Errorf("invalid --transport %q; must be stdio or http", transport)
	}
}

func normalizeHTTPBasePath(basePath string) (string, error) {
	trimmed := strings.TrimSpace(basePath)
	if trimmed == "" {
		return "", errors.New("--http-base-path cannot be empty")
	}
	if !strings.HasPrefix(trimmed, "/") {
		return "", fmt.Errorf("invalid --http-base-path %q; must start with /", basePath)
	}

	cleaned := path.Clean(trimmed)
	if !strings.HasPrefix(cleaned, "/") {
		cleaned = "/" + cleaned
	}
	return cleaned, nil
}

func validateTransportFlags(transport string, visited map[string]struct{}) error {
	if transport == "http" {
		return nil
	}

	if _, ok := visited["http-listen"]; ok {
		return errors.New("--http-listen requires --transport=http")
	}
	if _, ok := visited["http-base-path"]; ok {
		return errors.New("--http-base-path requires --transport=http")
	}
	return nil
}

func validateHTTPListen(listen string) error {
	if strings.TrimSpace(listen) == "" {
		return errors.New("--http-listen cannot be empty")
	}
	if _, err := net.ResolveTCPAddr("tcp", listen); err != nil {
		return fmt.Errorf("invalid --http-listen %q: %w", listen, err)
	}
	return nil
}

func visitedFlags(fs *flag.FlagSet) map[string]struct{} {
	visited := make(map[string]struct{})
	fs.Visit(func(f *flag.Flag) {
		visited[f.Name] = struct{}{}
	})
	return visited
}

type stringListFlag struct {
	values []string
}

func (f *stringListFlag) String() string {
	return strings.Join(f.values, ",")
}

func (f *stringListFlag) Set(value string) error {
	f.values = append(f.values, value)
	return nil
}
