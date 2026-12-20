---
id: I007
title: Memory limits and a leak watch for each cgroup
status: promoted
tags: [security, memory]
promoted_to: F013
---

## Idea
Each cgroup of ADR-006 has a soft and a hard memory limit (`memory.high`, `memory.max`).
systemd-oomd stops the cgroup with the highest memory pressure before the kernel stops a process of its own choice.
A service of glasshouse reads the memory use, the memory events, and the pressure of each cgroup and keeps the trend.
If a cgroup grows for hours and does not fall, the service warns in the shell.
The warning names the user and the app.
farglass, jad, and the hub each have a limit and start again after a failure.
For the kernel, the service reads the slab memory that the kernel cannot reclaim, and the memory of the eBPF maps.

## Why
A machine runs for months without a new boot.
A leak in farglass or in the hub closes the door to the desktop.
A limit for each user stops the leak of one user before it stops the sessions of all users.
