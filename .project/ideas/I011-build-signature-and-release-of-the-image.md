---
id: I011
title: Build, signature, and release of the images
status: open
tags: [build, update, security]
promoted_to:
---

## Idea
Decide the pipeline in five points:

- Where the scheduled build runs.
- Where the image key and the Secure Boot key are.
- How a machine finds and checks a new image.
- Which release channels exist.
- How a build lists its packages and their known defects.

## Why
ADR-002 names a scheduled, signed build, and ADR-009 adds a second image. The image key opens each data partition through the TPM policy (ADR-010), thus its protection is a security decision.
