---
id: ADR-017
title: farglass and jad come as Debian packages from an apt repository on GitHub Pages
status: superseded
date: 2026-12-20
tags: [build, packaging]
superseded_by: ADR-018
files: []
---

## Context
ADR-016 installs glasshouse with apt.
farglass 0.4.1 comes as a signed tarball that `farglassctl` installs and updates. Only its desktop client has a Debian package.
jad comes with an install script.
GitHub Pages serves static files through HTTPS, and an apt repository is a set of static files.

## Decision
farglass and jad each build a Debian package for amd64 and arm64 in GitHub Actions.
One signed apt repository on GitHub Pages holds these packages, the package `glasshouse`, and later the package of the security core.
A machine trusts the repository through one key file. The source entry permits that key for this repository only.
The package `glasshouse` has no files of its own at the start. It depends on the other packages and on the GNOME and KDE parts.

## Consequences
- The key of the repository is a secret of the build. A person who controls the build can sign a package that each machine installs as root. Before a machine holds real data, the key must move to a host or a token of the owner.
- The packages must do what `farglassctl install` and the install script of jad do today: the system user, the groups, the systemd units, and the PAM file.
- A package and the self-update of `farglassctl` must not change the same files. The package turns the self-update off.
- GitHub Pages limits the size and the traffic of a site, thus the repository keeps only the newest versions.
- The packages also install on a Debian that is not glasshouse.
- The rpm packages and the tarballs of farglass stay as they are.
