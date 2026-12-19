---
id: I008
title: Threat model: name each attacker and the defense that stops them
status: open
tags: [security]
promoted_to:
---

## Idea
Write one list of the attackers:

- A remote person without an account.
- A user against a different user.
- An app against its user.
- A person with the disk.
- The operator of the hypervisor host.

For each one, name the decision that stops them, or say that nothing does.

## Why
ADR-006 to ADR-010 are defenses without a written attacker. Without the list, a spike cannot show that a defense is sufficient or that one is missing.
