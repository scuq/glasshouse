---
id: F004
title: Subject inventory from the cgroup tree
status: done
phase: P02
tags: [hub]
decisions: [ADR-006]
files: []
---

## Goal
The hub knows each user, app, container, and service of the machine as a subject with a zone.

## Requirements
- The hub reads the cgroup tree at its start and follows each new and each removed cgroup.
- It gives each cgroup a kind: user, app, container, or service, as in `docs/core.md`.
- A cgroup that it does not know gets the subject of its nearest known parent.
- An app that farglass starts and a jad container each show as their own subject, with the correct user.
- A test covers a cgroup that starts and stops in less than one second.

## Acceptance
glasshouse-hub reads the cgroup tree at its start (64 subjects on the test machine) and scans it every 2 s and on an unknown cgroup ID, at most every 200 ms. Classify gives user, app, container, service, or other, as in docs/core.md, with the zone; unit tests cover 19 paths. On the test machine, a rootless podman container of alice showed as kind container, zone app, and its podman and pasta processes as user alice. Each event carries six ancestor cgroup IDs; an unknown cgroup gets its nearest known ancestor, then the user of the process (TestShortCgroup: a cgroup that starts and stops between two scans). A removed cgroup stays known for 60 s for late events.
