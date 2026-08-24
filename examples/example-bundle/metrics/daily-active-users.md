---
description: Count of unique users with at least one session in a UTC day.
generated:
    at: "2026-06-14T06:00:00Z"
    by: human:unknown
sources:
    - resource: https://example.com/wiki/metrics/dau
      title: Internal metrics spec
status: stable
tags:
    - growth
    - engagement
    - north-star
title: Daily Active Users
type: Metric
---

# Definition

A user is "active" on day `D` if they have at least one session whose
`session_start` falls within `[D 00:00:00Z, D+1 00:00:00Z)`.

# Source

Computed from the `events.sessions` table; see the
[Inventory Service](/services/inventory.md) for the operational context
that indirectly drives session volume.
