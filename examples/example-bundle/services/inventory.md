---
type: Service
title: Inventory Service
description: Tracks stock levels and reservations for the warehouse.
resource: https://example.com/services/inventory
tags: [inventory, warehouse]
timestamp: 2026-06-14T06:00:00Z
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

# Citations

[1] [Service docs](https://example.com/docs/inventory)
