---
id: F010
title: An egress address for each user
status: planned
phase: P03
tags: [hub, ebpf, network]
decisions: [ADR-007]
files: []
---

## Goal
Each connection of a user leaves from the address that the policy gives that user.

## Requirements
- The policy gives a pool and an address for a user or a group, for IPv4 and IPv6.
- The hub puts the addresses on the interface.
- The connect and the sendmsg programs set the source address. The bind program refuses the address of a different user.
- The traffic of a jad container of the user leaves from the same address.
- A test with two users and two addresses reads the source address at a remote server.

## Acceptance
