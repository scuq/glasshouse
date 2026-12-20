---
id: ADR-016
title: glasshouse starts as a normal Debian installation with farglass, jad, and the security core
status: accepted
date: 2026-12-20
tags: [scope, base]
superseded_by:
files: []
---

## Context
The first design was an image with a read-only root, two slots, an admin image, an encrypted data partition, and apps only in containers (ADR-001 to ADR-003, ADR-009 to ADR-015).
That design needs an image build, a release with signatures, a rescue system, an app service, and a first-boot procedure before the first machine runs.
farglass and jad run on a normal Debian today.
The user decides a simple start.

## Decision
glasshouse is a normal Debian stable installation that an operator uses as each Debian installation.

- The operator installs a minimal Debian with the standard installer, without a desktop.
- One package, `glasshouse`, comes from the apt repository of ADR-017. It installs farglass, jad, and the minimal parts of GNOME and KDE that Linux apps need.
- Linux apps are packages of the host. They show through the compositor of farglass, as in farglass today. A web browser is one of these packages.
- Updates come through apt, with automatic security updates.
- The users, the disk layout, and the disk encryption are those of the Debian installer. farglass logs a user in through PAM.
- The security core stays: the hub, the network zones, and AppArmor (ADR-006 to ADR-008). It comes later as a package.

The image design is not rejected. The superseded decisions hold it for a later phase.

## Consequences
- A machine works after a Debian install and one apt command. The spikes of the security core can run on such a machine.
- The root is not read-only and has no second slot. After a bad update, the operator repairs the machine by hand or from a snapshot of the virtual machine.
- The libraries of each app are on the host, thus the attack surface of the host is larger than with apps in containers.
- A person with root can change each rule and each profile. The operator is trusted.
- The operator can install an SSH server. It is the second door if farglass does not start.
- farglass makes a self-signed certificate, and the operator can set an own certificate in its configuration.
- The Debian kernel and the signed boot chain of Debian are in use without a change. A test must show the install in Hyper-V with Secure Boot (ADR-005).
- The list of the GNOME and KDE parts is open. Each part needs a reason.
- A preseed file or a script that does the install in one step can come later.
