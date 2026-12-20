---
id: F006
title: Varlink interface of the hub and the first ghctl
status: planned
phase: P02
tags: [hub, api]
decisions: [ADR-006]
files: []
---

## Goal
A client reads the subjects and follows the events through Varlink, and `ghctl` shows them.

## Requirements
- The interface `io.glasshouse.Hub` on `/run/glasshouse/hub.sock`, with the methods `Subjects`, `Events`, `Mode`, and `Stats`.
- The hub gets the user and the cgroup of the caller from the socket.
- A user sees only their own subjects. A member of the group `glasshouse-admin` sees all.
- `ghctl status`, `ghctl subjects`, and `ghctl events` work on the machine.
- The interface description is a file in the repository, and a test compares it with the code.

## Acceptance
