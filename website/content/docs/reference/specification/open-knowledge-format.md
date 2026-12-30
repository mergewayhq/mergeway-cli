---
title: Open Knowledge Format mapping
description: Normative mapping of OKF Markdown concept documents to Mergeway records in specification v1.
type: docs
mode: reference
weight: 120
bookToC: true
---

# Open Knowledge Format mapping

> **Normative v1.** This page applies to repositories declaring `mergeway.version: 1` and is normative.

## Recognized sources

An entity include that matches a `.md` or `.okf` file uses the [OKF v0.3 concept discovery rules](https://github.com/open-knowledge-format/open-knowledge-format/blob/main/SPEC.md). The reserved filenames `index.md` and `log.md` MUST be skipped at every directory level.

A concept begins with a line containing exactly `---` and has a later closing delimiter line. Content between the delimiters is decoded as a YAML map. A document without frontmatter or without a non-empty string `type` is skipped. Malformed frontmatter is a format error.

A concept belongs to an included entity whose name equals its frontmatter `type`. Multiple entities MAY share the same include pattern. Mergeway removes `type` from the record fields. Other frontmatter entries become fields. All content after the closing delimiter becomes the string field `body`, preserving its Markdown text.

The checked example is:

{{< spec-example path="testdata/specification-v1/data/knowledge/orders.md" language="markdown" >}}

## Identity and fields

The resulting record follows ordinary [field validation](../fields/) and [reference validation](../identifiers-references/). It MUST obtain an identifier from a frontmatter field, `identifier: $path`, or a path-derived field that is also the configured identifier.

One OKF document represents exactly one record. Selectors are unsupported for OKF concepts. An `items` frontmatter key is an ordinary field. A `body` frontmatter key, if supplied, is replaced by the Markdown content.

This mapping is the complete normative OKF behavior in version 1; the external OKF vocabulary does not implicitly create Mergeway fields or constraints.
