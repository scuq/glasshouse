---
id: P01
title: A Debian machine that becomes glasshouse with one script
status: in_progress
---

## Goal
A minimal Debian that becomes glasshouse with one install script, from the apt repositories of farglass and jad. Each risky assumption of the security core has a spike.

## Exit criteria
On a minimal Debian in QEMU and in Hyper-V, the install script of ADR-018 installs glasshouse, and a browser shows the farglass login.
The test harness of I012 does that install and checks it without an operator.
ADR-006, ADR-007, and ADR-008 are accepted or changed.
