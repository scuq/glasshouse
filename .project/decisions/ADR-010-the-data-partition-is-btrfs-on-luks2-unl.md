---
id: ADR-010
title: The data partition is btrfs on LUKS2, unlocked by the TPM, or by a passphrase at boot
status: superseded
date: 2026-12-19
tags: [storage, security, backup, recovery]
superseded_by: ADR-016
files: []
---

## Context
The two images are read-only and the same on each machine, thus all data of a machine is on the data partition.
A backup in usual mode needs a snapshot (ADR-009).
The user wants a filesystem with snapshots, encryption if possible, and an unlock without an operator.
The candidates for the place of the key were a UEFI variable, the admin partition, and the TPM.
A UEFI variable is not secret. A program on the machine can read it, and for a virtual machine it is a file on the host.
The admin image is the same on each machine and has no place for a secret. A key in a plain partition goes with each copy of the disk.
The TPM releases a key only to a boot chain that it measured.

## Decision
The data partition is btrfs on LUKS2. systemd-repart makes it and encrypts it at the first boot.

- Automatic unlock: the TPM holds the key. The policy binds the key to the Secure Boot state and to a signature of the image key. Thus the main image and the admin image can unlock, and an update does not break the unlock.
- Recovery key: the first boot makes a recovery key and shows it one time (I001). It is the second LUKS2 key.
- No TPM: the operator sets a passphrase at the first boot. Each boot stops and asks for the passphrase on the console.
- The TPM refuses: the boot asks for the recovery key on the console.
- No console access: the admin image starts without the data partition, and its page asks for the passphrase or the recovery key. The admin image is not encrypted, thus it can show that page.
- Snapshots: each user and each service has a subvolume. A backup is a read-only snapshot that btrfs sends as a stream.
- A backup stream is plain text, thus the admin service encrypts it with a backup key before it leaves the machine.

## Consequences
- The automatic unlock protects a disk or a disk file that leaves the machine. It does not protect against a person who controls the hypervisor host or the machine as it runs.
- Without Secure Boot the TPM policy is weak. The spike of ADR-005 on the Hyper-V boot chain decides this also.
- Hyper-V and QEMU give a virtual TPM only if the operator of the host adds it. The install text must say so.
- A machine without a TPM does not start again without an operator. The image needs a text console for the passphrase, also with no local desktop (ADR-003).
- The login of the rescue mode does not open the data. Only the TPM or the recovery key does.
- The recovery key of a lost machine with a lost key cannot come back. The first boot must make the operator confirm the key.
- ZFS is not in the Debian kernel, and LVM with thin snapshots has no send stream. If btrfs fails a spike, LVM is the alternative.
- The backup target, the schedule, and the place of the backup key are open.
