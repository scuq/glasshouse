---
id: I004
title: jad grants as the permission model of the system
status: promoted
tags: [jad, security]
promoted_to: ADR-006
---

## Idea
Each app or project runs in a rootless container of jad. The egress, secret, and folder grants of jad, each with an end time, become the permission model of the whole system. The farglass shell shows the requests and the grants.

## Why
This is the deeper integration of farglass and jad: one place where the operator sees what each program can reach.
