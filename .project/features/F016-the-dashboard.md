---
id: F016
title: The dashboard
status: planned
phase: P05
tags: [admin, dashboard]
decisions: [ADR-019]
files: []
---

## Goal
An operator sees the state of the machine in the views of `docs/management.md`.

## Requirements
- One written scheme for the status colors, the alert levels, and the confirmations, before the first view.
- The views Overview, Users and sessions, Network, Requests and grants, Memory, Updates, and Security log.
- Each view updates through the WebSocket and shows a loading state and a failure state.
- The page opens in a browser and as a window in the shell of farglass.
- End-to-end tests cover the login, one view, and one update through the WebSocket.

## Acceptance
