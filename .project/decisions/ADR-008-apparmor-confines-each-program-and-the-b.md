---
id: ADR-008
title: AppArmor confines each program, and the boot chain keeps BPF LSM possible
status: proposed
date: 2026-12-19
tags: [security, lsm]
superseded_by:
files: []
---

## Context
The network rules of ADR-007 do not stop each attack.
A program can read the files of a different user, load a kernel module, or remove an eBPF program.
That needs mandatory access control.
The candidates were AppArmor, SELinux, and BPF LSM.
AppArmor is on by default in Debian, and Debian packages bring their profiles. Its rules use paths, and it has no categories that separate one user from a different user.
SELinux uses labels, and its categories separate containers and users. On Debian its policy gets less maintenance, and no Debian package is tested with it. farglass has a policy module for SELinux.
BPF LSM lets the hub attach eBPF programs to the security hooks, in the same model as the network rules. It brings no policy, and each rule is new code.

## Decision
The first image uses AppArmor, because the base is Debian (ADR-002).

- Each service of glasshouse has an AppArmor profile and the sandbox settings of systemd: a seccomp filter, no new privileges, and read-only paths.
- The profiles are in the image. The build compiles them, and the boot loads them. The root is read-only, thus a running machine cannot change them.
- The profiles refuse `CAP_BPF`, `CAP_SYS_ADMIN`, and the load of a kernel module to all programs but the hub and systemd.
- The separation of one user from a different user stays with file permissions, the cgroup, and user namespaces.
- The kernel command line in the unified kernel image has `bpf` in the `lsm=` list. Thus the hub can add BPF LSM programs later without a change to the boot chain.

SELinux stays the alternative if a spike shows that AppArmor cannot keep the apps of two users apart.

## Consequences
- farglass, jad, the hub, the admin service, and the app service each need a profile and a test that proves the profile.
- A rootless podman cannot load an AppArmor profile, thus the image must load the container profile at boot.
- Rootless podman needs user namespaces for users without privileges. They make the attack surface of the kernel larger. A spike must show how much the profiles can limit them.
- A change from AppArmor to SELinux later means a new policy for each service and new labels on each data volume.
