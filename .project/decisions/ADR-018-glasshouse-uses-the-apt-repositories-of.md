---
id: ADR-018
title: glasshouse uses the apt repositories of farglass and jad, and has none of its own at the start
status: accepted
date: 2026-12-20
tags: [build, packaging]
superseded_by:
files: []
---

## Context
ADR-017 planned one apt repository of glasshouse on GitHub Pages, with packages of farglass and jad.
farglass and jad each have a signed apt repository on GitHub Pages now, for amd64 and arm64, with the suite `stable`.
The repository of jad has the package `jad`.
The repository of farglass has `farglassctl` and `farglass-client`. It has no package of the farglass host: `farglassctl install` gets the host from the signed release.

## Decision
glasshouse adds the two apt repositories to a machine and builds no repository of its own at the start.
A machine trusts each repository through its own key file, and each source entry permits only that key.
An install script in the repository of glasshouse does the steps on a minimal Debian:

- It adds the two key files and the two source entries.
- It installs `farglassctl`, `jad`, and the GNOME and KDE parts with apt.
- It runs `farglassctl install` for the farglass host.

A package `glasshouse` and its own repository come when glasshouse has a program of its own, which is the security core.

## Consequences
- glasshouse needs no package build and no signing key at the start. The work is the install script and the list of the GNOME and KDE parts.
- The install is not one apt command. It is one script.
- apt updates jad and `farglassctl`. The farglass host updates through `farglassctl update`, thus the automatic security updates of apt do not update it. A package of the farglass host in its repository removes this difference.
- Each user of jad runs `jad install --now` one time. A login from the network needs `jad gateway install`.
- The two keys are in the builds of farglass and jad. The risk of ADR-017 stays: a person who controls one of those builds can sign a package that a machine installs as root.
- The suite is `stable` and not a Debian release name. The packages must run on each Debian release that glasshouse permits.
