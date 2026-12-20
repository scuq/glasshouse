---
id: F013
title: Memory limits and the leak watch
status: planned
phase: P04
tags: [memory]
decisions: [ADR-006]
files: []
---

## Goal
A leak of one user or one app does not stop the machine, and an operator sees it.

## Requirements
- Each user and each app has a soft and a hard memory limit through its cgroup. The policy gives the values.
- systemd-oomd is on and stops the cgroup with the highest memory pressure.
- farglass, jad, and the hub each have a limit and start again after a failure.
- A cgroup that grows for hours and does not fall gives a warning with the user and the app.
- A test with a program that leaks shows the warning and the stop.

## Acceptance
