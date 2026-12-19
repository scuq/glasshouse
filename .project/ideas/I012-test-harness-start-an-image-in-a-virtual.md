---
id: I012
title: Test harness: start an image in a virtual machine and check it without an operator
status: open
tags: [test, build]
promoted_to:
---

## Idea
One command builds the image and starts it in QEMU with UEFI, a virtual TPM, and two or more addresses.
It runs checks through the serial console and the admin API.
A development image has a debug shell on the serial console, and a release image has none.
The same command runs on a developer computer and in the scheduled build.

The first test host is a Mac with Apple silicon, through SSH, with QEMU and swtpm from Homebrew.
There, arm64 runs with the hypervisor of macOS, and amd64 runs in emulation, which is slow.
A Linux virtual machine on that Mac does the build, because mkosi needs Linux and root.

Hyper-V needs a Windows host with an x86 processor, or a virtual machine in Azure, and its own run.
Parallels on Apple silicon has no nested virtualization, thus Hyper-V does not start in a Windows virtual machine there.

## Why
Each proposed decision ends with a spike, and no spike can run today. ADR-003 removes SSH, thus a test needs a different way into the machine.
