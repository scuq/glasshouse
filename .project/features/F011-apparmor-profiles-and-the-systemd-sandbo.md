---
id: F011
title: AppArmor profiles and the systemd sandbox of the services
status: planned
phase: P04
tags: [security, apparmor]
decisions: [ADR-008]
files: []
---

## Goal
Each service with a public port and each service of glasshouse runs with an AppArmor profile in the enforce mode.

## Requirements
- Profiles for `farglassd`, the login helper of farglass, the gateway of jad, `glasshouse-hub`, and `glasshouse-admin`.
- Each profile starts in the complain mode. It changes to the enforce mode when the test harness passes with no record of a refusal.
- Each service of glasshouse has the sandbox settings of systemd of `docs/security.md`.
- The profiles of farglass and jad go to their repositories when they are stable.

## Acceptance
