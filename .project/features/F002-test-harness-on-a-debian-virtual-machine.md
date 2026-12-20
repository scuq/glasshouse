---
id: F002
title: Test harness on a Debian virtual machine
status: in_progress
phase: P01
tags: [test]
decisions: [ADR-005, ADR-018]
files: []
---

## Goal
One command installs glasshouse on a clean Debian virtual machine and checks it without an operator.

## Requirements
- The command starts a Debian virtual machine in QEMU, for arm64 and for amd64.
- It runs the install script and checks that farglass serves the login page and that jad starts for a user.
- The checks run through SSH.
- The same command runs on a developer computer and in GitHub Actions.
- A run in Hyper-V has its own written steps.

## Acceptance
