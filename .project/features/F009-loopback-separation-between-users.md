---
id: F009
title: Loopback separation between users
status: planned
phase: P03
tags: [hub, ebpf, network]
decisions: [ADR-007]
files: []
---

## Goal
A program of one user cannot connect to a loopback port of a different user.

## Requirements
- The bind program records the user of each loopback port, for IPv4 and IPv6.
- The connect and the sendmsg programs refuse a loopback target of a different user without a rule.
- A rule can permit one loopback port of a service for all users.
- farglass, jad, and the admin service work with the separation on.
- A test with two users proves the refusal and the permit.

## Acceptance
