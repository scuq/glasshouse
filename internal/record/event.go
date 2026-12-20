// Package record loads the eBPF programs of the hub, reads their events, and
// gives each event its subject and the decision of the mode enforce (F005).
package record

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
	"time"

	"github.com/scuq/glasshouse/internal/subject"
	"github.com/scuq/glasshouse/internal/zone"
)

// Hook is the socket call that an eBPF program saw.
type Hook uint8

// The values of enum hook in bpf/hub.bpf.c.
const (
	HookConnect4 Hook = 1
	HookConnect6 Hook = 2
	HookSendmsg4 Hook = 3
	HookSendmsg6 Hook = 4
	HookBind4    Hook = 5
	HookBind6    Hook = 6
)

func (h Hook) String() string {
	switch h {
	case HookConnect4, HookConnect6:
		return "connect"
	case HookSendmsg4, HookSendmsg6:
		return "sendmsg"
	case HookBind4, HookBind6:
		return "bind"
	}
	return fmt.Sprintf("hook-%d", uint8(h))
}

// Bind reports whether the hook is a bind.
func (h Hook) Bind() bool { return h == HookBind4 || h == HookBind6 }

func (h Hook) v6() bool { return h == HookConnect6 || h == HookSendmsg6 || h == HookBind6 }

// Raw is struct event of bpf/hub.bpf.c, in the byte order of the machine.
// TestRawLayout compares it with the type that bpf2go generates.
type Raw struct {
	TimeNs    uint64
	Cgroup    uint64
	Ancestors [6]uint64
	Count     uint64
	Pid       uint32
	Uid       uint32
	Addr      [4]uint32
	Port      uint16
	Hook      uint8
	Family    uint8
	Type      uint8
	Protocol  uint8
	Pad       [2]uint8
	Comm      [16]byte
}

// RawSize is the size of struct event.
const RawSize = 8 + 8 + 6*8 + 8 + 4 + 4 + 16 + 2 + 1 + 1 + 1 + 1 + 2 + 16

// Decode reads one sample of the ring buffer.
func Decode(sample []byte) (Raw, error) {
	var r Raw
	if len(sample) < RawSize {
		return r, fmt.Errorf("record: a sample of %d bytes, want %d", len(sample), RawSize)
	}
	err := binary.Read(bytes.NewReader(sample[:RawSize]), binary.NativeEndian, &r)
	return r, err
}

// Target gives the address and the port of the call.
func (r Raw) Target() netip.AddrPort {
	var b [16]byte
	for i, w := range r.Addr {
		// The kernel keeps the address in network byte order. The program
		// copied each word, thus the bytes in memory are the bytes of the
		// address.
		binary.NativeEndian.PutUint32(b[4*i:], w)
	}
	var a netip.Addr
	if Hook(r.Hook).v6() {
		a = netip.AddrFrom16(b)
	} else {
		a = netip.AddrFrom4([4]byte(b[:4]))
	}
	return netip.AddrPortFrom(a, r.Port)
}

// ProtocolName gives "tcp", "udp", or the number of the protocol.
func (r Raw) ProtocolName() string {
	switch r.Protocol {
	case 6:
		return "tcp"
	case 17:
		return "udp"
	case 0:
		return "ip"
	}
	return fmt.Sprintf("%d", r.Protocol)
}

// CommString gives the name of the program.
func (r Raw) CommString() string {
	n := bytes.IndexByte(r.Comm[:], 0)
	if n < 0 {
		n = len(r.Comm)
	}
	return string(r.Comm[:n])
}

// Event is one decoded event with its subject and its decision.
type Event struct {
	Time     time.Time
	Hook     Hook
	Protocol string
	Target   netip.AddrPort
	Class    zone.Class
	PID      uint32
	UID      uint32
	Comm     string
	// Count is the number of calls with the same key since the last event.
	Count   uint64
	Cgroup  uint64
	Subject subject.Subject
	// Exact is false if Subject is an ancestor of the cgroup or the user,
	// because no scan saw the cgroup.
	Exact bool
	// Enforce is the decision that the mode enforce gives.
	Enforce zone.Decision
}

// Resolver gives the subject of a cgroup.
type Resolver interface {
	Resolve(id uint64, ancestors []uint64, uid uint32) (subject.Subject, bool)
}

// Build makes an Event from a Raw. boot is the wall time of the boot, to
// convert the monotonic time of the kernel.
func Build(r Raw, res Resolver, boot time.Time) Event {
	t := r.Target()
	s, exact := res.Resolve(r.Cgroup, r.Ancestors[:], r.Uid)
	c := zone.ClassOf(t.Addr())
	return Event{
		Time:     boot.Add(time.Duration(r.TimeNs)),
		Hook:     Hook(r.Hook),
		Protocol: r.ProtocolName(),
		Target:   t,
		Class:    c,
		PID:      r.Pid,
		UID:      r.Uid,
		Comm:     r.CommString(),
		Count:    r.Count,
		Cgroup:   r.Cgroup,
		Subject:  s,
		Exact:    exact,
		Enforce:  zone.Default(s.Zone, c, Hook(r.Hook).Bind()),
	}
}

// ErrClosed is the error of Next after Close.
var ErrClosed = errors.New("record: closed")
