---
id: I002
title: Recovery when farglass does not start: rollback and emergency path
status: promoted
tags: [update, recovery]
promoted_to: ADR-009
---

## Idea
The boot counts tries for the new slot. A health check passes only when farglass serves the login page. If the check fails, the machine boots the other slot. A minimal emergency path stays for the case that both slots fail.

## Why
ADR-003 makes farglass the only way to the machine. An update that breaks farglass loses the machine if no rollback exists.
