# glasshouse management - the admin service, the metrics, and the dashboard

## BLUF

The admin service is the place where an operator sees and administers a glasshouse machine: state, statistics, metrics, policy, and alerts.
This document gives its tasks, its metrics, and its interfaces.
It is a design, and no part exists.
The decision ADR-019 is proposed.
Read `docs/core.md` first, because the admin service is a client of the hub.

## Description

### The service

`glasshouse-admin` is one Go program with a web client in it.
It runs as a system user without root.
It has its own port with TLS 1.3, thus it works when farglass does not.
The page also opens as a window in the shell of farglass.

The admin service keeps its data in memory and in files below `/var/lib/glasshouse/admin/`.
It has no database.
It pushes each change to the open pages through one WebSocket, and a page does not poll.

### The login

The admin service has its own operator accounts, with a password and a passkey.
It does not use PAM, because a program without root cannot check a password of the host.
An operator with root makes the first account on the machine with `ghctl`.
The accounts of the admin service do not change the users of the host.

### The tasks

| Task | How |
|---|---|
| Show the state of the machine | Reads the cgroup tree, systemd, and the hub |
| Show each connection and each refusal | Follows the event stream of the hub |
| Change the global policy | Sends the new policy to the hub. The hub checks it, writes it, and applies it |
| Answer the requests for grants | Calls the hub as an operator |
| Record the metrics | Reads the sources on an interval and keeps the history |
| Warn | Compares the metrics with limits and shows an alert |
| Show the updates | Reads the state of apt, and the versions of farglass and jad |

The admin service changes nothing on the host by its own hand.
Each change of a rule goes through the hub, thus the hub stays the one place that decides.

### The views of the dashboard

- Overview: the mode of the hub, the open alerts, the users with a session, and the load of the machine.
- Users and sessions: each user with their apps, containers, memory, and egress address.
- Network: the zones, the connections for each subject, and the refusals.
- Requests and grants: the open requests, and each grant with its end time.
- Policy: the global policy as text, with a check before a change and the list of the last changes.
- Memory: the use and the pressure for each cgroup, and the cgroups that grow.
- Updates: the pending security updates and the versions of farglass, jad, and the hub.
- Security log: the refusals, the logins, and the policy changes.

One written scheme gives the status colors, the alert levels, and the confirmations.
The feature of the dashboard must define it before the first view.

### The metrics

| Source | Metrics | Interval |
|---|---|---|
| The cgroup of each subject | Processor time, memory use, memory events, memory pressure, process count, disk input and output | 10 s |
| The hub | Connections permitted and refused for each subject and each rule, bytes in and out for each subject | 10 s |
| The kernel | Load, free memory, slab memory that the kernel cannot reclaim, memory of the eBPF maps | 10 s |
| The filesystems | Used and free space | 60 s |
| systemd | The state of each service of glasshouse, farglass, and jad, and the count of failed units | 10 s |
| apt | Pending updates, pending security updates, the time of the last automatic update | 1 h |
| farglass and jad | Version, sessions, containers | 60 s |

The admin service keeps each metric at 10 s for 24 hours and at 5 minutes for 30 days.
An operator can turn on an endpoint in the Prometheus text format for a monitoring system.
That endpoint is off by default.

### The alerts

| Condition | Level |
|---|---|
| The hub does not run | Critical |
| A service with a public port does not run | Critical |
| A cgroup grows for hours and does not fall | Warning |
| The memory pressure of the machine stays high | Warning |
| A filesystem is almost full | Warning |
| Security updates wait for more than one day | Warning |
| Many refusals for one subject in a short time | Warning |
| The hub is in the mode observe | Note |

An alert shows on the dashboard and as a notification in the shell of farglass.
A webhook for alerts can come later.

### The API

The client and `ghctl` use the same API.

| Route | Task |
|---|---|
| `GET /api/overview` | The state for the overview |
| `GET /api/subjects` | The subjects with zone, user, and current metrics |
| `GET /api/metrics` | The history of one metric for one subject |
| `GET /api/events` | The security log, with filters |
| `GET /api/requests`, `POST /api/requests/{id}/answer` | The requests for grants |
| `GET /api/grants`, `DELETE /api/grants/{id}` | The grants |
| `GET /api/policy`, `PUT /api/policy` | The global policy. `PUT` carries the version that the client read |
| `GET /api/updates` | The pending updates and the versions |
| `/ws` | The topics `overview`, `subjects`, `events`, `requests`, and `alerts` |

### The command

`ghctl` has two ways to a machine.
On the machine, it uses the socket of the hub.
From a different computer, it uses the API of the admin service with a token.
`ghctl status`, `ghctl subjects`, and `ghctl events` work on the machine (F006).
The other commands come with their features.

**ghctl** [**-socket** *path*] [**-json**] *command*

The option `-socket` gives the path of the socket of the hub. The default is `/run/glasshouse/hub.sock`.
The option `-json` writes one JSON object for each line, for a script.
A user sees only their own subjects and events, and an operator sees all.
The exit status is 0 on success, 1 if the hub refuses or cannot be reached, and 2 for a wrong command.

| Command | Task |
|---|---|
| `ghctl status` | The versions, the mode of the hub, the caller, and for an operator the counters. The alerts come with the admin service |
| `ghctl subjects` | The subjects with their zone |
| `ghctl events` | Follow the connections and the refusals, until Ctrl+C |
| `ghctl requests`, `ghctl answer` | List and answer the requests |
| `ghctl policy show`, `ghctl policy check`, `ghctl policy apply` | Read, check, and replace the global policy |
| `ghctl mode` | Read or set the mode of the hub |
| `ghctl operator add` | Make an operator account of the admin service, as root on the machine |

### What the admin service does not do

- It does not install a package or start an update. apt and `farglassctl` do that.
- It does not make a backup. A normal Debian installation uses the backup tool of the operator.
- It does not administer more than one machine.

## See also

- `docs/core.md`
- `docs/security.md`
- systemd-oomd(8)
