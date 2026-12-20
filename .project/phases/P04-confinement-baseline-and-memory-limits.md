---
id: P04
title: Confinement, baseline, and memory limits
status: planned
---

## Goal
Each service with a public port and each service of glasshouse has an AppArmor profile and a systemd sandbox. The host has a security baseline and memory limits.

## Exit criteria
The profiles of farglass, the gateway of jad, the hub, and the admin service are in the enforce mode, and the test harness passes.
The install sets the host baseline.
Each user and each app has a memory limit, and a test with a leak shows a warning.
ADR-008 is accepted or changed.
