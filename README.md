# glasshouse - a Debian system that is a desktop in a web browser

## BLUF

glasshouse will be a normal Debian installation that you use through a web browser.
One install script installs farglass, jad, the policy hub, and the GNOME and KDE parts that Linux apps need.
The install script works, and the hub records each connection with its user and app and refuses none.
`ghctl` shows the subjects and the connections of a user, and the enforcement comes next.
Read `docs/install.md` first.

## Description

farglass shows a Linux desktop in a web browser.
jad runs each repo in one rootless podman container, with grants that end.
glasshouse puts the two on one Debian machine and adds a security core.

### The installation

glasshouse starts as a normal Debian stable installation (ADR-016, accepted).
You install a minimal Debian with the standard installer, without a desktop.
Then one install script installs farglass, jad, and the minimal GNOME and KDE parts that Linux apps need.
Updates of jad and of `farglassctl` come through apt, and the farglass host updates through `farglassctl update`.
jad starts for each user without a manual step.
The users, the disk layout, and the disk encryption are those of the Debian installer.

farglass and jad each have a signed apt repository on GitHub Pages, for amd64 and arm64 (ADR-018, accepted).
The install script adds the two repositories, installs `farglassctl` and `jad`, and runs `farglassctl install` for the farglass host.
It also adds the signed apt repository of glasshouse and installs `glasshouse-hub` from it.

### The desktop and the apps

The client browser draws the shell of farglass.
Linux apps are packages of the host, and farglass sends their windows to the shell.
A web browser is one of these packages.
jad is the editor and the development environment.

### The security core

One daemon, the policy hub, holds all rules and all grants (ADR-006, proposed).
It is a Go program, and its clients use Varlink.
Each user session, each app, and each service runs in its own cgroup, and each rule names a cgroup.
The default is deny.
The kernel enforces the rules in four ways:

- eBPF programs on the cgroup put each program in a network zone. No connection goes from one zone to a different zone without a rule (ADR-007, proposed).
- Each user can have an egress address of their own, thus a remote firewall can tell the users apart (ADR-007).
- AppArmor confines each service (ADR-008, proposed).
- The cgroup limits the memory of each user and each app (I007).

The security core is the package `glasshouse-hub`, in the apt repository of glasshouse.
`docs/core.md` and `docs/security.md` give the design.

### The admin service

A separate Go program, the admin service, shows the state, the metrics, and the security log of a machine on a dashboard (ADR-019, proposed).
An operator changes the global policy there and gets alerts.
It has its own port and its own operator accounts, and it is a client of the hub.
`ghctl` is its command-line client.
`docs/management.md` gives the design.

### Where it runs

glasshouse runs as a virtual machine first, on KVM and on Hyper-V, and on bare metal later (ADR-005, accepted).
A machine can be on a LAN or on the public internet (ADR-004, accepted).

### The state

Four decisions are accepted, and four are proposed.
The install script and the test machine work on amd64 and arm64, also in GitHub Actions (F001, F002).
The hub knows each cgroup as a subject and records each connection with its subject in the journal (F004, F005).
`ghctl` reads the subjects and follows the connections through the Varlink interface of the hub (F006).
The first spikes ran, and `docs/security.md` gives their results.
Each release tag publishes the package of the hub in the signed apt repository of glasshouse (F003).

The plan has five phases and 17 features:

- P01: a minimal Debian becomes glasshouse with one install script.
- P02: the hub runs in the mode observe and shows each connection with its user and app.
- P03: the hub enforces zones, grants, loopback separation, and the egress address.
- P04: AppArmor profiles, the host baseline, and memory limits.
- P05: the admin service with metrics, dashboard, policy changes, and alerts.

These questions are open:

- How the f9 SSH client becomes a shell app of farglass (I006).
- If the threat model in `docs/security.md` is complete (I008).
- How a machine holds a package version, and where the keys of the repositories are (I011).
- How jad becomes a part of the farglass shell, with one login (I014).

### The image design, for later

The first design was an appliance image with a read-only root and two slots.
It had an admin image for rescue, an encrypted data partition, and apps only in containers.
ADR-016 supersedes those decisions for a simple start.
The decisions stay in the records for a later phase.

## Files

- `install.sh`: the install script.
- `test/vm.sh`: the test machine in QEMU.
- `cmd/glasshouse-hub/`, `internal/`, `bpf/`: the hub and its eBPF programs.
- `cmd/ghctl/`: the command-line client.
- `internal/hubapi/io.glasshouse.Hub.varlink`: the interface description of the hub.
- `packaging/`: the Debian package and the apt repository of the hub.
- `tools/`: the development image with clang and QEMU.
- `docs/install.md`: the install script.
- `docs/testing.md`: the test machine and the checks.
- `docs/core.md`: the hub, its subjects, and its interfaces.
- `docs/security.md`: the zones, the grants, the confinement, and the threat model.
- `docs/management.md`: the admin service, the metrics, and the dashboard.
- `.project/`: the design records: decisions, features, ideas, phases, and the current focus.
- `pmm.py`: the project memory manager that reads and changes the records.
- `CLAUDE.md`: the rules for an AI agent in this repository.

## Examples

Install glasshouse on a minimal Debian and let the user alice log in:

    sudo sh install.sh --user alice

Test the install script on a Debian test machine:

    test/vm.sh test

Show your subjects, then follow the connections of all users as an operator:

    ghctl subjects
    sudo ghctl events

Run the tests and build the hub and its packages for amd64 and arm64:

    make check debs

Show the focus, the next steps, and the record counts:

    python3 .project/pmm board

Show one decision:

    python3 .project/pmm show ADR-016

## See also

- `docs/core.md`
- `docs/management.md`
- `docs/security.md`
- farglass
- jad
- apt(8)
