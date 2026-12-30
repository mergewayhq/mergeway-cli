---
title: mergeway-mcp reference
description: Invocation, lifecycle, compatibility, transport, error, and tool reference for the read-only Mergeway MCP server.
type: docs
weight: 40
bookToC: true
aliases:
  - /cli-reference/mcp.html
  - /cli-reference/mcp/
params:
    bookCollapseSection: true
---

# `mergeway-mcp` reference

`mergeway-mcp` v0.10.0 exposes a repository declaring `mergeway.version: 1` through a read-only Model Context Protocol server. It advertises tools only: no MCP resources, prompts, mutation tools, or subscriptions.

## Invocation

```sh
mergeway-mcp [flags]
```

| Flag | Default | Effect |
| --- | --- | --- |
| `--root <path or name=path>` | `.` | Repeatable workspace or discovery root. Named roots provide explicit workspace names. |
| `--discover` | `false` | Recursively discover workspaces beneath the configured roots at startup. |
| `--transport stdio\|http` | `stdio` | Select newline-delimited MCP over standard input/output or stateless streamable HTTP. Values are case-insensitive. |
| `--http-listen <address>` | `127.0.0.1:8080` | TCP listen address for HTTP. Supplying this flag is invalid unless `--transport=http`. |
| `--http-base-path <path>` | `/` | Exact HTTP mount path. It must start with `/`; supplying it is invalid unless `--transport=http`. |
| `--entity <name>` | all entities | Expose only this exact entity. Repeat for several entities. Names are case-sensitive; duplicates are removed. |
| `-h`, `--help` | — | Write help to standard error and exit `0`. |

Each root must be an existing directory. If configurations are registered at startup, each `--entity` must name an entity present in at least one workspace. A root without a configuration can be used as a discovery directory. Unexpected positional arguments, unknown flags, unsupported transports, malformed addresses and base paths, and HTTP-only flags in stdio mode are rejected before the server starts.

## Workspace selection and discovery

```sh
mergeway-mcp --root inventory=./inventory --root infrastructure=./infrastructure
mergeway-mcp --root /path/to/repo --discover
```

The server checks directly inside each root for `mergeway.yaml`, then `mergeway.yml`. With `--discover`, it also searches nested directories at startup. `workspace_discover` performs the same recursive scan on demand, even if the startup flag was omitted. The scan skips `.git` and does not follow directory symlinks. Discovery is limited to the configured roots.

For a single unnamed root, its workspace name is `.` and nested workspace names are their relative directory paths (using `/`). With multiple unnamed roots, each root's basename is its name and prefix for descendants. Explicit names replace these defaults. Workspace names must be unique. For example, a named root `repo` containing `inventory/mergeway.yaml` exposes `repo/inventory`.

Discovery refreshes the registry, including additions and removals. A failed scan leaves the previous registry available. The list is sorted by workspace name. Every inspection tool accepts `workspace`, which may be omitted when exactly one workspace is registered. Entity filters constrain each workspace independently, including newly discovered workspaces.

## Lifecycle and reload behavior

Configuration is loaded to validate startup and discovery. Each inspection request then reloads its selected workspace, configuration, and records from disk. A later request sees saved changes without restarting the server. If the changed configuration no longer loads, the request fails. Discovery reapplies the configured allow-list to the registered workspaces.

The server loads repository data but does not run the complete validation pipeline before every result. Validate publishable state separately with [`mergeway-cli validate`](../cli/validate/).

## Output, errors, and exit codes

In stdio mode, standard output contains MCP protocol messages only. Help, startup diagnostics, and runtime failures go to standard error. Wrappers must also keep stdout protocol-only.

| Exit | Meaning |
| --- | --- |
| `0` | Help completed, the client closed a stdio session cleanly, or HTTP shutdown completed after cancellation. |
| `1` | Repository/server initialization or runtime failed. |
| `2` | Command-line parsing or validation failed. |

Tool argument decoding failures are MCP tool-error results. Known lookup failures use JSON-RPC invalid-parameters errors with `data.kind` set to `unknown_entity`, `entity_not_allowed`, `object_not_found`, `workspace_required`, or `unknown_workspace`. Repository loading failures use an internal error with `data.kind: repository_error`. Messages can include repository paths and must not be treated as a stable machine API; use the kind where present.

## Compatibility

The v0.10.0 server uses `github.com/modelcontextprotocol/go-sdk` v1.6.1. It negotiates MCP `2025-11-25`, `2025-06-18`, `2025-03-26`, or `2024-11-05`; its current default negotiation is `2025-11-25`. Clients must support MCP tools plus either stdio or streamable HTTP. HTTP is stateless JSON-response mode; the legacy standalone SSE transport is not exposed. SDK compatibility does not imply that Mergeway implements every optional MCP feature.

Continue with the [transport contract](transports/), [complete tool contract](tools/), or [access and security model](../../explanation/mcp-access-security/).
