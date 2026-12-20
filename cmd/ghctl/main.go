// Command ghctl is the command-line client of the hub of glasshouse. It
// uses the Varlink interface io.glasshouse.Hub on the socket of the hub
// (F006, docs/management.md).
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/scuq/glasshouse/internal/hubapi"
	"github.com/scuq/glasshouse/internal/varlink"
	"github.com/scuq/glasshouse/internal/version"
)

const usage = `usage: ghctl [-socket PATH] [-json] COMMAND

commands:
  status     the version and the mode of the hub, the caller, and the counters
  subjects   the subjects that you can see, with their zone
  events     follow the connections of the subjects that you can see
  version    the version of ghctl

options:
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ghctl", flag.ContinueOnError)
	fs.SetOutput(stderr)
	socket := fs.String("socket", hubapi.Socket, "the path of the socket of the hub")
	asJSON := fs.Bool("json", false, "write one JSON object for each line")
	fs.Usage = func() {
		fmt.Fprint(stderr, usage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	cmd := fs.Arg(0)
	if cmd == "version" {
		fmt.Fprintln(stdout, version.Version)
		return 0
	}
	commands := map[string]func(*varlink.Client, io.Writer, bool) error{
		"status":   status,
		"subjects": subjects,
		"events":   events,
	}
	do, ok := commands[cmd]
	if !ok {
		fmt.Fprintf(stderr, "ghctl: unknown command %q\n", cmd)
		fs.Usage()
		return 2
	}
	c, err := varlink.Dial(*socket)
	if err != nil {
		fmt.Fprintf(stderr, "ghctl: connect to the hub: %v\n", err)
		return 1
	}
	defer c.Close()
	if err := do(c, stdout, *asJSON); err != nil {
		fmt.Fprintf(stderr, "ghctl: %v\n", err)
		return 1
	}
	return 0
}

func writeJSON(w io.Writer, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", b)
	return err
}

func status(c *varlink.Client, w io.Writer, asJSON bool) error {
	var info struct {
		Version string `json:"version"`
	}
	if err := c.Call("org.varlink.service.GetInfo", nil, &info); err != nil {
		return err
	}
	var mode hubapi.ModeOut
	if err := c.Call(hubapi.Name+".Mode", nil, &mode); err != nil {
		return err
	}
	var caller hubapi.CallerOut
	if err := c.Call(hubapi.Name+".Caller", nil, &caller); err != nil {
		return err
	}
	// The counters are for an operator only.
	var stats *hubapi.StatsOut
	var s hubapi.StatsOut
	switch err := c.Call(hubapi.Name+".Stats", nil, &s); {
	case err == nil:
		stats = &s
	case varlink.IsError(err, hubapi.ErrPermissionDenied):
	default:
		return err
	}
	if asJSON {
		return writeJSON(w, map[string]any{
			"hub": info.Version, "ghctl": version.Version, "mode": mode.Mode,
			"caller": caller, "stats": stats,
		})
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "hub\t%s\n", info.Version)
	fmt.Fprintf(tw, "ghctl\t%s\n", version.Version)
	fmt.Fprintf(tw, "mode\t%s\n", mode.Mode)
	role := "user"
	if caller.Operator {
		role = "operator"
	}
	fmt.Fprintf(tw, "caller\tuid %d, %s\n", caller.UID, role)
	if caller.Subject != nil {
		fmt.Fprintf(tw, "subject\t%s (%s, zone %s)\n", caller.Subject.Path, caller.Subject.Kind, caller.Subject.Zone)
	}
	if stats != nil {
		fmt.Fprintf(tw, "subjects\t%d\n", stats.Subjects)
		fmt.Fprintf(tw, "calls\t%d\n", stats.Calls)
		fmt.Fprintf(tw, "events\t%d\n", stats.Events)
		fmt.Fprintf(tw, "dropped\t%d\n", stats.Dropped)
		fmt.Fprintf(tw, "clients\t%d\n", stats.Clients)
	}
	return tw.Flush()
}

func optInt(p *int) string {
	if p == nil {
		return "-"
	}
	return strconv.Itoa(*p)
}

func optString(p *string) string {
	if p == nil {
		return "-"
	}
	return *p
}

func subjects(c *varlink.Client, w io.Writer, asJSON bool) error {
	var out hubapi.SubjectsOut
	if err := c.Call(hubapi.Name+".Subjects", nil, &out); err != nil {
		return err
	}
	if asJSON {
		for _, s := range out.Subjects {
			if err := writeJSON(w, s); err != nil {
				return err
			}
		}
		return nil
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tKIND\tZONE\tUID\tUNIT\tPATH")
	for _, s := range out.Subjects {
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\n", s.ID, s.Kind, s.Zone, optInt(s.UID), optString(s.Unit), s.Path)
	}
	return tw.Flush()
}

// errStop ends the stream after a signal.
var errStop = errors.New("stop")

func events(c *varlink.Client, w io.Writer, asJSON bool) error {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sig
		c.Close()
	}()
	err := c.Stream(hubapi.Name+".Events", nil, func(raw json.RawMessage) error {
		var out hubapi.EventsOut
		if err := json.Unmarshal(raw, &out); err != nil {
			return err
		}
		if asJSON {
			return writeJSON(w, out.Event)
		}
		_, err := fmt.Fprintln(w, line(out.Event))
		return err
	})
	if errors.Is(err, errStop) || len(sig) > 0 {
		return nil
	}
	return err
}

// line gives one event as text, in the form of the journal record of the hub.
func line(e hubapi.Event) string {
	t := e.Time
	if tt, err := time.Parse(time.RFC3339Nano, e.Time); err == nil {
		t = tt.Local().Format("15:04:05.000")
	}
	who := e.Subject.Kind
	if e.Subject.UID != nil {
		who += " " + strconv.Itoa(*e.Subject.UID)
	}
	if e.Subject.Unit != nil {
		who += " " + *e.Subject.Unit
	}
	return fmt.Sprintf("%s %s %s %s from %s (%s): enforce would %s: %s",
		t, e.Hook, e.Protocol, e.Target, who, e.Comm, e.Enforce, e.Reason)
}
