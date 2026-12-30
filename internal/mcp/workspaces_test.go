package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	sdkjsonrpc "github.com/modelcontextprotocol/go-sdk/jsonrpc"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

func writeWorkspace(t *testing.T, dir, configName, entity, name string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := fmt.Sprintf("mergeway:\n  version: 1\nentities:\n  %s:\n    identifier: id\n    fields:\n      id: string\n      name: string\n    include:\n      - records.yaml\n", entity)
	if err := os.WriteFile(filepath.Join(dir, configName), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "records.yaml"), []byte("id: shared\nname: "+name+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestWorkspaceDiscoveryTools(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	first := filepath.Join(root, "inventory")
	second := filepath.Join(root, "nested", "infrastructure")
	writeWorkspace(t, first, "mergeway.yaml", "Product", "Inventory")
	writeWorkspace(t, second, "mergeway.yml", "Product", "Infrastructure")
	writeWorkspace(t, filepath.Join(root, ".git", "ignored"), "mergeway.yaml", "Product", "Ignored")
	external := t.TempDir()
	writeWorkspace(t, external, "mergeway.yaml", "Product", "External")
	if err := os.Symlink(external, filepath.Join(root, "linked")); err != nil {
		t.Fatal(err)
	}
	registry, err := NewRegistry(ctx, []WorkspaceRoot{{Path: root}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	session := connectServer(t, NewRegistryServer(registry))
	defer func() {
		if err := session.Close(); err != nil {
			t.Errorf("session.Close: %v", err)
		}
	}()
	call := func(tool string, args map[string]any, out any) {
		t.Helper()
		result, err := session.CallTool(ctx, &sdkmcp.CallToolParams{Name: tool, Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		decodeResultJSON(t, result, out)
	}
	var listed workspaceListOutput
	call(ToolWorkspaceList, nil, &listed)
	if len(listed.Workspaces) != 0 {
		t.Fatalf("unexpected starting workspaces: %+v", listed)
	}
	call(ToolWorkspaceDiscover, nil, &listed)
	if len(listed.Workspaces) != 2 || listed.Workspaces[0].Name != "inventory" || listed.Workspaces[1].Name != "nested/infrastructure" {
		t.Fatalf("unexpected discovered workspaces: %+v", listed)
	}
	for _, workspace := range listed.Workspaces {
		var result objectGetOutput
		call(ToolObjectGet, map[string]any{"workspace": workspace.Name, "entity": "Product", "id": "shared"}, &result)
		want := map[string]string{"inventory": "Inventory", "nested/infrastructure": "Infrastructure"}[workspace.Name]
		if result.Object.Fields["name"] != want {
			t.Fatalf("wrong workspace object: %+v", result.Object)
		}
	}
	for _, tc := range []struct{ name, kind string }{{"", "workspace_required"}, {"unknown", "unknown_workspace"}} {
		_, err := session.CallTool(ctx, &sdkmcp.CallToolParams{Name: ToolEntityList, Arguments: map[string]any{"workspace": tc.name}})
		var wireErr *sdkjsonrpc.Error
		if !errors.As(err, &wireErr) || wireErr.Code != sdkjsonrpc.CodeInvalidParams {
			t.Fatalf("expected invalid params, got %v", err)
		}
		var data map[string]string
		if err := json.Unmarshal(wireErr.Data, &data); err != nil || data["kind"] != tc.kind {
			t.Fatalf("unexpected error data: %v, %v", data, err)
		}
	}
	// New workspaces become available on rescan; removed configurations disappear.
	if err := os.Remove(filepath.Join(first, "mergeway.yaml")); err != nil {
		t.Fatal(err)
	}
	writeWorkspace(t, filepath.Join(root, "new"), "mergeway.yaml", "Product", "New")
	call(ToolWorkspaceDiscover, nil, &listed)
	if len(listed.Workspaces) != 2 || listed.Workspaces[1].Name != "new" {
		t.Fatalf("unexpected refreshed workspaces: %+v", listed)
	}
	// A failed refresh preserves the last successful registry.
	if err := os.WriteFile(filepath.Join(root, "mergeway.yaml"), []byte("invalid: ["), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := session.CallTool(ctx, &sdkmcp.CallToolParams{Name: ToolWorkspaceDiscover}); err == nil {
		t.Fatal("expected discovery error")
	}
	var unchanged workspaceListOutput
	call(ToolWorkspaceList, nil, &unchanged)
	if !reflect.DeepEqual(listed, unchanged) {
		t.Fatalf("registry changed after failed discovery: %+v", unchanged)
	}
}

func TestWorkspaceAllowListAcrossDiscoveredRoots(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	writeWorkspace(t, filepath.Join(root, "allowed"), "mergeway.yaml", "Product", "Allowed")
	writeWorkspace(t, filepath.Join(root, "blocked"), "mergeway.yaml", "Secret", "Blocked")
	registry, err := NewRegistry(ctx, []WorkspaceRoot{{Name: "repo", Path: root}}, []string{"Product"}, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, refresh := range []bool{false, true} {
		if refresh {
			if _, err := registry.Discover(ctx); err != nil {
				t.Fatal(err)
			}
		}
		allowed, err := registry.service("repo/allowed")
		if err != nil {
			t.Fatal(err)
		}
		names, err := allowed.EntityList()
		if err != nil || !reflect.DeepEqual(names, []string{"Product"}) {
			t.Fatalf("unexpected allowed names %v: %v", names, err)
		}
		blocked, err := registry.service("repo/blocked")
		if err != nil {
			t.Fatal(err)
		}
		names, err = blocked.EntityList()
		if err != nil || len(names) != 0 {
			t.Fatalf("unexpected blocked names %v: %v", names, err)
		}
		if _, err := blocked.ObjectGet("Secret", "shared"); !errors.Is(err, ErrEntityNotAllowed) {
			t.Fatalf("expected blocked entity, got %v", err)
		}
	}
}

func TestWorkspaceDiscoveryHTTP(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	writeWorkspace(t, filepath.Join(root, "inventory"), "mergeway.yaml", "Product", "Inventory")
	registry, err := NewRegistry(ctx, []WorkspaceRoot{{Path: root}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := newRegistryHTTPHandler(registry, HTTPHandlerOptions{BasePath: "/mcp"})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "workspace-http-test"}, nil)
	session, err := client.Connect(ctx, &sdkmcp.StreamableClientTransport{Endpoint: server.URL + "/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := session.Close(); err != nil {
			t.Errorf("session.Close: %v", err)
		}
	}()
	result, err := session.CallTool(ctx, &sdkmcp.CallToolParams{Name: ToolWorkspaceDiscover})
	if err != nil {
		t.Fatal(err)
	}
	var discovered workspaceListOutput
	decodeResultJSON(t, result, &discovered)
	if len(discovered.Workspaces) != 1 || discovered.Workspaces[0].Name != "inventory" {
		t.Fatalf("unexpected discovered workspaces: %+v", discovered)
	}
	result, err = session.CallTool(ctx, &sdkmcp.CallToolParams{Name: ToolRepositoryExport, Arguments: map[string]any{"workspace": "inventory"}})
	if err != nil {
		t.Fatal(err)
	}
	var exported repositoryExportOutput
	decodeResultJSON(t, result, &exported)
	products := exported.Entities["Product"]
	if len(products) != 1 || products[0]["name"] != "Inventory" {
		t.Fatalf("unexpected export: %+v", exported)
	}
}
