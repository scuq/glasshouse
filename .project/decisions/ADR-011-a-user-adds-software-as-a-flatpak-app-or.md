---
id: ADR-011
title: A user adds software as a Flatpak app or in a jad container, and an operator adds a system extension
status: proposed
date: 2026-12-19
tags: [apps, storage, security]
superseded_by:
files: []
---

## Context
The root is read-only, thus apt does not work on a machine that runs (ADR-002).
A new image for each program of each user is not possible.
I003 names three candidates: Flatpak, jad containers, and system extensions of systemd.
Each added program must run in its own cgroup, because the cgroup is the subject of each rule (ADR-006).

## Decision
Software comes to a machine in three ways, and none of them changes the image.

- Desktop apps: a user installs a Flatpak app on the data partition. Flatpak brings its own runtime, thus the app does not depend on the packages of the root. Each app starts in its own cgroup, in a zone app with no egress grant (ADR-007).
- Development tools and services: a user makes a jad container. In the container, the package manager of any distribution works.
- System parts, for example a driver or an agent: an operator adds a signed system extension through the admin service (ADR-009). The machine refuses an extension without a signature that it trusts.

apt on the host is not possible, and the root gets no writable layer.

## Consequences
- The data partition holds the Flatpak apps and the container images, each in a subvolume with a quota (ADR-010).
- An app updates apart from the image. The admin service must show the app updates and their age.
- The Flatpak source is a policy of the hub: the operator sets which remote a user can use.
- A user can also put a program file in a home directory and start it. If the home directories permit that is open.
- A system extension can break the next image. The admin service must check each extension against a new image before the change of the slot.
- A spike must prove that a Flatpak app shows in the headless compositor of farglass and starts in its own cgroup.
