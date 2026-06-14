---
type: Metric
title: Daily Active Users
description: Count of unique users with at least one session in a UTC day.
tags: [growth, engagement, north-star]
timestamp: 2026-06-14T06:00:00Z
---

# Definition

A user is "active" on day `D` if they have at least one session whose
`session_start` falls within `[D 00:00:00Z, D+1 00:00:00Z)`.

# Source

Computed from the `events.sessions` table; see the
[Inventory Service](/services/inventory.md) for the operational context
that indirectly drives session volume.

# Citations

[1] [Internal metrics spec](https://example.com/wiki/metrics/dau)
