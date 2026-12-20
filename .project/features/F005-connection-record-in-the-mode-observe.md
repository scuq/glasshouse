---
id: F005
title: Connection record in the mode observe
status: planned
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
