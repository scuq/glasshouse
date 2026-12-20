// Package hubapi implements the Varlink interface io.glasshouse.Hub of the
// policy hub (F006, docs/core.md).
package hubapi

import (
	"context"
	_ "embed"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/scuq/glasshouse/internal/record"
	"github.com/scuq/glasshouse/internal/subject"
	"github.com/scuq/glasshouse/internal/varlink"
)

// Name is the name of the interface.
const Name = "io.glasshouse.Hub"

// Socket is the path of the socket of the hub.
const Socket = "/run/glasshouse/hub.sock"

// AdminGroup is the group of the operators.
const AdminGroup = "glasshouse-admin"

// The errors of the interface.
const (
	ErrPermissionDenied = Name + ".PermissionDenied"
	ErrModeUnavailable  = Name + ".ModeUnavailable"
)

// ModeObserve is the only mode until F007 adds the mode enforce.
const ModeObserve = "observe"

// Description is the interface description in the Varlink IDL.
//
//go:embed io.glasshouse.Hub.varlink
var Description string

// Subject is a cgroup of the machine.
type Subject struct {
	ID   uint64  `json:"id"`
	Path string  `json:"path"`
	Kind string  `json:"kind"`
	Zone string  `json:"zone"`
	UID  *int    `json:"uid,omitempty"`
	Unit *string `json:"unit,omitempty"`
}

// Event is one connection, one send to an address, or one bind.
type Event struct {
	Time     string  `json:"time"`
	Hook     string  `json:"hook"`
	Protocol string  `json:"protocol"`
	Target   string  `json:"target"`
	Class    string  `json:"class"`
	Subject  Subject `json:"subject"`
	Exact    bool    `json:"exact"`
	PID      uint32  `json:"pid"`
	UID      uint32  `json:"uid"`
	Comm     string  `json:"comm"`
	Count    uint64  `json:"count"`
	Enforce  string  `json:"enforce"`
	Reason   string  `json:"reason"`
}

// The parameters and the replies of the methods.
type (
	CallerIn  struct{}
	CallerOut struct {
		UID      uint32   `json:"uid"`
		Operator bool     `json:"operator"`
		Subject  *Subject `json:"subject,omitempty"`
	}
	SubjectsIn  struct{}
	SubjectsOut struct {
		Subjects []Subject `json:"subjects"`
	}
	EventsIn  struct{}
	EventsOut struct {
		Event Event `json:"event"`
	}
	ModeIn struct {
		Set *string `json:"set,omitempty"`
	}
	ModeOut struct {
		Mode string `json:"mode"`
	}
	StatsIn  struct{}
	StatsOut struct {
		Calls    uint64 `json:"calls"`
		Events   uint64 `json:"events"`
		Dropped  uint64 `json:"dropped"`
		Subjects int    `json:"subjects"`
		Clients  int    `json:"clients"`
	}
	PermissionDeniedError struct {
		Method string `json:"method"`
	}
	ModeUnavailableError struct {
		Mode string `json:"mode"`
	}
)

// FromSubject gives the interface form of a subject.
func FromSubject(s subject.Subject) Subject {
	out := Subject{ID: s.ID, Path: s.Path, Kind: string(s.Kind), Zone: string(s.Zone)}
	if s.UID >= 0 {
		uid := s.UID
		out.UID = &uid
	}
	if s.Unit != "" {
		unit := s.Unit
		out.Unit = &unit
	}
	return out
}

// FromEvent gives the interface form of an event.
func FromEvent(ev record.Event) Event {
	verdict := "permit"
	if !ev.Enforce.Permit {
		verdict = "refuse"
	}
	return Event{
		Time:     ev.Time.UTC().Format(time.RFC3339Nano),
		Hook:     ev.Hook.String(),
		Protocol: ev.Protocol,
		Target:   ev.Target.String(),
		Class:    string(ev.Class),
		Subject:  FromSubject(ev.Subject),
		Exact:    ev.Exact,
		PID:      ev.PID,
		UID:      ev.UID,
		Comm:     ev.Comm,
		Count:    ev.Count,
		Enforce:  verdict,
		Reason:   ev.Enforce.Reason,
	}
}

// Inventory gives the subjects of the machine.
type Inventory interface {
	All() []subject.Subject
}

// Hub serves the interface.
type Hub struct {
	Inventory Inventory
	// Stats gives the counters of the eBPF programs.
	Stats func() (calls, events, dropped uint64, err error)
	// ProcRoot is the root of the proc filesystem, /proc by default.
	ProcRoot string
	// AdminGID gives the group ID of AdminGroup. The default reads
	// /etc/group at each call, thus a new group works without a restart.
	AdminGID func() (uint32, bool)

	mu   sync.Mutex
	subs map[*sub]struct{}
}

// subBuffer is the number of events that a client can be behind. A client
// that is more behind loses its connection, thus a slow client cannot make
// the hub wait or grow.
const subBuffer = 1024

type sub struct {
	ch   chan Event
	uid  uint32
	all  bool
	gone chan struct{}
}

// Interface gives the interface for a varlink.Service.
func (h *Hub) Interface() varlink.Interface {
	return varlink.Interface{Name: Name, Description: Description, Methods: h.Methods()}
}

