---
id: F012
title: Host baseline of the install
status: planned
phase: P04
tags: [security, install]
decisions: [ADR-008, ADR-016]
files: []
---

## Goal
The install sets the security baseline of `docs/security.md` on the host.

## Requirements
- Automatic security updates through apt, also for the repositories of farglass, jad, and glasshouse.
- No eBPF for a user without privileges.
- `bpf` in the list of the security modules on the kernel command line.
- The kernel settings that hide kernel addresses and limit `ptrace`.
- If an SSH server is installed, it permits keys only.
- `ghctl status` shows each point of the baseline that is not set.

## Acceptance
