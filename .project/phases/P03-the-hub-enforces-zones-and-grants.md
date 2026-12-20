---
id: P03
title: The hub enforces zones and grants
status: planned
---

## Goal
The hub refuses each connection that no rule permits: zones, grants with an end time, loopback separation, and the egress address of a user.

## Exit criteria
In the mode enforce, an app without a grant reaches no address, and a grant opens the target until its end time.
A program of one user cannot connect to a loopback port of a different user.
Each connection of a user with an egress address leaves from that address.
jad asks the hub for its grants.
An operator with root can go back to the mode observe.
ADR-006 and ADR-007 are accepted or changed.
