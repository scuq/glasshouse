---
id: P02
title: The hub in the mode observe
status: in_progress
---

## Goal
The hub runs on a glasshouse machine, knows each subject, and records each connection with its user and app. It refuses nothing.

## Exit criteria
The package `glasshouse-hub` installs from an apt repository of glasshouse on amd64 and arm64.
`ghctl events` shows each connection of a farglass session and of a jad container with the correct user and subject.
The test harness shows no failed function of farglass or jad with the hub installed.
The spikes of ADR-006 and ADR-007 have a result.
