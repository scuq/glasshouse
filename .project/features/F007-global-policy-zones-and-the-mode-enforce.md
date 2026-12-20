---
id: F007
title: Global policy, zones, and the mode enforce
status: planned
phase: P03
tags: [hub, policy, network]
decisions: [ADR-006, ADR-007]
files: []
---

## Goal
The hub refuses each connection that no rule of the global policy permits.

## Requirements
- The global policy is TOML in `/etc/glasshouse/policy.d/`, with the zones and the target classes of `docs/security.md`.
- The method `Policy` reads, checks, and replaces the policy. A policy with an error changes nothing.
- `ghctl mode` changes between observe and enforce. A policy check shows what the mode enforce refuses, from the record.
- In the mode enforce, the zone app has no egress, and the socket create hook refuses a raw socket in the zones user and app.
- If the hub stops, the kernel continues to enforce. An operator with root can remove the programs.
- `docs/security.md` and `docs/core.md` say what the code does.

## Acceptance
