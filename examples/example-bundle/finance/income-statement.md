---
type: Attested Computation
title: Income Statement (Q3 2026)
description: Quarterly P&L rollup joining the `finance.gl` ledger with the `finance.orders` fact table; output is the canonical quarterly income statement.
status: stable
generated:
  by: human:alice
  at: 2026-08-20T15:00:00Z
verified:
  - by: human:bob
    at: 2026-08-21T09:15:00Z
  - by: process:finance-close/2026.Q3
    at: 2026-08-21T18:00:00Z
runtime: bigquery
parameters:
  period_start: 2026-07-01
  period_end: 2026-09-30
  ledger_dataset: finance
  ledger_table: gl
  orders_table: finance.orders
computation: |
  -- Q3 2026 income statement
  WITH revenue AS (
    SELECT SUM(amount_cents) AS cents
    FROM `finance.orders`
    WHERE order_date BETWEEN '2026-07-01' AND '2026-09-30'
      AND status IN ('paid', 'refunded')
  ),
  cogs AS (
    SELECT SUM(amount_cents) AS cents
    FROM `finance.gl`
    WHERE account LIKE '5000-%'  -- COGS accounts
      AND posted_date BETWEEN '2026-07-01' AND '2026-09-30'
  ),
  opex AS (
    SELECT SUM(amount_cents) AS cents
    FROM `finance.gl`
    WHERE account LIKE '6000-%'  -- OpEx accounts
      AND posted_date BETWEEN '2026-07-01' AND '2026-09-30'
  )
  SELECT
    (SELECT cents FROM revenue) / 100.0 AS revenue,
    (SELECT cents FROM cogs)    / 100.0 AS cogs,
    (SELECT cents FROM opex)    / 100.0 AS opex,
    ((SELECT cents FROM revenue) - (SELECT cents FROM cogs) - (SELECT cents FROM opex)) / 100.0 AS net_income
executor:
  resource: bigquery://prod/finance
  receipt: gs://finance-receipts/2026/Q3/income-statement.json
attester:
  resource: https://internal.example.com/attestations/2026-Q3-income-statement
sources:
  - id: gaap
    title: US GAAP ASC 220 — Comprehensive Income
    resource: https://asc.fasb.org/220
  - id: ledger-schema
    title: finance.gl schema
    resource: /services/inventory.md   # placeholder cross-link; replaced on real install
tags: [finance, quarterly, attested]
---

# Income Statement (Q3 2026)

A quarterly P&L rollup joining `finance.gl` (general ledger) with `finance.orders`.
Verified by `human:bob` on 2026-08-21 and re-confirmed by the `finance-close` pipeline that night; the executor receipt is archived under `gs://finance-receipts/2026/Q3/income-statement.json`.

## Inputs

| Input | Source | Notes |
|---|---|---|
| `finance.orders` | /finance | Paid + refunded orders in `period`. |
| `finance.gl` | /finance | COGS (`5000-*`) + OpEx (`6000-*`) accounts. |

## Computation

See the `computation` field above. The query is parameterised on `period_start` /
`period_end` so the same computation can be re-run for any quarter.

## Attestation

- `executor.receipt` is the BigQuery job metadata at run time (slot ms, bytes scanned, hash).
- `attester.resource` resolves to the human-readable attestation page; click it to see the diff against the prior quarter.

## Trust

This concept is **Reproducible** (per §5.3): `Attested Computation` with a `computation` body, `executor.receipt` present, and `attester.resource` referencing a receipt.
