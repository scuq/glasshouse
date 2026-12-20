---
id: F002
title: Test harness on a Debian virtual machine
status: done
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
test/vm.sh test passes all five checks on arm64 (local, TCG) and amd64 (local, full emulation), and in GitHub Actions on amd64 with KVM (run 50675177154, job vm). docs/testing.md gives the steps for Hyper-V.
