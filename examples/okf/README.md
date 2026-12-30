# Open Knowledge Format example

This workspace loads [Open Knowledge Format (OKF)](https://github.com/open-knowledge-format/open-knowledge-format/blob/main/SPEC.md) concepts from both Markdown (`.md`) and OKF (`.okf`) files. Their frontmatter `type` maps to the matching Mergeway entity; for Knowledge, `id` is derived from the file path through the entity's `id.source` definition. The Markdown content after the closing frontmatter delimiter is exposed as the `body` field.

Run:

```sh
mergeway-cli --root examples/okf validate
mergeway-cli --root examples/okf --format json get --type Knowledge customer-orders.md
mergeway-cli --root examples/okf --format json get --type Knowledge order-returns.okf
```

The `Process` entity shares the Markdown glob with `Knowledge`. The reserved index and log, and the untyped README, are skipped. See the [setup guide](../../website/content/docs/how-to/repositories/open-knowledge-format.md).

## Provenance, verification, and lifecycle

Both entities share the optional metadata field definitions in `mergeway.yaml` through YAML anchors. The example uses fictional actors, source URLs, and review dates.

- `generated` is the single mapping recording the latest meaningful edit.
- `verified` is a list of verification events, including historical checks.
- `sources` is a list of source descriptions with stable IDs and resource locators.
- `stale_after` is a quoted RFC 3339 date or date-time.
- `status` records the lifecycle state (commonly `draft`, `stable`, or `deprecated`).

The actor identifiers illustrate the OKF section 7 conventions: `commerce-catalog/1.0` for a tool, `human:alice` for a person, `team:commerce-operations` for a team, and `process:orders-nightly` for an automated process.

The orders concept has a current human verification, the returns concept has a current team verification, and the support concept's verification predates its last generation. These illustrate the three trust tiers in OKF section 5.3. Mergeway validates the configured metadata structure.
