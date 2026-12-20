# glasshouse core - the hub, its subjects, and its interfaces

## BLUF

The glasshouse core is the policy hub.
It is one daemon that knows each user, app, and service of a machine and decides what each one can reach.
This document gives its parts, its model, and its interfaces.
The hub records each connection and refuses none, and `ghctl` reads it through Varlink.
The rules and the mode enforce come in P03.
Read `docs/security.md` for the rules and `docs/management.md` for the admin service.

## Description

### The parts

| Part | Kind | Runs as | Task |
|---|---|---|---|
| `glasshouse-hub` | Go daemon | root, in a sandbox | Holds the rules and the grants, loads the eBPF programs, answers its clients |
| eBPF programs | C, in the binary of the hub | The kernel | Check each connection and send each event to the hub |
| `glasshouse-admin` | Go server with a web client | A system user | API, dashboard, metrics, and policy changes |
| `ghctl` | Go command | The caller | Command-line client of the hub and of the admin service |
| AppArmor profiles | Text files | The kernel | Confine the services |

`glasshouse-hub` and `glasshouse-admin` are names for the work.
The hub is small, because it has the most privileges.
The dashboard, the metrics store, and the login are in the admin service, which has no root.

### The subjects

A subject is a cgroup.
systemd puts each user, each app, and each service in a cgroup of its own, thus the hub needs no agent in a program.

| Kind | Place in the cgroup tree | Example |
|---|---|---|
| user | `user.slice/user-UID.slice` | All programs of one user |
| app | A scope below the user manager | An app that farglass starts |
| container | A podman scope below the user manager | A jad container |
| service | `system.slice/NAME.service` | `farglassd` |

The hub reads the cgroup tree at its start and follows each new cgroup.
A rule for a user applies to each cgroup below that user.
An app or a container can have a narrower rule of its own.
A cgroup that the hub does not know gets the rules of its nearest known parent.

### The modes

The hub has two modes.
In the mode observe, it records each connection and refuses none.
In the mode enforce, it refuses each connection that no rule permits.
A new machine starts in the mode observe, thus the hub cannot break an install.
An operator changes the mode when the record shows what the rules must permit.

### The interface of the hub

The clients use Varlink on the socket `/run/glasshouse/hub.sock`.
The interface is `io.glasshouse.Hub`.
The hub gets the user and the cgroup of each caller from the socket, not from the message.
The file `internal/hubapi/io.glasshouse.Hub.varlink` is the interface description, and a test compares it with the code.

| Method | Caller | Task |
|---|---|---|
| `Caller` | Each user | Give the user, the operator right, and the subject of the caller |
| `Subjects` | Each user, for their own subjects | List the subjects with their zone |
| `Rules` | Each user, for their own subjects | List the rules and the grants |
| `Request` | A client, for a subject of its user | Ask for a grant |
| `Answer` | The user of the subject, or an operator | Permit or refuse a request, with an end time |
| `Revoke` | The user of the subject, or an operator | End a grant |
| `Events` | Each user, for their own subjects | A stream of the connections, the refusals, and the changes |
| `Mode` | Each user reads, an operator sets | Read or set the mode |
| `Policy` | An operator | Read, check, and replace the global policy |
| `Stats` | An operator | Counters for each subject and each rule |

An operator is the user root or a member of the group `glasshouse-admin`.
The package of the hub makes the group.
The hub reads the groups of a caller from the socket at connect time, thus a new member must connect again.
A user can give a grant only inside the limits of the global policy.

The methods `Caller`, `Subjects`, `Events`, `Mode`, and `Stats` work (F006).
`Mode` accepts only `observe` until the mode enforce exists, and `Stats` gives the counters of the eBPF programs, not yet for each subject.
The hub limits the connections to 256, and to 16 for each user.
A client that follows the events and is more than 1024 events behind loses its connection, thus a slow client cannot make the hub wait.

### The files

