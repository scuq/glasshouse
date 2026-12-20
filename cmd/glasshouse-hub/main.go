// Command glasshouse-hub is the policy hub of glasshouse (ADR-006). It knows
// each cgroup of the machine as a subject and records each connection with
// its subject. In the mode observe, it refuses nothing (F004, F005). Its
// clients use the Varlink interface io.glasshouse.Hub (F006).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"github.com/scuq/glasshouse/internal/hubapi"
	"github.com/scuq/glasshouse/internal/journal"
	"github.com/scuq/glasshouse/internal/record"
	"github.com/scuq/glasshouse/internal/subject"
	"github.com/scuq/glasshouse/internal/varlink"
	"github.com/scuq/glasshouse/internal/version"
)

func main() {
	os.Exit(run())
}

func run() int {
	root := flag.String("cgroup-root", subject.Root, "the root of the cgroup tree")
	pin := flag.String("pin-path", record.PinPath, "the directory of the pinned programs and maps")
	scan := flag.Duration("scan-interval", 2*time.Second, "the time between two scans of the cgroup tree")
	statsEvery := flag.Duration("stats-interval", time.Minute, "the time between two records of the counters")
	socket := flag.String("socket", hubapi.Socket, "the path of the Varlink socket")
	remove := flag.Bool("remove", false, "detach the programs, remove the pins, and stop")
	showVersion := flag.Bool("version", false, "print the version and stop")
	flag.Parse()

	if *showVersion {
		fmt.Println(version.Version)
		return 0
	}
	if *remove {
		if err := record.Remove(*pin); err != nil {
			fmt.Fprintln(os.Stderr, "glasshouse-hub:", err)
			return 1
		}
		fmt.Println("glasshouse-hub: the programs are detached")
		return 0
	}

	j := journal.Open(os.Stderr)
	defer j.Close()
	fail := func(err error) int {
		_ = j.Send(journal.PriErr, err.Error(), nil)
		fmt.Fprintln(os.Stderr, "glasshouse-hub:", err)
		return 1
	}

	inv := subject.New(*root)
	if err := inv.Scan(); err != nil {
		return fail(fmt.Errorf("scan %s: %w", *root, err))
	}
	l, reused, err := record.Load(*root, *pin)
	if err != nil {
		return fail(err)
	}
	defer l.Close()

	// Each user can connect. The hub decides what a caller sees from the
	// credentials of the socket.
	hub := &hubapi.Hub{Inventory: inv, Stats: l.Stats}
	svc := &varlink.Service{Vendor: "glasshouse", Product: "glasshouse-hub", Version: version.Version,
		URL: "https://github.com/scuq/glasshouse"}
	svc.Add(hub.Interface())
	sock, err := varlink.Listen(*socket, 0o666)
	if err != nil {
		return fail(fmt.Errorf("listen on %s: %w", *socket, err))
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		if err := svc.Serve(ctx, sock); err != nil {
			_ = j.Send(journal.PriErr, "the socket stops: "+err.Error(), nil)
		}
	}()

	_ = j.Send(journal.PriNotice, "glasshouse-hub records in the mode observe", map[string]string{
		"GLASSHOUSE_VERSION":  version.Version,
		"GLASSHOUSE_MODE":     "observe",
		"GLASSHOUSE_SUBJECTS": strconv.Itoa(len(inv.All())),
		"GLASSHOUSE_REUSED":   strconv.Itoa(reused),
		"GLASSHOUSE_SOCKET":   *socket,
	})
	notify("READY=1")

	stop := make(chan struct{})
	go inv.Follow(*scan, stop)
	go func() {
		t := time.NewTicker(*statsEvery)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				calls, events, dropped, err := l.Stats()
				if err != nil {
					continue
				}
				_ = j.Send(journal.PriInfo, fmt.Sprintf("counters: %d calls, %d events, %d dropped", calls, events, dropped),
					map[string]string{
						"GLASSHOUSE_CALLS":   strconv.FormatUint(calls, 10),
						"GLASSHOUSE_EVENTS":  strconv.FormatUint(events, 10),
						"GLASSHOUSE_DROPPED": strconv.FormatUint(dropped, 10),
					})
			}
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-sig
		notify("STOPPING=1")
		close(stop)
		cancel()
		// Close ends Next. The pinned links stay attached.
		l.Close()
	}()

	boot := bootTime()
	for {
		raw, err := l.Next()
		if errors.Is(err, record.ErrClosed) {
			_ = j.Send(journal.PriNotice, "glasshouse-hub stops, the programs stay attached", nil)
			return 0
		}
		if err != nil {
			_ = j.Send(journal.PriWarning, "read an event: "+err.Error(), nil)
			continue
		}
		ev := record.Build(raw, inv, boot)
		pri, msg, fields := format(ev)
		_ = j.Send(pri, msg, fields)
		hub.Publish(ev)
	}
}

