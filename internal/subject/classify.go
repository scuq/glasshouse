// Package subject keeps the subjects of the hub: each cgroup of the machine,
// with its kind, its user, and its zone (F004, ADR-006).
package subject

import (
	"strconv"
	"strings"

	"github.com/scuq/glasshouse/internal/zone"
)

// Kind is the kind of a subject.
type Kind string

// The kinds of docs/core.md. KindOther is a cgroup outside the tree of
// systemd, for example the root.
const (
	KindUser      Kind = "user"
	KindApp       Kind = "app"
	KindContainer Kind = "container"
	KindService   Kind = "service"
	KindOther     Kind = "other"
)

// Subject is one cgroup.
type Subject struct {
	// ID is the cgroup ID: the inode number of the cgroup directory, which
	// is the value of bpf_get_current_cgroup_id.
	ID uint64
	// Path is the path below the root of the cgroup tree, such as
	// "/system.slice/ssh.service".
	Path string
	Kind Kind
	// UID is the user of a user, app, or container below a user slice, or
	// -1.
	UID int
	// Unit is the name of the systemd unit, such as "ssh.service" or
	// "app-firefox-1234.scope". It is empty for a user slice.
	Unit string
	Zone zone.Zone
}

// edgeUnits are the services with a public port (docs/security.md).
var edgeUnits = map[string]bool{
	"farglassd.service":        true,
	"jad-gateway.service":      true,
	"ssh.service":              true,
	"glasshouse-admin.service": true,
}

// Classify gives the kind, the user, the unit, and the zone of a cgroup path.
// A cgroup below a unit belongs to that unit, thus a podman container below
// an app scope is a container, and a cgroup below a service is that service.
func Classify(path string) Subject {
	s := Subject{Path: path, Kind: KindOther, UID: -1, Zone: zone.System}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		return s
	}
	switch parts[0] {
	case "system.slice":
		return service(s, parts[1:])
	case "init.scope":
		s.Kind = KindService
		s.Unit = "init.scope"
		return s
	case "machine.slice":
		if len(parts) > 1 {
			s.Kind = KindContainer
			s.Unit = parts[1]
			s.Zone = zone.App
		}
		return s
	case "user.slice":
		return user(s, parts[1:])
	}
	return s
}

func service(s Subject, parts []string) Subject {
	for _, p := range parts {
		if strings.HasSuffix(p, ".service") || strings.HasSuffix(p, ".scope") {
			s.Kind = KindService
			s.Unit = p
			if edgeUnits[p] {
				s.Zone = zone.Edge
			}
			return s
		}
	}
	return s
}

func user(s Subject, parts []string) Subject {
	if len(parts) == 0 {
		return s
	}
	uid, ok := sliceUID(parts[0])
	if !ok {
		return s
	}
	s.Kind = KindUser
	s.UID = uid
	s.Zone = zone.User
	// The user manager: user@UID.service. Each unit below it belongs to the
	// user. A container or a scope is an app.
	if len(parts) < 2 || parts[1] != "user@"+strconv.Itoa(uid)+".service" {
		return s
	}
	for _, p := range parts[2:] {
		switch {
		case isContainer(p):
			s.Kind = KindContainer
			s.Unit = p
			s.Zone = zone.App
			return s
		case strings.HasSuffix(p, ".scope") && p != "init.scope":
			s.Kind = KindApp
			s.Unit = p
			s.Zone = zone.App
			// A container below this scope is still a container.
		case strings.HasSuffix(p, ".service") && s.Kind == KindUser:
			s.Unit = p
		}
	}
	return s
}

// sliceUID reads the UID of "user-1000.slice".
func sliceUID(p string) (int, bool) {
	rest, ok := strings.CutPrefix(p, "user-")
	if !ok {
		return 0, false
	}
	rest, ok = strings.CutSuffix(rest, ".slice")
	if !ok {
		return 0, false
	}
	uid, err := strconv.Atoi(rest)
	if err != nil || uid < 0 {
		return 0, false
	}
	return uid, true
}

// isContainer reports whether a unit is the scope of a podman container:
// libpod-ID.scope, but not the monitor libpod-conmon-ID.scope.
func isContainer(p string) bool {
	id, ok := strings.CutPrefix(p, "libpod-")
	if !ok || strings.HasPrefix(id, "conmon-") {
		return false
	}
	id, ok = strings.CutSuffix(id, ".scope")
	return ok && len(id) == 64 && strings.Trim(id, "0123456789abcdef") == ""
}
