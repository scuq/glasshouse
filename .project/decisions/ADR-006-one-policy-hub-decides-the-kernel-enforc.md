---
id: ADR-006
title: One policy hub decides, the kernel enforces, and the cgroup is the subject
status: proposed
date: 2026-12-19
tags: [security, hub, ebpf]
superseded_by:
files: []
---

## Context
glasshouse has rules in many places.
farglass has the limits for each address.
jad has the egress, secret, and folder grants.
Each systemd unit has its settings.
An operator cannot see in one place what a program can reach.
I004 proposes the grants of jad as the permission model of the system.
Several users and many programs share one machine, and the machine can be on the public internet (ADR-004).
The user wants one central hub for security and network segmentation, with eBPF where possible.

## Decision
The security core has one program that decides and four kernel mechanisms that enforce.

- The subject of each rule is a cgroup. Each user session, each app, each container, and each system service runs in its own cgroup. The cgroup path gives the user and the app.
- One daemon, the policy hub, holds all rules and all grants. A rule is a grant: a subject, a target, and an end time, as in jad. The default is deny.
- The hub has two modes. In the mode observe, it records each connection and refuses none. In the mode enforce, it refuses what no rule permits. A new machine starts in the mode observe.
- The hub is the only program that loads eBPF programs and writes their maps. farglass, jad, the admin service (ADR-019), and `ghctl` are clients on a local socket. The protocol is Varlink. A client sends a request. The hub decides, records the decision, and publishes an event to the clients that subscribe.
- The kernel enforces. eBPF programs on the cgroup control the network (ADR-007). Mandatory access control guards files and privileges (ADR-008). The cgroup limits memory, CPU, and process count (I007).
- The hub pins the programs and the maps in the BPF filesystem. If the hub stops, the kernel continues to enforce the last rules, and no new grant is possible.
- The kernel sends each refusal to the hub through a ring buffer. The hub writes it to the security log and shows it in the shell.

## Consequences
- The hub is a new component and comes as a Debian package (ADR-017). After systemd it has the most privileges, thus it must be small and in its own sandbox. Its language is Go, with the cilium/ebpf library as the loader.
- jad and farglass keep their interfaces, but their rules move to the hub. The rootless daemon of jad cannot load eBPF programs, thus it asks the hub.
- farglass is Rust and jad is Go, thus the Varlink interface needs a client in the two languages. The name of the hub is open.
- A program with `CAP_BPF` or `CAP_SYS_ADMIN` can remove an eBPF program. Thus ADR-008 must refuse these privileges to all programs but the hub.
- A spike must prove two points. The cgroup programs see the traffic of a rootless podman container. They load with the kernel lockdown of Secure Boot.
