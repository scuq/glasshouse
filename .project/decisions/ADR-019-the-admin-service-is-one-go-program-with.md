---
id: ADR-019
title: The admin service is one Go program with its own port, its own operator accounts, and no database
status: proposed
date: 2026-12-20
tags: [admin, metrics, dashboard]
superseded_by:
files: []
---

## Context
The user wants a separate process that administers the system, sets the global policy, and collects statistics and metrics, with a dashboard.
The hub must stay small, because it runs as root (ADR-006).
The first design put the admin service on an admin image (ADR-009). ADR-016 supersedes that image.
`docs/management.md` gives the full design.

## Decision
The admin service, `glasshouse-admin`, is one Go program with its web client in it.

- It runs as a system user without root and is a client of the hub. Each change of a rule goes through the hub.
- It has its own port with TLS 1.3, thus it works when farglass does not.
- It has its own operator accounts with a password and a passkey. An operator with root makes the first account with `ghctl`.
- It keeps its data in memory and in files. It has no database.
- It records the metrics of each cgroup, of the hub, and of the host. It keeps them at 10 s for 24 hours and at 5 minutes for 30 days.
- It pushes each change to the open pages through one WebSocket.
- `ghctl` uses the socket of the hub on the machine and the API of the admin service from a different computer.

## Consequences
- The admin port is one more public door. It is in the zone edge and needs an AppArmor profile (ADR-007, ADR-008).
- The operator accounts are a second set of accounts beside the users of the host. A login through PAM needs a helper with root, which this decision avoids.
- The metrics store is the work of glasshouse. An endpoint in the Prometheus text format lets a monitoring system keep a longer history.
- The admin service installs no package and makes no backup.
- The dashboard needs one written scheme for status colors, alert levels, and confirmations before its first view.
