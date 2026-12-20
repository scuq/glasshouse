---
id: ADR-007
title: Network zones with eBPF on the cgroup, and one egress address for each user
status: proposed
date: 2026-12-19
tags: [network, security, ebpf]
superseded_by:
files: []
---

## Context
All users and all programs of one machine share one network stack, one loopback interface, and one source address.
A program of one user can connect to a loopback port of a different user.
A remote firewall cannot tell the users apart, because each connection leaves from the same address.
jad controls the egress of a container with a proxy in its daemon, and no other program has such a control.
The user wants segmentation, and more than one outgoing address, selected by user.

## Decision
Each cgroup is in one zone. No connection goes from one zone to a different zone without a rule, also on the loopback interface.

- Zone edge: the public ports of the machine, which are the farglass port, the admin port (ADR-009), and the ACME port. A program at the interface (XDP or tc) applies the limits for each source address before a socket sees the packet.
- Zone system: update, time, DNS, and ACME. Egress goes only to the targets that the image configuration names.
- Zone user: one zone for each user session, with the egress rules of that user.
- Zone app: one zone for each container and each app. It has no egress without a grant.

The hub (ADR-006) attaches eBPF programs to the cgroup hooks for connect, sendmsg, bind, and packets.
The connect program compares the target with the map of the cgroup.
It also sets the source address of the connection to the egress address of the user.
Thus per-user egress needs no network address translation and no network namespace for each user.

The hub assigns the egress address from a pool of addresses on the interface.
A user, a group, or an app can have its own address.
With IPv6, the pool is one prefix.
The bind program refuses a bind to the address of a different user.

glasshouse has no second rule set in nftables.

## Consequences
- The network must give the addresses: a static pool, an IPv6 prefix, or secondary addresses from a cloud provider. If the machine has one address from DHCP, all users share it and only the zone rules apply.
- The kernel sees addresses, not hostnames. For a rule with a hostname, the local resolver must be the only DNS path. The hub must put each answer into the map for the lifetime of the answer. Until a spike proves this, the proxy of jad stays for containers.
- A web browser in a container needs egress to each public address. Thus a grant can name a class of targets, for example all public addresses, and not only one host.
- The connect hooks do not see raw sockets. The user and app zones get no `CAP_NET_RAW`, and the packet program refuses what stays.
- A user can make a cgroup below their own cgroup. The programs of the parent cgroup apply there also, thus this is no way out.
- WebTransport and DNS use UDP without connect, thus the sendmsg hook must do the same checks.
- The hub can show each connection with its user, app, zone, and source address, because the event comes from the cgroup.
- If a spike finds a case that eBPF cannot do, the decision changes for that case only.
