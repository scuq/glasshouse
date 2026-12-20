---
id: F001
title: Install script for a minimal Debian
status: planned
phase: P01
tags: [install]
decisions: [ADR-016, ADR-018]
files: []
---

## Goal
One script makes a minimal Debian a glasshouse machine.

## Requirements
- The script adds the apt repositories of farglass and jad, each with its own key file.
- It installs `farglassctl`, `jad`, and the GNOME and KDE parts, and it runs `farglassctl install`. It does not install `farglass-client`.
- The farglass host stays an install of `farglassctl`, not a package.
- jad starts for each user without a manual `jad install --now`, and the gateway of jad is installed.
- The list of the GNOME and KDE parts is in the script, each part with its reason.
- A second run of the script changes nothing.
- `docs/install.md` gives the steps and the result.

## Acceptance
