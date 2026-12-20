---
id: ADR-014
title: User records are on the data partition, with passkeys, and a directory service comes later
status: superseded
date: 2026-12-20
tags: [security, users]
superseded_by: ADR-016
files: []
---

## Context
`/etc` is read-only and the same on each machine, thus it cannot hold the accounts (I009).
farglass uses the PAM stack and logind of the host.
Each rule of the hub names a user, and the egress address of ADR-007 follows the user.

## Decision
The accounts of a machine are local records on the encrypted data partition (ADR-010).

- A user logs in with a password and a passkey, as farglass does.
- The roles are operator and user. An operator can use the admin service (ADR-009). A user cannot.
- The rescue login is not an account. It is a separate record outside the data partition, because the data partition can be the defect. With a TPM, the TPM seals it on the boot partition.
- farglass, jad, and the admin service read the same records. A user logs in one time.
- A directory service through OIDC is not in the first version. The design of the records keeps a place for it.

## Consequences
- The way from the records to PAM is open. The candidate is the user database of systemd, with records that a service writes at boot.
- Without a TPM, the record of the rescue login is a salted hash on the boot partition. A person with the disk can replace it. That login does not open the data partition (ADR-010).
- A machine without its data partition has no accounts, only the rescue login.
- The home directory of each user is a subvolume with a quota, and programs cannot run from it (ADR-011).
- A later directory service needs a mapping from its groups to the two roles and to the egress addresses.
