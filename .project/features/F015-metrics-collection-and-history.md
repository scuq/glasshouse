---
id: F015
title: Metrics collection and history
status: planned
phase: P05
tags: [admin, metrics]
decisions: [ADR-019]
files: []
---

## Goal
The admin service records the metrics of `docs/management.md` and keeps their history.

## Requirements
- Each source of the metrics table, at its interval.
- The history is in files: 10 s for 24 hours, and 5 minutes for 30 days.
- The store has a size limit and a test for a full disk.
- An endpoint in the Prometheus text format, off by default.
- The cost of the collection on a machine with 50 cgroups is measured.

## Acceptance
