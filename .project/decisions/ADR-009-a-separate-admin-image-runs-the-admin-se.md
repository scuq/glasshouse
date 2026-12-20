---
id: ADR-009
title: A separate admin image runs the admin service and is the rescue system
status: superseded
date: 2026-12-19
tags: [admin, recovery, update, hub]
superseded_by: ADR-016
files: []
---

## Context
ADR-003 makes farglass the only door, thus a machine with a failed farglass has no operator (I002).
I005 asks for one command and one API for the machine.
The hub of ADR-006 must stay small, thus it cannot hold a dashboard, a metrics store, or a backup function.
The user wants a separate process that administers the system, sets the global policy, and collects statistics and metrics, with a dashboard.
The user also wants it on its own A/B partitions, thus restore, repair, and backup are always possible from there.

## Decision
glasshouse has a second image, the admin image, with its own two slots, its own dm-verity, and its own updates.
The admin image holds the admin service and its own unified kernel image.
It contains no part of farglass and no file of the main root.

The machine uses the admin image in two modes:

- Usual mode: the main system attaches the admin image as a portable service of systemd. The admin service runs from its own file tree on the kernel of the main system.
- Rescue mode: the boot loader starts the admin image as the system, with its own kernel. The main root does not run.

The boot loader counts the boot tries. A boot of a main slot is good only when farglass serves the login page. If the two slots of the main root fail, it starts the rescue mode. An operator can also select the rescue mode for the next boot.

The admin service does these tasks:

- It gives the API of the machine and its own web page with a dashboard. It has its own port, TLS, and login, and it needs no farglass.
- It writes the global policy. It sends each change to the hub, and the hub decides and enforces (ADR-006).
- It collects the events and the metrics of the hub and of the cgroups, and it keeps the history (I007).
- It controls the updates and the rollback of the two images.
- It makes and restores the backup of the data partition. The targets are S3-compatible storage and an SSH or SFTP server.

In rescue mode, the admin service has the same page with fewer functions.
An operator can select a slot, write an image again, check and repair a filesystem, back up, and restore.

## Consequences
- The disk has six partitions or more: the boot partition, two for the main root, two for the admin image, and the data partition. The admin image must be small.
- An update of one image cannot break the other image. The API between the admin service and the hub must stay compatible across versions, because the two images change at different times.
- The admin port is a second public door (ADR-004). It is in the zone edge of ADR-007, with the same limits and the same certificate (ADR-013).
- The rescue mode has its own login, apart from the accounts of the main system. The first boot sets it (ADR-013). ADR-014 gives the place of its record.
- A backup in usual mode needs a snapshot of the data partition. ADR-010 gives the filesystem and the encryption.
- The hub keeps no history and has no dashboard. The admin service has fewer privileges than the hub and its own AppArmor profile (ADR-008).
- The command-line client of the API is `ghctl`, a Go program. It changes the machine configuration only through the API (ADR-015).
- The admin service and the app service are Go programs, as the hub is (ADR-006).
- A spike must prove two points. A portable service can reach the socket of the hub and the cgroup tree. The boot loader starts the admin image after the main slots fail.
