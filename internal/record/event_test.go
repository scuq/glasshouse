package record

import (
	"bytes"
	"encoding/binary"
	"net/netip"
	"testing"
	"time"
	"unsafe"

	"github.com/scuq/glasshouse/internal/subject"
	"github.com/scuq/glasshouse/internal/zone"
)

// TestRawLayout compares Raw with the type that bpf2go generates from
// struct event, thus a change of the C struct fails here.
func TestRawLayout(t *testing.T) {
	if got := binary.Size(Raw{}); got != RawSize {
		t.Fatalf("binary.Size(Raw) = %d, RawSize = %d", got, RawSize)
	}
	if got := int(unsafe.Sizeof(hubEvent{})); got != RawSize {
		t.Fatalf("the C struct event has %d bytes, Raw has %d", got, RawSize)
	}
	offsets := []struct {
		name     string
		raw, gen uintptr
	}{
		{"Count", unsafe.Offsetof(Raw{}.Count), unsafe.Offsetof(hubEvent{}.Count)},
		{"Addr", unsafe.Offsetof(Raw{}.Addr), unsafe.Offsetof(hubEvent{}.Addr)},
		{"Port", unsafe.Offsetof(Raw{}.Port), unsafe.Offsetof(hubEvent{}.Port)},
		{"Protocol", unsafe.Offsetof(Raw{}.Protocol), unsafe.Offsetof(hubEvent{}.Protocol)},
		{"Comm", unsafe.Offsetof(Raw{}.Comm), unsafe.Offsetof(hubEvent{}.Comm)},
	}
	for _, o := range offsets {
		if o.raw != o.gen {
			t.Errorf("offset of %s: Raw %d, C %d", o.name, o.raw, o.gen)
		}
	}
}

// sample encodes r as the kernel writes it.
func sample(t *testing.T, r Raw) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := binary.Write(&b, binary.NativeEndian, r); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// word gives the uint32 that the kernel keeps for 4 bytes in network order.
func word(a, b, c, d byte) uint32 { return binary.NativeEndian.Uint32([]byte{a, b, c, d}) }

func TestDecodeTarget(t *testing.T) {
	v4 := Raw{Hook: uint8(HookConnect4), Port: 443, Addr: [4]uint32{word(192, 0, 2, 10)}, Protocol: 6}
	copy(v4.Comm[:], "curl")
	r, err := Decode(sample(t, v4))
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Target(); got != netip.MustParseAddrPort("192.0.2.10:443") {
		t.Fatalf("Target = %s", got)
	}
	if r.CommString() != "curl" || r.ProtocolName() != "tcp" {
		t.Fatalf("comm %q protocol %q", r.CommString(), r.ProtocolName())
	}

	v6 := Raw{Hook: uint8(HookSendmsg6), Port: 53, Protocol: 17, Addr: [4]uint32{
		word(0x20, 0x01, 0x0d, 0xb8), 0, 0, word(0, 0, 0, 1),
	}}
	r, err = Decode(sample(t, v6))
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Target(); got != netip.MustParseAddrPort("[2001:db8::1]:53") {
		t.Fatalf("Target = %s", got)
	}

	if _, err := Decode(make([]byte, RawSize-1)); err == nil {
		t.Fatal("Decode takes a short sample")
	}
}

type fixed struct {
	s     subject.Subject
	exact bool
}

func (f fixed) Resolve(uint64, []uint64, uint32) (subject.Subject, bool) { return f.s, f.exact }

func TestBuild(t *testing.T) {
	app := subject.Classify("/user.slice/user-1000.slice/user@1000.service/app.slice/app-x.scope")
	raw := Raw{TimeNs: uint64(time.Second), Hook: uint8(HookConnect4), Port: 443,
		Addr: [4]uint32{word(198, 51, 100, 7)}, Protocol: 6, Count: 3, Uid: 1000}
	boot := time.Unix(1_000_000, 0)
	ev := Build(raw, fixed{app, true}, boot)
	if ev.Class != zone.Public || ev.Subject.Kind != subject.KindApp || ev.Enforce.Permit {
		t.Fatalf("Build = %+v, want a public target of an app that enforce refuses", ev)
	}
	if !ev.Time.Equal(boot.Add(time.Second)) || ev.Count != 3 || ev.Hook.String() != "connect" {
		t.Fatalf("Build = %+v", ev)
	}

	bind := raw
	bind.Hook = uint8(HookBind4)
	if ev := Build(bind, fixed{app, true}, boot); !ev.Enforce.Permit {
		t.Fatal("enforce refuses a bind")
	}
}
