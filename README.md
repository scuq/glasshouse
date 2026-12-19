# glasshouse - a Linux system that is a desktop in a web browser from the first boot

## BLUF

glasshouse is a plan for a small Linux system image that you use only through a web browser.
farglass is the desktop, and jad is the container manager.
The repository holds the design records and no code.
No image exists.
Three decisions are accepted, eight are proposed, and 12 questions are open.
Read the records with `python3 .project/pmm board` first.

## Description

The global goal is Linux kernel to web: a kernel, a thin verified base, and a web browser as the only seat.
farglass shows a Linux desktop in a web browser.
jad runs each repo in one rootless podman container, with grants that end.
glasshouse puts the two on one system image.

The design has 11 parts:

- An appliance image, not a distribution. glasshouse takes the packages and the security fixes of an upstream distribution and ships one signed image (ADR-001, proposed).
- A Debian base that mkosi builds, with a read-only root and A/B updates. A new image from the Debian security updates is the rolling release (ADR-002, proposed).
- A web shell and streamed Linux apps, as in farglass. The machine has no SSH server and no local desktop (ADR-003, proposed).
- A machine on a LAN or on the public internet (ADR-004, accepted).
- A virtual machine first, on KVM and on Hyper-V, and bare metal later (ADR-005, accepted).
- One policy hub that holds all rules. The kernel enforces them for each cgroup (ADR-006, proposed).
- Network zones with eBPF programs on the cgroup, and one egress address for each user (ADR-007, proposed).
- AppArmor as the mandatory access control (ADR-008, proposed).
- A separate admin image with the admin service, the dashboard, and the rescue system (ADR-009, proposed).
- An encrypted data partition with snapshots: btrfs on LUKS2, with the key in the TPM, or a passphrase at boot without a TPM (ADR-010, accepted).
- Software without a new image: Flatpak apps, jad containers, and signed system extensions (ADR-011, proposed).

The open questions are these:

- How a new machine gets a trusted TLS certificate and its first login (I001).
- How a machine recovers when farglass does not start after an update (I002).
- Where Linux apps come from on a read-only root (I003).
- If the grants of jad become the permission model of the system (I004).
- Which command and API administer the machine (I005).
- How the f9 SSH client becomes a shell app of farglass (I006).
- How the machine limits and watches the memory of each cgroup (I007).
- Which attackers the design stops (I008).
- Where the users and the roles are on a read-only root (I009).
- How an operator declares the configuration of a machine (I010).
- How the build signs and releases the images (I011).
- How a test starts and checks an image in a virtual machine (I012).

## Files

- `.project/`: the design records: decisions, ideas, phases, and the current focus.
- `pmm.py`: the project memory manager that reads and changes the records.
- `CLAUDE.md`: the rules for an AI agent in this repository.

## Examples

Show the focus, the next steps, and the record counts:

    python3 .project/pmm board

Show one decision:

    python3 .project/pmm show ADR-002

## See also

- farglass
- jad
- mkosi(1)
- systemd-sysupdate(8)
