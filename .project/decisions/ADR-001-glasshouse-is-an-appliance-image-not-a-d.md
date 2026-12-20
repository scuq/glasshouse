---
id: ADR-001
title: glasshouse is an appliance image, not a distribution
status: superseded
date: 2026-12-19
tags: [scope, security]
superseded_by: ADR-016
files: []
---

## Context
The goal is a small Linux system that runs on many machines. It is a remote desktop in a web browser from the first boot, with farglass and jad. Linux From Scratch, NixOS, and Talos Linux were the models. A distribution owns the security fixes of each package: kernel, OpenSSL, Mesa, podman, PAM, Chromium. Talos can do that because its userland is about 12 binaries. A desktop is not that small.

## Decision
glasshouse builds packages only for its own parts (ADR-012). For all other software, it takes the packages and the security fixes of an upstream distribution. It ships one composed, signed image: the base, farglass, jad, and the security core. The model is Talos: an immutable root, A/B updates, no SSH, no local desktop.

## Consequences
The work is the composition, the update path, and the integration of farglass and jad, not package maintenance. A rolling release is a new image built from the upstream security updates. glasshouse can fix a package only as fast as the upstream does. The system has no local display, thus it needs no support for GPU output or suspend.
