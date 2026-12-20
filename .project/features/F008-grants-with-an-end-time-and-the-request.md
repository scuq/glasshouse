---
id: F008
title: Grants with an end time and the request flow
status: planned
phase: P03
tags: [hub, grants, jad]
decisions: [ADR-006]
files: []
---

## Goal
A client asks for a grant, the user or an operator answers, and the grant ends at its time.

## Requirements
- The methods `Request`, `Answer`, `Revoke`, and `Rules`.
- A user answers for their own subjects, inside the limits of the global policy. An operator answers for all.
- The hub keeps the grants in `/var/lib/glasshouse/grants.json` and removes each one at its end time.
- jad asks the hub for the egress of a container. Its proxy stays for rules with a hostname.
- The shell of farglass shows an open request and takes the answer.
- `ghctl requests` and `ghctl answer` work on the machine.

## Acceptance
