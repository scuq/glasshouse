---
id: ADR-002
title: Debian base, built with mkosi, updated as A/B images
status: superseded
date: 2026-12-19
tags: [base, update]
superseded_by: ADR-016
files: []
---

## Context
ADR-001 needs an upstream for packages and security fixes, and a tool that builds an immutable image. farglass uses the PAM stack and logind of the host, and it is developed on Debian. The candidates were Debian with mkosi, NixOS, bootc, and Buildroot.

## Decision
The base is Debian stable. mkosi builds the image: a unified kernel image, a read-only root with dm-verity, and A/B updates through systemd-sysupdate. A scheduled build takes the Debian security updates, signs the image, and publishes it. A machine pulls the new image and starts it at the next boot.

## Consequences
The security fixes come from the Debian security team. The root is read-only, thus a program cannot come from apt on a running machine (ADR-011). An update that fails must fall back to the other slot (ADR-009). NixOS stays the alternative if a declarative configuration for each machine becomes necessary. Its costs are the time to learn it and a filesystem layout that is not standard.
