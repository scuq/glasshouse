---
id: ADR-005
title: glasshouse runs as a virtual machine first, also in Hyper-V, and on bare metal later
status: accepted
date: 2026-12-19
tags: [scope, platform]
superseded_by:
files: []
---

## Context
The exit criteria of P01 name a virtual machine on amd64 and arm64, and no hypervisor.
The user wants glasshouse as a virtual machine, also on a Windows computer in Hyper-V, and on bare metal later.

## Decision
The first targets are virtual machines: KVM with QEMU, and Hyper-V on Windows.
Bare metal is a later target.
No design decision can depend on one hypervisor or on a hypervisor at all.

## Consequences
- The image contains the virtio drivers and the Hyper-V guest drivers (`hv_vmbus`, `hv_storvsc`, `hv_netvsc`), also in the initrd.
- The build gives one image in three disk formats: raw, qcow2, and VHDX.
- A generation 2 virtual machine of Hyper-V starts with UEFI. Its Secure Boot has fixed certificate templates and possibly accepts no key of the owner. Thus the boot chain needs the signed shim of Debian and a machine owner key, or Secure Boot is off. A spike must prove which.
- A hypervisor refuses a second MAC address on a virtual interface by default. Thus the network design puts more than one address on one interface and uses no macvlan (ADR-007).
- A virtual TPM is not always there. A design that needs a TPM must say what occurs without one.
- Bare metal adds an installer that writes the image to a disk, the firmware packages, and a local console for the first boot (I001). These are not in P01.
