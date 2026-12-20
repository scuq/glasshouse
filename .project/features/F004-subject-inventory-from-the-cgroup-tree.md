---
id: F004
title: Subject inventory from the cgroup tree
status: planned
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
