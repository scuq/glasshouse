---
id: ADR-003
title: The browser is the only seat: web shell, and Linux apps only from containers
status: superseded
date: 2026-12-19
tags: [scope, farglass]
superseded_by: ADR-016
files: []
---

## Context
The global goal is Linux kernel to web: do all in the web browser.
farglass draws the shell in the client browser. It also sends each Linux app window from a headless Wayland compositor as tiles.
The largest part of the attack surface of a desktop is not the compositor. It is the apps and their libraries: a browser, a toolkit, Mesa.
The user decides: a minimal Debian with farglass and jad, and each app, also an app with a window, comes from a container.

## Decision
The host has the shell and no app. Each app runs in a container.

- The host image holds a minimal Debian, farglass with its compositor, jad, podman, the hub, and the app service of glasshouse (ADR-011).
- Shell apps: the client browser draws them. Examples are the terminal and the settings of farglass, the pages of jad, and the f9 client (I006).
- Linux apps: an app runs in a container and gets the Wayland socket of the session. farglass sends its windows to the shell, as it does for an app of the host.
- Web apps from a container: the shell shows the page of a program that listens on a port in its container.
- farglass does not install an app and does not decide what an app can reach. The app service of glasshouse does that. The launcher of farglass shows the desktop entries that the app service writes.

The machine has no SSH server and no local desktop.
An operator administers it through the browser and through the admin service (ADR-009).

## Consequences
- The compositor and the sound service stay in the host image. Mesa, the toolkits, and each app are only in a container.
- An app in a container uses the compositor as an app of the host does in farglass 0.4.1. The compositor takes shared-memory buffers only, and farglass is made for a host with no GPU. Thus each app draws with the processor, in a container and on a host alike, and a page with 3D graphics is slow. GPU use on bare metal later needs a change to the compositor of farglass.
- The compositor reads data from a container that is not trusted, and it runs as the user. It has no security context for each client, and all apps share one clipboard. A spike must show what a hostile app can do through the Wayland socket.
- The web browser is not in the host image. Brave is the first recipe (ADR-011).
- The video redirection of farglass uses a socket of the session and a browser extension. A spike must show that it works from a container.
- If farglass does not start, no operator can reach the desktop, thus the rescue mode of ADR-009 is necessary. The first login needs a trusted TLS certificate before a user exists (ADR-013).
