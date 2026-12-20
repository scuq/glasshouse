---
id: I008
title: Threat model: name each attacker and the defense that stops them
status: open
tags: [security]
promoted_to:
---

## Idea
`docs/security.md` has the first threat model: a table of the attackers, what stops each one, and what does not.
Review the table after each spike of P02 and P03, and add an attacker that the table does not have.

## Why
A defense without a written attacker cannot be tested. The table shows that an app of the host can read the files of its user, which no decision stops.
