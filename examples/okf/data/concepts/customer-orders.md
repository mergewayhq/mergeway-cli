---
type: Knowledge
title: Customer Orders
description: One row per completed customer order across all channels.
tags: [sales, orders, revenue]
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
  - title: Order ingestion runbook
    id: order-ingestion
    resource: https://example.com/commerce/orders/runbook
stale_after: "2027-03-01T00:00:00Z"
status: stable
---
# Schema

| Column | Type | Description |
| --- | --- | --- |
| `order_id` | STRING | Globally unique order identifier. |

# Joins

Joined with the customer concept on `customer_id`.
