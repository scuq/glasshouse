---
id: ADR-004
title: glasshouse runs on a LAN and on the public internet
status: accepted
date: 2026-12-19
tags: [scope, security, network]
superseded_by:
files: []
---

## Context
The trust at the first boot depends on where the machine runs. A machine on the public internet can get a certificate through ACME with a public name. A machine on a LAN possibly has no public name and no inbound connection.

## Decision
glasshouse supports both: a machine on a LAN and a machine on the public internet.

## Consequences
The first-boot design (I001) must work without a public name and without an inbound connection. It must also be safe when the login page is open to the internet from the first second. The limits for each address and the security log of farglass are necessary from the first boot.
