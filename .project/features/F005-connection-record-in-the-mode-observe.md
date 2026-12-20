---
id: F005
title: Connection record in the mode observe
status: done
phase: P02
tags: [hub, ebpf, network]
decisions: [ADR-006, ADR-007]
files: []
---

## Goal
The hub records each connection with its subject and refuses none.

## Requirements
- eBPF programs on the hooks connect, sendmsg, and bind, attached one time at the top of the cgroup tree.
- Each event has the subject, the target, the port, the protocol, and the decision that the mode enforce gives.
- The events go through a ring buffer to the hub and into the journal, as records with fields.
- The hub pins the programs and the maps, and a new start of the hub uses them again.
- A measurement gives the cost of the hooks for each connection.
- The spike on rootless podman has a result: the hooks see the traffic of a container.

## Acceptance
Tested on Debian 13, kernel 6.12, arm64 in QEMU: the verifier accepts the six programs (connect, sendmsg, and bind for IPv4 and IPv6), attached one time at the cgroup root. Each event goes through the ring buffer to the hub and into the journal as a record with GLASSHOUSE_* fields, including the decision of the mode enforce; one event per key in 10 s. The hub pins the links and maps in /sys/fs/bpf/glasshouse; a new start gave reused=6. The package with the sandboxed unit runs with CAP_BPF, CAP_NET_ADMIN, and CAP_PERFMON only (systemd-analyze security 2.1) and starts before systemd-user-sessions.service after a reboot. Measurement: 3x3000 loopback connects, mean 564 us without and 539 us with the hub, below the noise of the emulation; a KVM measurement is open. Spike: the hooks see the connect of a rootless podman container in its own cgroup; pasta connects again from the user cgroup, see docs/security.md.
