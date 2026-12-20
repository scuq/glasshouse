---
id: I010
title: One machine configuration that an operator declares
status: promoted
tags: [admin, config]
promoted_to: ADR-015
---

## Idea
One file gives the configuration of a machine: hostname, network, address pool, policy, users, update channel. The admin service applies it. A new machine can get it at the first boot from the instance data of the hypervisor. The model is the machine configuration of Talos Linux.

## Why
The root is read-only and the same on each machine. Without one declared file, the configuration is in many places on the data partition, and a restore or a second machine is manual work.
