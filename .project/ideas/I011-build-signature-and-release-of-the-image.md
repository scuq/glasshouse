---
id: I011
title: Build, signature, and release of the images
status: open
tags: [build, update, security]
promoted_to:
---

## Idea
Two points have a decision for the start:

- The scheduled build runs in GitHub Actions. Its runners have KVM for the boot tests.
- The image key and the Secure Boot key are secrets of that build. A person who controls the repository can sign an image. Before a machine holds real data, the keys must move to a host or a token of the owner.

Three points are open:

- How a machine finds and checks a new image.
- Which release channels exist.
- How a build lists its packages and their known defects.

## Why
ADR-002 names a scheduled, signed build, and ADR-009 adds a second image. The image key opens each data partition through the TPM policy (ADR-010), thus its protection is a security decision.
