---
id: P01
title: Foundation and spikes
status: planned
---

## Goal
A repository that builds one bootable image, the design decisions accepted or changed, and each risky assumption proved or refuted by a spike.

## Exit criteria
An image boots in QEMU on amd64 and arm64 and in Hyper-V, and it shows the farglass login in a browser.
Each proposed decision is accepted or changed.
The test harness of I012 starts an image and checks it without an operator.
