---
id: I011
title: Release of the packages: versions, and the place of the keys
status: open
tags: [build, packaging, security]
promoted_to:
---

## Idea
ADR-018 gives the start: farglass and jad each build and sign their own apt repository. The farglass host stays an install of `farglassctl`.
Two points are open:

- How a machine holds a version when a new one has a defect.
- When and where the keys move to a host or a token of the owner.

## Why
Each machine installs the packages of the repository as root, thus the release procedure and the key are a security decision.
