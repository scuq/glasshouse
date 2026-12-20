---
id: F017
title: Policy changes and alerts in the admin service
status: planned
phase: P05
tags: [admin, policy, alerts]
decisions: [ADR-019, ADR-006]
files: []
---

## Goal
An operator changes the global policy on the dashboard and gets each alert.

## Requirements
- The view Policy shows the policy as text, checks a change through the hub, and shows what the change refuses.
- A change needs a confirmation and is in the security log with the operator.
- Each alert of `docs/management.md` shows on the dashboard and as a notification in the shell of farglass.
- An alert ends when its condition ends, and the log keeps it.
- `ghctl policy show`, `ghctl policy check`, and `ghctl policy apply` work.

## Acceptance
