---
id: ADR-013
title: First boot: a one-time PIN claims the machine, and the certificate comes from ACME DNS-01 or an own CA
status: superseded
date: 2026-12-20
tags: [security, first-boot, tls]
superseded_by: ADR-016
files: []
---

## Context
A new machine has no user and no certificate that a browser trusts (I001).
The machine can be on a LAN with no public name and no inbound connection, or on the public internet (ADR-004).
Each web app from a container needs a subdomain of its own, thus the certificate must be a wildcard (ADR-011).
ACME with HTTP-01 or TLS-ALPN-01 gives no wildcard certificate.
Passkeys and WebTransport need a secure context and a stable hostname.

## Decision
The first operator claims the machine with a one-time PIN.

- The machine makes the PIN at the first boot and prints it on the console.
- As an alternative, the instance data of the hypervisor gives the PIN or the full machine configuration (ADR-015).
- The operator opens the claim page and types the PIN. The PIN ends at its first use.
- In the claim step, the operator makes their account with a passkey (ADR-014) and sets the rescue login (ADR-009). The machine shows the recovery key, and the operator confirms it (ADR-010).

The operator selects the source of the certificate:

- ACME with DNS-01: the operator has a public domain and gives the machine a token for the DNS provider. The machine gets a wildcard certificate with no inbound connection. This works on a LAN and on the public internet.
- An own certificate authority: the machine makes it at the first boot and signs its wildcard certificate. Each client computer installs the certificate of that authority one time.

Before the claim, the machine uses its own certificate authority, unless the instance data gives the DNS token.
The console prints the fingerprint of that authority below the PIN.

## Consequences
- With the own certificate authority, the browser shows a warning on the claim page. The operator must compare the fingerprint with the console before the PIN goes into the page.
- A machine on the public internet is open before the claim. The PIN must be long, the claim page has the limits for each address, and the PIN ends after a set time.
- The DNS token can change the domain of the operator. The machine keeps it as a sealed secret, and the install text must ask for a token for one zone only.
- With the own certificate authority, the names of the machine and of each subdomain must resolve. The operator must add a wildcard record to the DNS of the LAN.
- A machine with no console access and no instance data cannot get its first operator.
- Each path needs its own test: two certificate sources and two PIN sources.
- A certificate from an overlay network is not a part of the design.
