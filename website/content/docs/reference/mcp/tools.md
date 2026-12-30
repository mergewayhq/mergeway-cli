---
title: MCP tools
description: Parameters, structured results, authorization, errors, and verified examples for all eight read-only MCP tools.
type: docs
weight: 20
bookToC: true
---

# MCP tools

All inputs and outputs below are JSON objects. Entity parameters are exact, case-sensitive names. Results are structured content and are also represented as text by the SDK for compatible clients. Lists are deterministic. Every inspection tool honors the configured entity allow-list in its selected workspace. All six inspection tools accept an optional string `workspace` (required unless exactly one workspace is registered). Missing selection produces `workspace_required`. An unregistered name produces `unknown_workspace`.

## `workspace_list`

Lists registered workspaces. Pass `{}`. Returns `{"workspaces":[{"name":"inventory","root":"/path/to/repo/inventory","config_path":"/path/to/repo/inventory/mergeway.yaml"}]}` sorted by workspace name. Use `name` in subsequent inspection calls.

## `workspace_discover`

Recursively scans the configured root directories for Mergeway configurations and refreshes the registered workspace list. Pass `{}`. Returns the same structure as `workspace_list`. This works even without startup `--discover`. A failed scan returns `repository_error` and preserves the previous registry. Discovery cannot accept additional filesystem roots from the client.

## `entity_list`

Lists visible entity names. It accepts the optional workspace selection and returns `{"entities":[string]}` sorted by name. An allow-list removes every unlisted entity. Repository reload failures produce `repository_error`.

```json
{"entities":["Comment","Post","Tag","User"]}
```

## `entity_show`

Shows the normalized schema/configuration for one visible entity.

- Parameters: required string `entity`.
- Result: `entity` plus `schema`, including entity metadata, identifier, fields, includes, inline data, source, inheritance, and write settings.
- Authorization: an existing blocked name produces `entity_not_allowed`; allowing a parent does not allow descendants.
- Errors: missing/wrong parameters, `unknown_entity`, `entity_not_allowed`, or `repository_error`.

Example request: `{"entity":"User"}`. The result begins with `{"entity":"User","schema":{"Name":"User",...}}`.

## `object_list`

Lists record summaries declared as one exact entity; it does not expand descendant entities.

- Parameters: required string `entity`.
- Result: `entity` and `objects`. Each summary has `type`, `id`, and, when applicable, `file`, `inline`, and `readOnly`.
- Authorization: the entity must be visible. All returned records belong exactly to it.
- Errors: missing/wrong parameters, `unknown_entity`, `entity_not_allowed`, or `repository_error`.

```json
{"entity":"User","objects":[{"type":"User","id":"user-alice","file":"<ROOT>/data/users/alice.yaml"},{"type":"User","id":"user-bob","file":"<ROOT>/data/users/bob.json"}]}
```

The `file` in this result is normally absolute. `<ROOT>` is the normalization used only in these captured docs.

## `object_get`

Gets one record by exact entity and logical identifier.

- Parameters: required strings `entity` and `id`. A `$path` identifier is passed in its workspace-relative form.
- Result: `object` with `type`, `id`, `fields`, and optional `file`, `inline`, and `readOnly`. Derived read-only fields are included.
- Authorization: only the exact visible entity is queried; a descendant record cannot be fetched through an allowed parent.
- Errors: missing/wrong parameters, `unknown_entity`, `entity_not_allowed`, `object_not_found`, or `repository_error`.

Example request: `{"entity":"User","id":"user-alice"}` returns Alice's full fields, including `email` and `roles`.

## `repository_export`

Exports record fields for selected visible entities as one structured snapshot.

- Parameters: optional string array `entities`. Omit it or pass an empty array for every visible entity.
- Result: `entities`, a map from exact entity name to an identifier-sorted array of field maps.
- Authorization: every explicitly requested entity must be visible; an omitted list exports only allow-listed entities. The call fails rather than partially exporting a blocked or unknown requested entity.
- Errors: wrong parameters, `unknown_entity`, `entity_not_allowed`, or `repository_error`.

Example request: `{"entities":["Post"]}` returns `{"entities":{"Post":[{"id":"post-001","title":"Launch Day",...}]}}`.

## `files_list`

Lists configured backing files that currently match entity includes.

- Parameters: optional string `entity`. Omit it or pass an empty string for every visible entity.
- Result: `files`, an array of `{type,file}` entries sorted by entity and workspace-relative path. Paths can begin with `../` for configured external roots.
- Authorization: only visible entities contribute paths; a supplied entity must be visible. Inline records have no backing file entry.
- Errors: wrong parameters, `unknown_entity`, `entity_not_allowed`, glob/filesystem failures as `repository_error`.

```json
{"files":[{"type":"User","file":"data/users/alice.yaml"},{"type":"User","file":"data/users/bob.json"}]}
```

## Captured session

This complete session is regenerated by the website check against `examples/full`. Machine-specific absolute roots are normalized to `<ROOT>`.

{{< spec-example path="testdata/mcp/examples.json" language="json" >}}

The eight tools above are the complete released surface. See [Restrict access to selected entities](../../../how-to/mcp/restrict-entities/) before exposing repository data to a client.
