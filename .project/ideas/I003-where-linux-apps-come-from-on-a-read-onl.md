---
id: I003
title: Where Linux apps come from on a read-only root
status: promoted
tags: [apps]
promoted_to: ADR-011
---

## Idea
Decide the source of Linux apps: Flatpak, jad containers, or systemd system extensions. One answer for desktop apps and one for development tools is possible.

## Why
ADR-002 makes the root read-only, thus apt does not work on a running machine. The choice sets the storage layout, the update path of apps, and the sandbox of each app.
