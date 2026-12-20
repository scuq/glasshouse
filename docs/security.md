# glasshouse security - zones, grants, confinement, and the threat model

## BLUF

This document gives the security model of glasshouse: the trust, the zones, the grants, and the attacker that each defense stops.
It is a design, and no part exists.
The decisions ADR-006, ADR-007, and ADR-008 are proposed.
On a normal Debian installation, a person with root is trusted, and an app of the host can read the files of its user.
Read the threat model first, because it shows what the design does not stop.

## Description

### Trust

- The operator has root and is trusted. A person with root can change each rule.
- A user is trusted with their own data and not with the data of a different user.
- An app is not trusted with the network. On the host, it runs as its user and can read the files of that user.
- A jad container is not trusted. It reaches the network, the secrets, and the host folders only through grants.
- The packages of Debian, farglass, and jad are trusted as their signatures say.

### The zones

Each subject is in one zone.
No connection goes from one zone to a different zone without a rule, also on the loopback interface.

| Zone | Subjects | Egress at the start | Ingress at the start |
|---|---|---|---|
| edge | The services with a public port: `farglassd`, the admin service, the gateway of jad, an SSH server | What the service needs | Their ports only |
| system | All other services | Permitted and recorded | None |
| user | The session of one user | Public addresses | None |
| app | One app or one container | None without a grant | None |

The zone system starts open, because a normal Debian has many services with their own needs.
The record of the mode observe shows what each service uses, and an operator narrows the zone later.

### Rules and grants

A rule has a subject, a target, and an end time.
A rule with an end time is a grant.
The target is an address range with a port, or one of these classes:

| Class | Meaning |
|---|---|
| `loopback-own` | A loopback port that a program of the same user has |
| `loopback-other` | A loopback port of a different user or of a service |
| `private` | The private and link-local address ranges, for example the LAN |
| `public` | All other addresses |

The global policy sets the rules of each zone and the limits for a grant of a user.
A user answers the requests of their own apps inside those limits, as in jad today.
An operator answers each request.

The kernel sees addresses, not hostnames.
A rule with a hostname stays in the proxy of jad until a spike shows a safe way from a DNS answer to a map.

### The hooks

The hub attaches each program one time, at the top of the cgroup tree.
Each program finds the subject of the caller in a map.

| Hook | Check |
|---|---|
| connect, for IPv4 and IPv6 | The target against the rules. It also sets the source address. |
| sendmsg, for UDP | The same check for a datagram without a connect |
| bind | The address against the egress address of the user, and a record of who has each loopback port |
| socket create | Refuses a raw socket in the zones user and app |
| packet, in and out | Counts bytes for each subject, and refuses what the other hooks did not see |

### Loopback separation

Without a rule, each program of a machine reaches each loopback port.
The bind program records the user of each loopback port.
The connect program compares that user with the caller.
Thus a program of one user does not reach the development server of a different user.
A Unix socket is not a part of this check. File permissions guard it.

### The egress address

A user can have a source address of their own from a pool on the interface.
The connect program binds each connection of that user to it.
A remote firewall then sees which user connects.
The network must route the addresses of the pool to the machine.
With one address from DHCP, all users share it.

### Confinement

AppArmor is on in Debian.
Each profile starts in the complain mode and changes to the enforce mode after a test.
The order is the size of the risk:

1. `farglassd` and the login helper of farglass, because they answer the network before a login.
2. The gateway of jad, for the same reason.
3. `glasshouse-hub`, because it has the most privileges.
4. `glasshouse-admin`.

Each service of glasshouse also has the sandbox settings of systemd: a filter for system calls, no new privileges, a private `/tmp`, and read-only system paths.
The session of a user and its apps get no profile at the start, because a profile for each app is much work.

### The host baseline

The install script and later a package set these points:

- Automatic security updates through apt.
- No eBPF for a user without privileges.
- `bpf` in the list of the security modules on the kernel command line, for later use.
- The kernel settings that hide kernel addresses and limit `ptrace` to child processes.
- An SSH server, if the operator installs one, permits keys only.

Rootless podman needs user namespaces for users without privileges.
They stay on, and they make the attack surface of the kernel larger.

### Memory

Each user and each app has a memory limit through its cgroup.
systemd-oomd stops the cgroup with the highest memory pressure before the kernel selects a process.
The admin service records the memory of each cgroup and warns when one grows for hours.

### The threat model

| Attacker | What stops them | What does not |
|---|---|---|
| A remote person without an account | TLS 1.3, the login limits of farglass, the zone edge, AppArmor on the services with a public port | A defect in a service before the login |
| A user against a different user | File permissions, loopback separation, a memory limit for each user | A defect in the kernel. A shared Unix socket with wrong permissions |
| An app against its user | The zone app has no egress without a grant | The app reads and changes each file of its user |
| A jad container against its user | The grants of jad, and the zone app below them | A defect in podman or in the kernel |
| A person with the disk | Disk encryption, if the operator selected it in the Debian installer | A disk without encryption |
| A person who controls a package build | The signature limits each key to its own repository | A signed package with bad content installs as root |
| The operator, or a person with root | Nothing. The operator is trusted. | |
| The operator of the hypervisor host | Nothing | |

### The spikes

No decision is safe before these tests:

- The connect hook sees the traffic of a rootless podman container, and the source address applies to it.
- The hooks at the top of the cgroup tree cost less than a set limit for each connection.
- The bind record separates the loopback ports of two users, also for IPv6.
- A profile for `farglassd` in the enforce mode breaks no function of farglass.
- The hub starts before the first user session on a normal Debian.

### The results of the spikes

The tests of F005 ran on Debian 13 with the kernel 6.12, on arm64 in QEMU without KVM.

- The hooks see the traffic of a rootless podman container. A `connect` of a program in the container comes from the cgroup of the container, in its own network namespace. The hub gives it the kind container and the zone app.
- pasta, the network of a rootless container, runs in the cgroup of the user. It opens a second connection to the same target on the host, which the hub gives to the zone user. Thus a rule must stop the connection of the container in the container. A program with a raw socket in the container can send packets that pasta forwards and that no `connect` hook sees. The socket create hook of F007 must refuse a raw socket in the zone app.
- The DNS of a container goes to the address of pasta, `169.254.1.1`, which is a private address. pasta then asks the resolver of the host.
- pasta binds its host socket to the address of the target. The bind check of F010 must permit that bind.
- The cost of the hooks for each connection is below the noise of the emulation. Three runs of 3000 loopback connects gave a mean of 564 µs without the hub and 539 µs with it. A measurement with KVM must give the number.
- The hub starts before `systemd-user-sessions.service` after a new boot.
- After a new start of the hub, the pinned links get the new programs, and no call passes without a program.

The other spikes wait for their features: the loopback separation for F009, the source address for F010, and the profiles for F011.

## See also

- `docs/core.md`
- `docs/management.md`
- apparmor(7)
- cgroups(7)
