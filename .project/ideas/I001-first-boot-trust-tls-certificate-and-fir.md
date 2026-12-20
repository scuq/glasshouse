---
id: I001
title: First-boot trust: TLS certificate and first login before a user exists
status: promoted
tags: [security, first-boot]
promoted_to: ADR-013
---

## Idea
Decide how a new machine gets a TLS certificate that the browser trusts and how the first operator logs in. Passkeys and WebTransport need a secure context and a stable hostname. The candidates are these: a one-time PIN on the local console or in the cloud instance data. ACME with DNS-01 for a LAN. ACME with HTTP-01 or TLS-ALPN-01 for a public machine. A certificate from an overlay network.

## Why
This is the hardest product question. ADR-004 says the design must work on a LAN and on the public internet. A weak first boot lets an attacker claim a public machine before the owner does.
