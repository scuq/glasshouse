---
id: F014
title: The admin service: server, login, and API
status: planned
phase: P05
tags: [admin, api]
decisions: [ADR-019]
files: []
---

## Goal
The admin service runs with its own port and operator accounts and gives the API of `docs/management.md`.

## Requirements
- One Go binary without cgo, with the web client in it, as a Debian package with a systemd unit and a system user.
- TLS 1.3 on its own port. Operator accounts with a password and a passkey. `ghctl operator add` makes the first account.
- The routes and the WebSocket topics of `docs/management.md`.
- The admin service is a client of the hub and has no root.
- `ghctl` uses the API from a different computer with a token.
- The security headers, the session rules, and the login limits have tests.

## Acceptance
