---
id: I005
title: ghctl: a command-line client for the API of the admin service
status: promoted
tags: [admin]
promoted_to: ADR-009
---

## Idea
The admin service gives the API of the machine (ADR-009).
`ghctl` uses that API from a different computer: update, rollback, users, sessions, policy, backup.
It is a Go program, and it changes the machine configuration only through the API (ADR-015).

## Why
ADR-003 removes SSH. Automation needs a way to the machine that is not a web page.