// format gives the journal record of one event.
func format(ev record.Event) (int, string, map[string]string) {
	who := string(ev.Subject.Kind)
	if ev.Subject.UID >= 0 {
		who += " " + strconv.Itoa(ev.Subject.UID)
	}
	if ev.Subject.Unit != "" {
		who += " " + ev.Subject.Unit
	}
	verdict, pri := "permit", journal.PriInfo
	if !ev.Enforce.Permit {
		verdict, pri = "refuse", journal.PriNotice
	}
	msg := fmt.Sprintf("%s %s %s from %s (%s): enforce would %s: %s",
		ev.Hook, ev.Protocol, ev.Target, who, ev.Comm, verdict, ev.Enforce.Reason)
	fields := map[string]string{
		"GLASSHOUSE_HOOK":     ev.Hook.String(),
		"GLASSHOUSE_PROTOCOL": ev.Protocol,
		"GLASSHOUSE_TARGET":   ev.Target.String(),
		"GLASSHOUSE_CLASS":    string(ev.Class),
		"GLASSHOUSE_SUBJECT":  ev.Subject.Path,
		"GLASSHOUSE_KIND":     string(ev.Subject.Kind),
		"GLASSHOUSE_ZONE":     string(ev.Subject.Zone),
		"GLASSHOUSE_UNIT":     ev.Subject.Unit,
		"GLASSHOUSE_EXACT":    strconv.FormatBool(ev.Exact),
		"GLASSHOUSE_CGROUP":   strconv.FormatUint(ev.Cgroup, 10),
		"GLASSHOUSE_PID":      strconv.FormatUint(uint64(ev.PID), 10),
		"GLASSHOUSE_UID":      strconv.FormatUint(uint64(ev.UID), 10),
		"GLASSHOUSE_COMM":     ev.Comm,
		"GLASSHOUSE_COUNT":    strconv.FormatUint(ev.Count, 10),
		"GLASSHOUSE_ENFORCE":  verdict,
		"GLASSHOUSE_REASON":   ev.Enforce.Reason,
	}
	return pri, msg, fields
}

// bootTime gives the wall time of CLOCK_MONOTONIC zero, the clock of
// bpf_ktime_get_ns.
func bootTime() time.Time {
	var ts unix.Timespec
	if err := unix.ClockGettime(unix.CLOCK_MONOTONIC, &ts); err != nil {
		return time.Now()
	}
	return time.Now().Add(-time.Duration(ts.Nano()))
}

// notify sends a state to systemd, if NOTIFY_SOCKET is set.
func notify(state string) {
	path := os.Getenv("NOTIFY_SOCKET")
	if path == "" {
		return
	}
	if path[0] == '@' {
		path = "\x00" + path[1:]
	}
	c, err := net.DialUnix("unixgram", nil, &net.UnixAddr{Name: path, Net: "unixgram"})
	if err != nil {
		return
	}
	defer c.Close()
	_, _ = c.Write([]byte(state))
}
