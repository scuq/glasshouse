---
id: I012
title: Test harness: install glasshouse on a Debian virtual machine and check it without an operator
status: promoted
tags: [test, build]
promoted_to: F002
---

## Idea
One command starts a Debian virtual machine in QEMU and runs the install script of ADR-018.
It checks that farglass serves the login page and that jad starts.
The test machine has an SSH server, thus the checks run through SSH.
The same command runs on a developer computer and in GitHub Actions.

The first test host is a Mac with Apple silicon, through SSH, with QEMU from Homebrew.
There, arm64 runs with the hypervisor of macOS, and amd64 runs in emulation, which is slow.
The packages also build and install on a Debian development computer, if the developer has root there.

Hyper-V needs a Windows host with an x86 processor, or a virtual machine in Azure, and its own run.
Parallels on Apple silicon has no nested virtualization, thus Hyper-V does not start in a Windows virtual machine there.

## Why
Each proposed decision ends with a spike, and no spike can run today. A package that installs on a clean Debian is the first thing to prove.
