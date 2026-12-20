package hubapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/scuq/glasshouse/internal/record"
	"github.com/scuq/glasshouse/internal/subject"
	"github.com/scuq/glasshouse/internal/varlink"
	"github.com/scuq/glasshouse/internal/zone"
)

type fakeInventory []subject.Subject

func (f fakeInventory) All() []subject.Subject { return f }

// otherUID is a UID that the test process does not have.
func otherUID() int {
	if os.Getuid() == 4242 {
		return 4243
	}
	return 4242
}

func testInventory() fakeInventory {
	me := os.Getuid()
	return fakeInventory{
		subject.Classify("/"),
		subject.Classify("/system.slice/ssh.service"),
		withUID(subject.Classify("/user.slice/user-0.slice"), me),
		withUID(subject.Classify("/user.slice/user-0.slice/user@0.service/app.slice/app-foot.scope"), me),
		withUID(subject.Classify("/user.slice/user-1.slice"), otherUID()),
	}
}

func withUID(s subject.Subject, uid int) subject.Subject {
	s.UID = uid
	return s
}

// start serves a hub on a socket in a temporary directory. operator decides
// the answer of AdminGID: the test process is an operator if its group is
// the admin group.
func start(t *testing.T, operator bool) (*Hub, string) {
	t.Helper()
	gid := uint32(os.Getgid())
	if !operator {
		gid = 1 << 30
	}
	h := &Hub{
		Inventory: testInventory(),
		Stats:     func() (uint64, uint64, uint64, error) { return 7, 3, 1, nil },
		AdminGID:  func() (uint32, bool) { return gid, true },
	}
	svc := &varlink.Service{Vendor: "glasshouse", Product: "test", Version: "dev"}
	svc.Add(h.Interface())
	path := filepath.Join(t.TempDir(), "hub.sock")
	l, err := varlink.Listen(path, 0o666)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = svc.Serve(ctx, l)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	return h, path
}

func dial(t *testing.T, path string) *varlink.Client {
	t.Helper()
	c, err := varlink.Dial(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func TestSubjectsOfAUser(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root is always an operator")
	}
	_, path := start(t, false)
	var out SubjectsOut
	if err := dial(t, path).Call(Name+".Subjects", nil, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Subjects) != 2 {
		t.Fatalf("got %d subjects, want the 2 of the caller: %+v", len(out.Subjects), out.Subjects)
	}
	for _, s := range out.Subjects {
		if s.UID == nil || *s.UID != os.Getuid() {
			t.Errorf("subject %s of another user", s.Path)
		}
	}
}

func TestSubjectsOfAnOperator(t *testing.T) {
	_, path := start(t, true)
	var out SubjectsOut
	if err := dial(t, path).Call(Name+".Subjects", nil, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Subjects) != len(testInventory()) {
		t.Fatalf("got %d subjects, want all %d", len(out.Subjects), len(testInventory()))
	}
	if out.Subjects[0].Path != "/" {
		t.Errorf("the first subject is %s, want / because the list is sorted by path", out.Subjects[0].Path)
	}
	if out.Subjects[1].Unit == nil || *out.Subjects[1].Unit != "ssh.service" || out.Subjects[1].UID != nil {
		t.Errorf("ssh.service: %+v", out.Subjects[1])
	}
}

func TestOperatorMethods(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root is always an operator")
	}
	_, path := start(t, false)
	c := dial(t, path)
	err := c.Call(Name+".Stats", nil, nil)
	if !varlink.IsError(err, ErrPermissionDenied) {
		t.Errorf("Stats of a user: %v, want PermissionDenied", err)
	}
	set := "observe"
	err = c.Call(Name+".Mode", ModeIn{Set: &set}, nil)
	if !varlink.IsError(err, ErrPermissionDenied) {
		t.Errorf("Mode set by a user: %v, want PermissionDenied", err)
	}
	var m ModeOut
	if err := c.Call(Name+".Mode", nil, &m); err != nil || m.Mode != ModeObserve {
		t.Errorf("Mode read by a user: %v %q", err, m.Mode)
	}
}

