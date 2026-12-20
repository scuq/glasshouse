# glasshouse - a Linux system that is a desktop in a web browser from the first boot

## BLUF

glasshouse will be a small Debian system image that you use only through a web browser.
The host runs the farglass desktop, jad, and a security core, and each app, also the Brave browser, runs in a container.
One policy hub decides what each user and each app can reach, and the kernel enforces it.
The repository holds the design records and no code, and no image exists.
Read the records with `python3 .project/pmm board` first.

## Description

The global goal is Linux kernel to web: a kernel, a thin signed base, and a web browser as the only seat.
farglass shows a Linux desktop in a web browser.
jad runs each repo in one rootless podman container, with grants that end.
glasshouse puts the two on one system image and adds a security core, an app service, and an admin service.

### The system image

glasshouse is an appliance image, not a distribution (ADR-001, accepted).
The base is a minimal Debian stable.
mkosi builds the image with a read-only root, and a machine updates through two slots (ADR-002, accepted).
farglass, jad, and the parts of glasshouse come into the image as Debian packages (ADR-012, accepted).
A new image from the Debian security updates is the rolling release.

The image has no SSH server, no local desktop, no compiler, and no app.
apt does not work on a machine that runs.

### The desktop and the apps

The client browser draws the shell of farglass (ADR-003, accepted).
jad is the editor and the development environment.
Each app runs in a container, and farglass sends the windows of the app to the shell.

An app is a recipe: a text file that names the base image, the packages, and what the app needs (ADR-011, accepted).
The app service of glasshouse builds a container from the recipe, starts it, and builds it again for security updates.
Brave is the first recipe and the web browser of the system.
A user can write a recipe, for example for Firefox.
A program runs only in a container: the home directories do not permit the start of a program file.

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

### Administration and rescue

A second image, the admin image, holds the admin service (ADR-009, proposed).
The admin service gives the API of the machine and a dashboard, sets the global policy, keeps the metrics, and controls updates and backups.
It has its own port and its own login, and it needs no farglass.
`ghctl` is the command-line client of that API.
One TOML file declares the configuration of a machine, and the admin service applies it (ADR-015, accepted).
Backups go to S3-compatible storage or to an SSH or SFTP server.
If the two slots of the main system fail, the machine starts the admin image as a rescue system, with a separate login.

### The first boot and the users

The first operator claims a new machine with a one-time PIN from the console or from the instance data of the hypervisor (ADR-013, accepted).
The certificate comes from ACME with DNS-01 or from a certificate authority of the machine, and the operator selects which.
The accounts are local records on the data partition, with passkeys (ADR-014, accepted).
A directory service through OIDC comes later.

### The data

All data of a machine is on one data partition: btrfs on LUKS2, with snapshots for backups (ADR-010, accepted).
The TPM unlocks it.
Without a TPM, each boot asks for a passphrase on the console.

### Where it runs

glasshouse runs as a virtual machine first, on KVM and on Hyper-V, and on bare metal later (ADR-005, accepted).
A machine can be on a LAN or on the public internet (ADR-004, accepted).

### The state

Eleven decisions are accepted.
Four are proposed: the hub, the network zones, AppArmor, and the admin image.
Each of the four names the spikes that must prove it, and no spike ran.
These questions are open:

- How the f9 SSH client becomes a shell app of farglass (I006).
- How the machine limits and watches the memory of each cgroup (I007).
- Which attackers the design stops (I008).
- How a machine finds a new image, and which release channels exist (I011).
- How a test starts and checks an image in a virtual machine (I012).
- How jad becomes a part of the farglass shell, with one login (I014).

## Files

- `.project/`: the design records: decisions, ideas, phases, and the current focus.
- `pmm.py`: the project memory manager that reads and changes the records.
- `CLAUDE.md`: the rules for an AI agent in this repository.

## Examples

Show the focus, the next steps, and the record counts:

    python3 .project/pmm board

Show one decision:

    python3 .project/pmm show ADR-006

## See also

- farglass
- jad
- mkosi(1)
- systemd-sysupdate(8)
