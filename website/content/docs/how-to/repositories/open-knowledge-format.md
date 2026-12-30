---
title: Load Open Knowledge Format documents
description: Map OKF or frontmatter Markdown concept files to Mergeway records.
type: docs
mode: how-to
weight: 50
bookToC: true
---

# Load Open Knowledge Format documents

[Open Knowledge Format v0.3](https://github.com/open-knowledge-format/open-knowledge-format/blob/main/SPEC.md) organizes knowledge into Markdown concepts with YAML frontmatter. Mergeway maps each concept to an object of the entity named by its frontmatter `type`.

## 1. Organize a bundle

Create a workspace containing the following files.

```text
mergeway.yaml
knowledge/
  index.md
  log.md
  README.md
  tables/
    index.md
    customers.md
  processes/
    onboarding.md
```

For example, `knowledge/tables/customers.md` could contain:

```markdown
---
type: Table
title: Customers
description: One row per customer.
tags: [sales, customer]
---
# Customers

Customer records used by the sales team.
```

Set `type: Process` in the onboarding concept.

## 2. Configure the entity schemas

In `mergeway.yaml`, declare an entity for each concept type. Use the same include patterns for multiple entities when they share directories.

```yaml
mergeway:
  version: 1

entities:
  Table:
    identifier: $path
    include:
      - knowledge/*.md
      - knowledge/*/*.md
    fields:
      title: string
      description: string
      tags:
        type: string
        repeated: true
      body: string

  Process:
    identifier: $path
    include:
      - knowledge/*.md
      - knowledge/*/*.md
    fields:
      title: string
      description: string
      body: string
```

The `$path` identifier uses the workspace-relative filename, including its extension, so concepts in different directories have distinct identifiers without requiring an extra frontmatter property. Add include patterns for deeper levels as needed.

Each frontmatter property can be modeled with the existing Mergeway field definitions, including nested fields and references. The `body` field exposes the Markdown content. Mergeway skips reserved `index.md` and `log.md` files at every included directory level, as well as Markdown without a non-empty string `type`. A concept is selected only by an included entity whose name matches its type.

## 3. Model provenance and lifecycle metadata

The runnable `examples/okf` workspace demonstrates the optional metadata defined in OKF sections 5 and 7. A concept can record its latest edit, independent verification events, source references, review deadline, and lifecycle state.

```yaml
generated:
  by: commerce-catalog/1.0
  at: "2026-12-01T10:00:00Z"
verified:
  - by: "human:alice"
    at: "2026-12-02T09:00:00Z"
  - by: "process:orders-nightly"
    at: "2026-12-29T02:00:00Z"
sources:
  - title: Orders schema
    id: orders-schema
    resource: https://example.com/commerce/orders/schema
stale_after: "2027-03-01T00:00:00Z"
status: stable
```

Add the fields to each applicable entity's schema. Use an object for `generated` and repeated objects for `verified` and `sources`. The example shares these field definitions through YAML anchors. Quote date and date-time values to preserve them as strings.

Actors follow the `producer/version` or `scheme:id` conventions. Examples include tool versions and the `human:`, `team:`, and `process:` schemes. The example metadata is illustrative.

## 4. Validate and query

Run these commands from the workspace root.

```sh
mergeway-cli validate
mergeway-cli files
mergeway-cli list --type Table
mergeway-cli get --type Table knowledge/tables/customers.md
```

Mergeway validates against your configured entity schemas. You can model additional OKF metadata (such as provenance, verification, or freshness fields) as required by your own workspace. OKF-specific link resolution, trust calculation, and attestation remain outside this integration.

A runnable workspace is available in [examples/okf](https://github.com/mergewayhq/mergeway-cli/tree/main/examples/okf).

See the [Open Knowledge Format mapping](../../../reference/specification/open-knowledge-format/) for the record-loading rules.