- `/etc/glasshouse/policy.d/*.toml`: the global policy. Only the hub writes it, through the method `Policy`.
- `/var/lib/glasshouse/grants.json`: the grants with their end times.
- `/sys/fs/bpf/glasshouse/`: the links of the eBPF programs and the maps that the hub pins.
- The journal: each refusal and each change, as a record with fields.

A sketch of a policy file:

```toml
[zone.user]
egress = ["public"]            # each user reaches public addresses
loopback = "own"               # and only their own loopback ports

[zone.app]
egress = []                    # an app reaches nothing without a grant

[user.alice]
egress_address = "192.0.2.21"  # the source address of each connection of alice

[limits]
user_grant = ["public"]        # a user cannot give a grant for a private address
```

### The life of a connection

1. A program calls `connect`.
2. The eBPF program on the connect hook reads the cgroup of the program.
3. It finds the subject and its rules in a map.
4. If a rule permits the target, it sets the source address of the user and permits the call.
5. If no rule permits the target, it refuses the call in the mode enforce and permits it in the mode observe.
6. It sends an event to the hub.
7. The hub writes the event to the journal and sends it to each client that follows the subject.

A client such as jad can then ask for a grant with `Request`, and the user answers in the shell.

### The record

In the mode observe, each event goes to the journal as a record with fields:

| Field | Value |
|---|---|
| `GLASSHOUSE_HOOK` | `connect`, `sendmsg`, or `bind` |
| `GLASSHOUSE_PROTOCOL` | `tcp`, `udp`, or the number of the protocol |
| `GLASSHOUSE_TARGET` | The address and the port |
| `GLASSHOUSE_CLASS` | `loopback`, `private`, `public`, or `any` |
| `GLASSHOUSE_SUBJECT` | The cgroup path of the subject |
| `GLASSHOUSE_KIND`, `GLASSHOUSE_ZONE`, `GLASSHOUSE_UNIT` | The kind, the zone, and the unit of the subject |
| `GLASSHOUSE_EXACT` | `false` if the subject is an ancestor, because no scan saw the cgroup |
| `GLASSHOUSE_UID`, `GLASSHOUSE_PID`, `GLASSHOUSE_COMM` | The user, the process, and the name of the program |
| `GLASSHOUSE_COUNT` | The calls with the same key since the last record |
| `GLASSHOUSE_ENFORCE`, `GLASSHOUSE_REASON` | The decision that the mode enforce gives, and its reason |

The eBPF programs send one event for each cgroup, hook, protocol, address, and port in 10 s, because a QUIC server calls `sendmsg` for each datagram.
Each event carries the IDs of the cgroup and of six ancestor levels.
If the hub does not know the cgroup, it uses the nearest ancestor that it knows, then the user of the process.
Each minute, the hub writes the counters of the programs: the calls, the events, and the events that a full ring buffer dropped.

To read the records:

```sh
journalctl -u glasshouse-hub -o json GLASSHOUSE_ENFORCE=refuse
```

### Start and stop

The hub starts before the first user session, thus no program of a user runs without the rules.
If the hub stops, the kernel continues to enforce the last rules, and no new grant is possible.
At a new start, the hub gives each pinned link its new program.
After a new boot, no rule applies until the hub runs.
An operator with root can remove the programs with `glasshouse-hub -remove`.
The option `-socket` changes the path of the socket, for a test.
That is the way out if a rule locks the operator out.

### The plan

| Phase | Result |
|---|---|
| P01 | A minimal Debian becomes glasshouse with one install script |
| P02 | The hub runs in the mode observe and shows each connection with its user and app |
| P03 | The hub enforces zones, grants, loopback separation, and the egress address |
| P04 | AppArmor profiles, the host baseline, and memory limits |
| P05 | The admin service: API, metrics, dashboard, policy changes, alerts |

P05 needs only P02, thus the admin service can start while P03 and P04 run.
`python3 .project/pmm list` shows the features of each phase.

## See also

- `docs/management.md`
- `docs/security.md`
- bpf(2)
- cgroups(7)
- varlink.org
