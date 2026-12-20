package varlink

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func serve(t *testing.T, svc *Service) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "s.sock")
	l, err := Listen(path, 0o600)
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
	return path
}

func echo() *Service {
	svc := &Service{Vendor: "v", Product: "p", Version: "1", MaxConnsPerUID: 2}
	svc.Add(Interface{Name: "org.example.Echo", Description: "interface org.example.Echo\n", Methods: map[string]Handler{
		"Peer": func(_ context.Context, c *Call) error {
			return c.Reply(map[string]any{"uid": c.Peer.UID, "pid": c.Peer.PID}, false)
		},
		"Nothing": func(context.Context, *Call) error { return nil },
	}})
	return svc
}

func TestPeer(t *testing.T) {
	c, err := Dial(serve(t, echo()))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var out struct {
		UID uint32 `json:"uid"`
		PID int32  `json:"pid"`
	}
	if err := c.Call("org.example.Echo.Peer", nil, &out); err != nil {
		t.Fatal(err)
	}
	if out.UID != uint32(os.Getuid()) || out.PID != int32(os.Getpid()) {
		t.Errorf("peer uid %d pid %d, want %d %d", out.UID, out.PID, os.Getuid(), os.Getpid())
	}
	if err := c.Call("org.example.Echo.Nothing", nil, nil); !IsError(err, ErrMethodNotImplemented) {
		t.Errorf("a handler without a reply: %v", err)
	}
	if err := c.Call("org.example.Other.Peer", nil, nil); !IsError(err, ErrInterfaceNotFound) {
		t.Errorf("an unknown interface: %v", err)
	}
}

func TestConnsPerUID(t *testing.T) {
	path := serve(t, echo())
	var cs []*Client
	for range 3 {
		c, err := Dial(path)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		cs = append(cs, c)
	}
	ok := 0
	for _, c := range cs {
		if c.Call("org.example.Echo.Peer", nil, nil) == nil {
			ok++
		}
	}
	if ok != 2 {
		t.Errorf("%d connections answered, want 2", ok)
	}
}

func TestMessageTooLarge(t *testing.T) {
	path := serve(t, echo())
	c, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	big := `{"method":"org.example.Echo.Peer","parameters":{"x":"` + strings.Repeat("a", maxMessage+128<<10) + `"}}`
	_, _ = c.Write([]byte(big))
	_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
	buf := make([]byte, 1)
	_, err = c.Read(buf)
	var ne net.Error
	if err == nil || (errors.As(err, &ne) && ne.Timeout()) {
		t.Errorf("the server did not close the connection: %v", err)
	}
}