func TestStatsAndMode(t *testing.T) {
	_, path := start(t, true)
	c := dial(t, path)
	var s StatsOut
	if err := c.Call(Name+".Stats", nil, &s); err != nil {
		t.Fatal(err)
	}
	if s.Calls != 7 || s.Events != 3 || s.Dropped != 1 || s.Subjects != len(testInventory()) {
		t.Errorf("stats %+v", s)
	}
	set := "enforce"
	if err := c.Call(Name+".Mode", ModeIn{Set: &set}, nil); !varlink.IsError(err, ErrModeUnavailable) {
		t.Errorf("Mode enforce: %v, want ModeUnavailable", err)
	}
}

func TestCaller(t *testing.T) {
	_, path := start(t, false)
	var out CallerOut
	if err := dial(t, path).Call(Name+".Caller", nil, &out); err != nil {
		t.Fatal(err)
	}
	if out.UID != uint32(os.Getuid()) {
		t.Errorf("uid %d, want %d", out.UID, os.Getuid())
	}
	if _, err := os.Stat("/proc/self/cgroup"); err == nil && out.Subject == nil {
		t.Error("no subject for the caller")
	}
}

func event(uid int, port uint16) record.Event {
	s := subject.Classify("/user.slice/user-0.slice")
	s.UID = uid
	return record.Event{
		Time: time.Unix(1, 0), Hook: record.HookConnect4, Protocol: "tcp",
		Target: netip.AddrPortFrom(netip.MustParseAddr("192.0.2.10"), port),
		Class:  zone.Public, Subject: s, Exact: true,
		Enforce: zone.Decision{Permit: true, Reason: "test"},
	}
}

func TestEventsOfAUser(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root is always an operator")
	}
	h, path := start(t, false)
	c := dial(t, path)
	got := make(chan Event, 4)
	go func() {
		_ = c.Stream(Name+".Events", nil, func(raw json.RawMessage) error {
			var e EventsOut
			if err := json.Unmarshal(raw, &e); err != nil {
				return err
			}
			got <- e.Event
			return nil
		})
	}()
	waitClients(t, h, 1)
	h.Publish(event(otherUID(), 1))
	h.Publish(event(os.Getuid(), 2))
	select {
	case e := <-got:
		if e.Target != "192.0.2.10:2" || e.Hook != "connect" || e.Enforce != "permit" {
			t.Errorf("event %+v, want the event of the caller", e)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no event")
	}
	c.Close()
	waitClients(t, h, 0)
}

func TestSlowClient(t *testing.T) {
	h, path := start(t, true)
	c := dial(t, path)
	block := make(chan struct{})
	ended := make(chan error, 1)
	go func() {
		ended <- c.Stream(Name+".Events", nil, func(json.RawMessage) error {
			<-block
			return nil
		})
	}()
	waitClients(t, h, 1)
	for i := range subBuffer * 4 {
		h.Publish(event(os.Getuid(), uint16(i)))
	}
	waitClients(t, h, 0)
	close(block)
	select {
	case err := <-ended:
		if err == nil {
			t.Error("the stream of a slow client ended without an error")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the connection of the slow client stays open")
	}
}

func TestEventsNeedsMore(t *testing.T) {
	_, path := start(t, false)
	err := dial(t, path).Call(Name+".Events", nil, nil)
	if !varlink.IsError(err, varlink.ErrExpectedMore) {
		t.Errorf("Events without more: %v", err)
	}
}

func TestServiceInterface(t *testing.T) {
	_, path := start(t, false)
	c := dial(t, path)
	var info struct {
		Interfaces []string `json:"interfaces"`
	}
	if err := c.Call("org.varlink.service.GetInfo", nil, &info); err != nil {
		t.Fatal(err)
	}
	if len(info.Interfaces) != 2 || info.Interfaces[1] != Name {
		t.Errorf("interfaces %v", info.Interfaces)
	}
	var d struct {
		Description string `json:"description"`
	}
	if err := c.Call("org.varlink.service.GetInterfaceDescription", map[string]string{"interface": Name}, &d); err != nil {
		t.Fatal(err)
	}
	if d.Description != Description {
		t.Error("the description differs from the embedded file")
	}
	err := c.Call(Name+".Nothing", nil, nil)
	var ve *varlink.Error
	if !errors.As(err, &ve) || ve.Name != varlink.ErrMethodNotFound {
		t.Errorf("unknown method: %v", err)
	}
}

func waitClients(t *testing.T, h *Hub, n int) {
	t.Helper()
	for range 500 {
		if h.Clients() == n {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("%d clients, want %d", h.Clients(), n)
}
