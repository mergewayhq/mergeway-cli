# Schema Specification

## Purpose

Define the configuration language that describes database structure, so the CLI and future tooling can understand object types, constraints, and cross-type references.

## Configuration Files

- Primary entry point: `mergeway.yaml` (path configurable when invoking the CLI).
- YAML is the authoritative format for all configuration, keeping schema metadata decoupled from object files.
- Config files may `include` other files via glob patterns, letting teams split large schemas into focused modules per domain or type.

```yaml
mergeway:
  version: 1

include:
  - entities/**/*.yaml
```

The CLI resolves `include` relative to the parent file, expanding globs before merging the referenced documents.

## Top-Level Structure

Every configuration document is expected to conform to the following shape after include expansion:

```yaml
mergeway:
  version: 1

entities:
  <TypeName>:
    description: Optional human-readable summary
    extends: <TypeName>
    identifier: <IdentifierDefinition|string>
    include:
      - <glob>
    fields:
      <FieldName>: <FieldDefinition|string>
    data:
      - <InlineRecord>
```

- `mergeway.version`: configuration schema version (always equals `1`).
- `entities`: map keyed by type identifiers (start with an uppercase letter and otherwise follow identifier constraints outlined in `database-requirements.md`). Each entity may offer an optional `description` for tooling and documentation.
- Entities may also declare optional `extends` metadata to inherit from exactly one parent entity. Schema-only base entities are allowed when they exist to be extended by children.
- Field definitions accept an optional `description` to clarify usage in downstream tooling.

## Entity Definition

Each `<EntityDefinition>` entry provides the authoritative schema for a single object type.

```yaml
entities:
  User:
    description: Accounts used for authentication and ownership
    identifier:
      field: id
    include:
      - data/users/*.yaml
    fields:
      id:
        type: string
        required: true
      name:
        type: string
        required: true
      email:
        type: string
        format: email
        required: true
        description: Primary contact address
      profile:
        type: object
        properties:
          bio:
            type: string
          website:
            type: string
            format: uri
      teams:
        type: Team
        repeated: true
    data:
      - id: team-tools
        name: Tools Team
```

`identifier` accepts either a plain string field name (for example `identifier: id`), the reserved `$path` value to use the workspace-relative file path as the identifier, or a mapping with `field`, optional `generated`, and `pattern` keys when you need additional behavior. The `generated` flag is advisory for tooling; the CLI still expects identifiers to be supplied (inline or via `--id`). `$path` identifiers require one object per file and cannot be combined with inline `data`. Field entries also accept the shorthand `field: type` when no other metadata is needed; these default to optional fields.

Inheritance is optional and uses a single `extends` value that names exactly one parent entity. A child inherits all parent fields, appends its own fields after the parent field order, and may not redefine inherited field names or the parent identifier. Identifier values must be unique across the full parent/descendant hierarchy. Querying a parent entity includes descendant objects, and references declared as `type: Parent` accept identifiers from the parent or any descendant type.

Field definitions may also declare a read-only `source` to derive values from the backing file path. Supported selectors are `path: true`, `path_segment: <n>`, and `path_segment_rev: <n>`. These values are exposed during reads and exports but are not persisted into the underlying files, and they are not available for inline records.

Inline records declared under `data` are optional and most useful for tiny lookup sets or bootstrapping demos without creating separate files. Types that use `identifier: $path` cannot declare inline data because the identifier is derived from the backing file path.

`extends` is not supported for `json_schema`-backed entities in the first version of inheritance support.

### Field Specification

- `type`: primitive (`string`, `integer`, `number`, `boolean`), `object`, `enum`, another defined type name to indicate a reference, or a reference-only union such as `User | Team`.
- `required`: defaults to `false`; set to `true` for mandatory fields.
- `repeated`: when `true`, the field stores an array of values described by the rest of the field definition.
- `format`: optional semantic hint (URI, email, date-time, etc.); aligns with JSON Schema semantics.
- `enum`: array of allowed values when `type: enum`.
- `default`: optional default value filled in by tooling.
- `properties`: nested field definitions used when `type: object`. When combined with `repeated: true`, each array element follows the nested definition.

Nested fields are declared by setting `type: object` and providing `properties` for the nested keys:

```yaml
fields:
  metadata:
    type: object
    properties:
      created_at:
        type: string
        format: date-time
      creator:
        type: string
        description: Person or service that created the record
```

### Validation Extensions

Extra validation knobs let future tooling derive JSON Schema while preserving richer semantics:

- `unique`: ensure a field’s value is unique across all objects of this type. Only applicable to non-repeated fields.
- When `type` equals another defined type name, the field stores the referenced type’s identifier (similar to a foreign key). For repeated fields this models one-to-many links implicitly.
- Reference fields may also use `EntityA | EntityB` to allow identifiers from exactly one of several entity types. If the identifier exists in more than one referenced set, referential validation fails with an ambiguity error.

## File Association

`include` bind a type to one or more data files. Patterns may select YAML, JSON, and Open Knowledge Format (OKF) Markdown documents. Each entry can be a plain glob string or a mapping with `path` and optional `selector`. When matching files, the CLI infers the type from the configuration; a top-level `type` field is optional and only used as an override/sanity check.

```yaml
include:
  - data/users/*.yaml # shorthand for path only
  - path: data/users.json # explicit mapping with selector
    selector: "$.users[*]"
```

Without a selector, Mergeway treats the entire file as one object (falling back to an `items:` array when present). With `selector`, each match needs to be an object; the CLI surfaces an error otherwise. When `identifier: $path` is enabled, each matched file must yield exactly one object; files with `items:` arrays or selectors that return multiple objects are rejected.

### Open Knowledge Format files

Files with the `.md` or `.okf` extension are parsed as [Open Knowledge Format (OKF)](https://github.com/open-knowledge-format/open-knowledge-format/blob/main/SPEC.md) concept documents. A concept has YAML frontmatter with a non-empty string `type` matching the included Mergeway entity. Reserved `index.md` and `log.md` files and Markdown without a type are skipped; multiple entities may share includes. Frontmatter values become record fields and the Markdown content after the closing frontmatter delimiter becomes `body`. An identifier remains required unless its configured identifier field is path-derived through `source`; in that case the derived path value is used.

Inline data defined within the schema participates in validation and read operations just like file-backed records. When both inline and file data supply the same identifier, the file-sourced record wins. Inline data is intentionally immutable at runtime; mutating commands continue to operate on disk files only. Types using `identifier: $path` cannot declare inline data because inline records do not have file paths.

```yaml
# multi-object file example
items:
  - id: post-001
    title: Hello
  - id: post-002
    title: World
```

## Future JSON Schema Generation

- The configuration should contain enough detail to emit JSON Schema for downstream tooling.
- Repeated fields map to JSON Schema arrays with `items` derived from the base field definition.
- Fields whose `type` is another defined type map to foreign-key style validations and can translate to JSON Schema annotations or custom keywords. Reference unions are intentionally excluded from JSON Schema import/export support.
- Keep the configuration expressive but deterministic so transformation tooling can remain stable.

## Validation Hooks

- Format validation uses `type`, `format`, and `enum` metadata.
- Schema validation leverages `required`, `repeated`, `properties`, and `unique`.
- Referential integrity ensures that fields whose `type` matches another defined type reference existing identifiers. Parent references accept descendant identifiers. For reference unions, a value must resolve in exactly one referenced type set.

This specification provides the foundation for building linting, code generation, and future schema evolution features while remaining human-editable.
