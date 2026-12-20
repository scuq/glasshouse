---
id: F006
title: Varlink interface of the hub and the first ghctl
status: done
phase: P02
tags: [hub, api]
decisions: [ADR-006]
files: [internal/varlink/, internal/hubapi/, cmd/glasshouse-hub/main.go, cmd/ghctl/main.go, packaging/deb/build.sh, test/vm.sh, .github/workflows/ci.yml, docs/core.md, docs/management.md, docs/testing.md, README.md]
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
The hub serves io.glasshouse.Hub on /run/glasshouse/hub.sock with Caller, Subjects, Events, Mode, and Stats, and reads the uid, groups, pid, and cgroup of each caller from the socket. go test checks the interface description against the code, the user and operator filters, the slow client, and the size limit. On the arm64 test machine, test/vm.sh with GLASSHOUSE_LOCAL_HUB=1 passes all nine checks: ghctl status, subjects, and events work, a user sees only their own subjects, and root and a member of glasshouse-admin see all 57.
