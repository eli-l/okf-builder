---
description: Tracks stock levels and reservations for the warehouse.
generated:
    at: "2026-06-14T06:00:00Z"
    by: human:unknown
resource: https://example.com/services/inventory
sources:
    - resource: https://example.com/docs/inventory
      title: Service docs
status: stable
tags:
    - inventory
    - warehouse
title: Inventory Service
type: Service
---

# API

| Method | Path | Purpose |
|--------|------|---------|
| `GET` | `/stock/{sku}` | Current quantity. |
| `POST` | `/reservations` | Reserve N units. |

# Examples

```bash
curl https://example.com/stock/FLM-petg-black-175
```

# Related

- Stock movements feed the [Daily Active Users metric](/metrics/daily-active-users.md) only indirectly; this service is operational, not user-facing.
