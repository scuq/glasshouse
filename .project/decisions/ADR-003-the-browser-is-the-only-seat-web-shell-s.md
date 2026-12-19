---
id: ADR-003
title: The browser is the only seat: web shell, streamed Linux apps
status: proposed
date: 2026-12-19
tags: [scope, farglass]
superseded_by:
files: []
---

## Context
The global goal is Linux kernel to web: do all in the web browser. A strict form, each program a web program, cannot run Linux programs. farglass draws the shell in the client browser and sends each Linux app window from a headless Wayland compositor as tiles and video.

## Decision
glasshouse keeps the split of farglass. The shell and the system tools are web programs. Linux apps run on the host and show as streams. The machine has no SSH server and no local desktop. An operator administers it through the browser and through a control command on the model of farglassctl and talosctl.

## Consequences
If farglass does not start, no operator can reach the machine, thus recovery needs its own path (I002). The first login needs a trusted TLS certificate before a user exists (I001). The settings of farglass become the control panel of the system: updates, network, storage.
