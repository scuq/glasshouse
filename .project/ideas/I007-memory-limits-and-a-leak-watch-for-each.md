---
id: I007
title: Memory limits and a leak watch for each cgroup
status: open
tags: [security, memory, admin]
promoted_to:
---

## Idea
Each cgroup of ADR-006 has a soft and a hard memory limit (`memory.high`, `memory.max`).
systemd-oomd stops the cgroup with the highest memory pressure before the kernel stops a process of its own choice.
The admin service (ADR-009) reads the memory use, the memory events, and the pressure of each cgroup and keeps the trend.
If a cgroup grows for hours and does not fall, the admin service warns on the dashboard and in the shell.
The warning names the user and the app.
Each service of glasshouse has a limit and starts again after a failure.
For the kernel, the admin service reads the slab memory that the kernel cannot reclaim, and the memory of the eBPF maps.

## Why
The machine runs for months without a new boot.
A leak in farglass or in the hub closes the only door (ADR-003).
A limit for each user stops the leak of one user before it stops the sessions of all users.
