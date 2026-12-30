---
name: mergeway-cli
description: Work with Mergeway file-based database repositories using mergeway-cli to inspect entity schemas, query records, create and update data files, delete records, validate changes, and export data.
---

# Mergeway CLI

Mergeway repositories define entity schemas and store records in ordinary YAML, JSON, or Open Knowledge Format files. Use `mergeway-cli` for record operations so changes follow the repository's configured identifiers and storage layout.

## Discover the repository

- Run commands from the directory containing `mergeway.yaml`, or supply `--root <workspace>`. The CLI does not search parent directories. Use `--config <path>` for a custom configuration entry file.
- Check the installed version with `mergeway-cli version` and use `mergeway-cli <command> --help` when flags or behavior may depend on the version.
- Discover entity names, effective schemas, storage includes, and existing record identifiers before constructing payloads. Schemas can be split across files, inherited, or derived from JSON Schema.

```sh
mergeway-cli entity list
mergeway-cli entity show User
mergeway-cli --format json config export --type User
mergeway-cli list --type User
mergeway-cli --format json get --type User user-alice
```

`User` and the IDs in these examples are illustrative. Substitute names, fields, and identifiers from the actual repository. `list` accepts `--filter field=value` for equality queries and prints identifiers one per line. `get` takes the identifier as a positional argument. `--format json` is useful for parsing structured output; mutation status lines and `list` remain plain text.

## Create records and files

Use `create --type <entity>` with a YAML or JSON mapping as the payload. Omit `--file` to supply the payload through standard input, including a pipe or a quoted heredoc. For an existing payload file, use `--file <path>`.

```sh
mergeway-cli create --type User --id user-carol <<'YAML'
name: Carol Example
email: carol@example.com
roles: [author]
YAML
```

`--id` overrides the entity's configured identifier field. Without it, include the required identifier field in the payload. To add a file at a specific location, use `--target` with a workspace-relative path matching a writable, non-selector include:

```sh
mergeway-cli create --type User --id user-carol \
  --target data/users/user-carol.json <<'JSON'
{"name":"Carol Example","email":"carol@example.com","roles":["author"]}
JSON
```

The two examples create the same record; choose one. By default the CLI infers the destination from the entity's includes. For entities declaring `identifier: $path`, the file path is the identifier; use `--target` or `--id` with the workspace-relative path. If both are given they must identify the same path.

```sh
printf '%s\n' 'title: Installation notes' | \
  mergeway-cli create --type Note --target data/notes/install.yaml
```

Inspect the configured includes before choosing a destination. Existing records may also be grouped in an `items` array, sourced through a JSONPath selector, declared inline, or loaded from outside the root. Inline and selector-backed records cannot be changed through record CRUD; external files are read-only through the CLI. For a requested new file, choose a one-record-per-file include. Fields derived from source paths are populated by Mergeway and need no stored payload value.

## Update and delete

Fetch the current record before editing. Use `--merge` for partial updates; omitting it replaces the existing record's fields with the supplied payload. Like `create`, `update` accepts standard input or `--file`.

```sh
printf '%s\n' 'name: Carol Updated' | \
  mergeway-cli update --type User --id user-carol --merge
mergeway-cli get --type User user-carol
```

Delete only the requested record and check references that may point to it. `delete` takes a positional ID and prompts for confirmation. Use `--yes` for an already authorized non-interactive deletion.

```sh
mergeway-cli delete --type User user-carol
```

Parent entity queries may include descendants. When modifying an inherited record, identify its actual concrete entity. For a `$path` entity, use the full workspace-relative path as the ID in `get`, `update`, or `delete`.

## Validate and review changes

- Run `mergeway-cli config lint` after changing schema configuration. It checks configuration loading and normalization without reading records.
- Run `mergeway-cli validate` after modifying records or configuration. This checks format, schema, and references. Fix errors attributable to the requested changes and report any remaining errors. A failed validation exits nonzero; structured results can be requested with `--format json`.
- Run `mergeway-cli fmt --lint` to check formatting, or `mergeway-cli fmt --stdout <file>` to preview one file. Plain `fmt` rewrites configured YAML data files; specify paths to limit formatting changes.
- Review the resulting files and Git diff. CRUD success does not establish that the full repository passes validation. A record operation writes local files; Git staging, committing, and pushing are separate operations.

## Other common operations

```sh
mergeway-cli init                         # Scaffold mergeway.yaml in a new workspace
mergeway-cli --format json files --type User
mergeway-cli --format json export User Post
mergeway-cli gen-erd --path schema.svg      # Requires Graphviz dot
```

`files` lists configured YAML and OKF sources. Use `list` and `get` to inspect records regardless of their storage format. `export` with no entity arguments exports all entities; `--output <path>` writes the result to a file.

## Documentation

Consult the relevant reference when defining schemas, diagnosing unexpected CLI behavior, or working with advanced data sources:

- [CLI installation](https://mergewayhq.github.io/docs/how-to/install/)
- [CLI command reference](https://mergewayhq.github.io/docs/reference/cli/)
- [Record lifecycle guide](https://mergewayhq.github.io/docs/how-to/cli/manage-records/)
- [Mergeway specification](https://mergewayhq.github.io/docs/reference/specification/)
- [First repository tutorial](https://mergewayhq.github.io/docs/tutorials/first-repository/)
