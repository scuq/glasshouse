---
id: P05
title: The admin service
status: planned
---

## Goal
An operator sees the state, the metrics, and the security log of a machine on a dashboard, changes the global policy, and gets alerts.

## Exit criteria
The package `glasshouse-admin` installs from the apt repository.
An operator logs in with a passkey, sees each view of `docs/management.md`, and changes the policy.
The metrics have a history of 30 days.
Each alert of `docs/management.md` shows on the dashboard.
`ghctl` works on the machine and from a different computer.
ADR-019 is accepted or changed.
