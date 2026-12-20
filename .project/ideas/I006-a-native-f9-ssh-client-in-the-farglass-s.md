---
id: I006
title: A native f9 SSH client in the farglass shell
status: open
tags: [apps, network, f9]
promoted_to:
---

## Idea
f9 is an SSH client with a Go backend, a Preact frontend, and a Wails window.
In a native version, the Go backend runs as a service in the session of the user.
The frontend is a shell app of farglass, and the Wails window goes away.
Each SSH connection leaves in the zone of the user, from the egress address of the user (ADR-007).
The keys of a session are secret grants of the hub (ADR-006).

## Why
f9 can run as a Linux app of the host, but then the host sends each terminal as tiles.
The client browser draws a shell app, as it draws the farglass terminal, which is faster and sharper.
The egress address for each user lets a remote firewall see which administrator connects.
ADR-003 removes the SSH server, not an SSH client, thus there is no conflict.