// Methods gives the handler of each method.
func (h *Hub) Methods() map[string]varlink.Handler {
	return map[string]varlink.Handler{
		"Caller":   h.caller,
		"Subjects": h.subjects,
		"Events":   h.events,
		"Mode":     h.mode,
		"Stats":    h.stats,
	}
}

// Publish gives an event to each client that follows the events and can see
// its subject. It does not wait for a client.
func (h *Hub) Publish(ev record.Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.subs) == 0 {
		return
	}
	e := FromEvent(ev)
	for s := range h.subs {
		if !s.all && (e.Subject.UID == nil || uint32(*e.Subject.UID) != s.uid) {
			continue
		}
		select {
		case s.ch <- e:
		default:
			delete(h.subs, s)
			close(s.gone)
		}
	}
}

// Clients gives the number of clients that follow the events.
func (h *Hub) Clients() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.subs)
}

func (h *Hub) operator(p varlink.Peer) bool {
	if p.UID == 0 {
		return true
	}
	get := h.AdminGID
	if get == nil {
		get = lookupAdminGID
	}
	gid, ok := get()
	return ok && p.InGroup(gid)
}

func lookupAdminGID() (uint32, bool) {
	g, err := user.LookupGroup(AdminGroup)
	if err != nil {
		return 0, false
	}
	gid, err := strconv.ParseUint(g.Gid, 10, 32)
	return uint32(gid), err == nil
}

// visible reports whether the caller can see s.
func visible(p varlink.Peer, op bool, s subject.Subject) bool {
	return op || (s.UID >= 0 && uint32(s.UID) == p.UID)
}

func (h *Hub) deny(c *varlink.Call) error {
	return c.Fail(ErrPermissionDenied, PermissionDeniedError{Method: Name + "." + c.Method})
}

func (h *Hub) caller(_ context.Context, c *varlink.Call) error {
	out := CallerOut{UID: c.Peer.UID, Operator: h.operator(c.Peer)}
	if path, ok := h.cgroupOf(c.Peer.PID); ok {
		s := FromSubject(h.lookup(path))
		out.Subject = &s
	}
	return c.Reply(out, false)
}

// cgroupOf reads the cgroup path of a process from the proc filesystem.
func (h *Hub) cgroupOf(pid int32) (string, bool) {
	if pid <= 0 {
		return "", false
	}
	root := h.ProcRoot
	if root == "" {
		root = "/proc"
	}
	b, err := os.ReadFile(filepath.Join(root, strconv.Itoa(int(pid)), "cgroup"))
	if err != nil {
		return "", false
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		if path, ok := strings.CutPrefix(line, "0::"); ok {
			return path, true
		}
	}
	return "", false
}

// lookup gives the subject of a cgroup path, with its ID from the inventory.
func (h *Hub) lookup(path string) subject.Subject {
	for _, s := range h.Inventory.All() {
		if s.Path == path {
			return s
		}
	}
	return subject.Classify(path)
}

func (h *Hub) subjects(_ context.Context, c *varlink.Call) error {
	op := h.operator(c.Peer)
	out := SubjectsOut{Subjects: []Subject{}}
	for _, s := range h.Inventory.All() {
		if visible(c.Peer, op, s) {
			out.Subjects = append(out.Subjects, FromSubject(s))
		}
	}
	slices.SortFunc(out.Subjects, func(a, b Subject) int { return strings.Compare(a.Path, b.Path) })
	return c.Reply(out, false)
}

func (h *Hub) events(ctx context.Context, c *varlink.Call) error {
	if !c.More {
		return c.Fail(varlink.ErrExpectedMore, nil)
	}
	s := &sub{ch: make(chan Event, subBuffer), uid: c.Peer.UID, all: h.operator(c.Peer), gone: make(chan struct{})}
	h.mu.Lock()
	if h.subs == nil {
		h.subs = map[*sub]struct{}{}
	}
	h.subs[s] = struct{}{}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.subs, s)
		h.mu.Unlock()
	}()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case e := <-s.ch:
			if err := c.Reply(EventsOut{Event: e}, true); err != nil {
				return err
			}
		case <-s.gone:
			// The client was too slow. An error ends its connection.
			return errSlow
		}
	}
}

type slowError struct{}

func (slowError) Error() string { return "hubapi: the client reads too slowly" }

var errSlow error = slowError{}

func (h *Hub) mode(_ context.Context, c *varlink.Call) error {
	var in ModeIn
	if err := c.Decode(&in); err != nil {
		return c.Fail(varlink.ErrInvalidParameter, map[string]string{"parameter": "set"})
	}
	if in.Set != nil {
		if !h.operator(c.Peer) {
			return h.deny(c)
		}
		if *in.Set != ModeObserve {
			return c.Fail(ErrModeUnavailable, ModeUnavailableError{Mode: *in.Set})
		}
	}
	return c.Reply(ModeOut{Mode: ModeObserve}, false)
}

func (h *Hub) stats(_ context.Context, c *varlink.Call) error {
	if !h.operator(c.Peer) {
		return h.deny(c)
	}
	out := StatsOut{Subjects: len(h.Inventory.All()), Clients: h.Clients()}
	if h.Stats != nil {
		if calls, events, dropped, err := h.Stats(); err == nil {
			out.Calls, out.Events, out.Dropped = calls, events, dropped
		}
	}
	return c.Reply(out, false)
}
