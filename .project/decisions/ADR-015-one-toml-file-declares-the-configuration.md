---
id: ADR-015
title: One TOML file declares the configuration of a machine
status: superseded
date: 2026-12-20
tags: [admin, config]
superseded_by: ADR-016
files: []
---

## Context
The root is read-only and the same on each machine (I010).
Without one declared file, the configuration is in many places on the data partition, and a restore or a second machine is manual work.
farglass uses TOML for its configuration.

## Decision
One TOML file gives the configuration of a machine: hostname, network, address pool, certificate source, global policy, users, and update channel.
The admin service applies the file and is the only program that writes it.
The dashboard and `ghctl` change the same file through the API.
A new machine can get the file at the first boot from the instance data of the hypervisor (ADR-013).
The model is the machine configuration of Talos Linux.

## Consequences
- The file is on the data partition, and a backup contains it. A restore on a new machine gives the same configuration.
- A secret is not plain text in the file. The file names a secret, and the admin service keeps the value sealed.
- Each service gets its configuration from the admin service, not from its own file in `/etc`. farglass and jad need a way to take it.
- The format of the file is an interface. A new image must read the file of an older image.
- The rescue mode must read the network part of the file without the data partition, or use DHCP.
