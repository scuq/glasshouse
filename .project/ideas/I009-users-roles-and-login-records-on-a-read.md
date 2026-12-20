---
id: I009
title: Users, roles, and login records on a read-only root
status: promoted
tags: [security, users]
promoted_to: ADR-014
---

## Idea
Decide where the accounts are, because `/etc` is read-only: user records on the data partition, or a directory service through OIDC or LDAP.
Decide the roles: operator, user, and the rescue login of ADR-009.
Decide how PAM, farglass, and the admin service read the same records.

## Why
farglass uses the PAM stack and logind of the host. Each rule of the hub names a user, and the egress address of ADR-007 follows the user.
