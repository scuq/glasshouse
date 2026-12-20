---
id: ADR-012
title: farglass, jad, and the parts of glasshouse come into the image as Debian packages
status: superseded
date: 2026-12-20
tags: [build, base, packaging]
superseded_by: ADR-017
files: []
---

## Context
mkosi builds the image from Debian packages (ADR-002).
farglass 0.4.1 comes as a signed tarball that `farglassctl` installs and updates. Only its desktop client has a Debian package.
jad comes with an install script.
An install tool that downloads and replaces programs does not fit a read-only root.

## Decision
farglass, jad, the hub, the admin service, and the app service each build as a Debian package.
The build of glasshouse has its own signed package repository for them.
mkosi installs a minimal Debian and these packages, each at a pinned version.
The image has no compiler, no package manager that can write, and no tool that is not necessary for a service of the image.
An update of farglass or jad on a machine is a new image.

## Consequences
- farglass and jad each need a package build for amd64 and arm64, with systemd units, the PAM file, and no self-update on glasshouse.
- The packages also install on a usual Debian, which gives a second way to test them.
- The package repository and its key are a part of the release pipeline (I011).
- The list of the packages in the image is the minimal toolset. Each addition needs a reason, because each package is attack surface and update work.
- A debug tool for an operator does not come from the image. It comes from a container or from the rescue mode (ADR-009).
