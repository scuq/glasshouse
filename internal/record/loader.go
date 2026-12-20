package record

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/link"
	"github.com/cilium/ebpf/ringbuf"
	"github.com/cilium/ebpf/rlimit"
)

//go:generate go tool bpf2go -target bpfel -tags linux -type event hub ../../bpf/hub.bpf.c -- -O2 -g -Wall -Werror

// PinPath is the directory of the pinned programs, links, and maps.
const PinPath = "/sys/fs/bpf/glasshouse"

// Loader holds the loaded programs, their links, and the reader of the ring
// buffer.
type Loader struct {
	objs   hubObjects
	links  []link.Link
	reader *ringbuf.Reader
}

type attachment struct {
	name string
	prog func(*hubObjects) *ebpf.Program
	typ  ebpf.AttachType
}

var attachments = []attachment{
	{"connect4", func(o *hubObjects) *ebpf.Program { return o.Connect4 }, ebpf.AttachCGroupInet4Connect},
	{"connect6", func(o *hubObjects) *ebpf.Program { return o.Connect6 }, ebpf.AttachCGroupInet6Connect},
	{"sendmsg4", func(o *hubObjects) *ebpf.Program { return o.Sendmsg4 }, ebpf.AttachCGroupUDP4Sendmsg},
	{"sendmsg6", func(o *hubObjects) *ebpf.Program { return o.Sendmsg6 }, ebpf.AttachCGroupUDP6Sendmsg},
	{"bind4", func(o *hubObjects) *ebpf.Program { return o.Bind4 }, ebpf.AttachCGroupInet4Bind},
	{"bind6", func(o *hubObjects) *ebpf.Program { return o.Bind6 }, ebpf.AttachCGroupInet6Bind},
}

// Load loads the programs and attaches each one at the cgroup root. It uses
// the pinned maps and links of an earlier start again: a link gets the new
// program, thus no call passes without a program during a new start.
// reused gives the number of links that were pinned.
func Load(cgroupRoot, pinPath string) (l *Loader, reused int, err error) {
	if err := rlimit.RemoveMemlock(); err != nil {
		return nil, 0, fmt.Errorf("record: memlock: %w", err)
	}
	if err := os.MkdirAll(pinPath, 0o700); err != nil {
		return nil, 0, fmt.Errorf("record: %w", err)
	}
	l = &Loader{}
	opts := &ebpf.CollectionOptions{Maps: ebpf.MapOptions{PinPath: pinPath}}
	err = loadHubObjects(&l.objs, opts)
	if errors.Is(err, ebpf.ErrMapIncompatible) {
		// A new version changed a map. Remove the old maps and load again.
		for _, m := range []string{"events", "recent", "stats"} {
			_ = os.Remove(filepath.Join(pinPath, m))
		}
		err = loadHubObjects(&l.objs, opts)
	}
	if err != nil {
		return nil, 0, fmt.Errorf("record: load the eBPF programs: %w", err)
	}
	for _, a := range attachments {
		prog := a.prog(&l.objs)
		path := filepath.Join(pinPath, "link_"+a.name)
		if old, err := link.LoadPinnedLink(path, nil); err == nil {
			if err := old.Update(prog); err == nil {
				l.links = append(l.links, old)
				reused++
				continue
			}
			_ = old.Unpin()
			_ = old.Close()
		}
		nl, err := link.AttachCgroup(link.CgroupOptions{Path: cgroupRoot, Attach: a.typ, Program: prog})
		if err != nil {
			l.Close()
			return nil, 0, fmt.Errorf("record: attach %s: %w", a.name, err)
		}
		if err := nl.Pin(path); err != nil {
			_ = nl.Close()
			l.Close()
			return nil, 0, fmt.Errorf("record: pin %s: %w", a.name, err)
		}
		l.links = append(l.links, nl)
	}
	l.reader, err = ringbuf.NewReader(l.objs.Events)
	if err != nil {
		l.Close()
		return nil, 0, fmt.Errorf("record: ring buffer: %w", err)
	}
	return l, reused, nil
}

// Next blocks until the next event and gives its raw form.
func (l *Loader) Next() (Raw, error) {
	rec, err := l.reader.Read()
	if errors.Is(err, ringbuf.ErrClosed) {
		return Raw{}, ErrClosed
	}
	if err != nil {
		return Raw{}, err
	}
	return Decode(rec.RawSample)
}

// Stats gives the counters of the programs: the calls, the events, and the
// events that a full ring buffer dropped, each summed over the CPUs.
func (l *Loader) Stats() (calls, events, dropped uint64, err error) {
	sum := func(k uint32) (uint64, error) {
		var per []uint64
		if err := l.objs.Stats.Lookup(k, &per); err != nil {
			return 0, err
		}
		var n uint64
		for _, v := range per {
			n += v
		}
		return n, nil
	}
	if calls, err = sum(0); err != nil {
		return
	}
	if events, err = sum(1); err != nil {
		return
	}
	dropped, err = sum(2)
	return
}

// Close stops the reader and closes the handles of the hub. The pinned links
// stay, thus the kernel keeps the programs attached after the hub stops.
func (l *Loader) Close() {
	if l.reader != nil {
		_ = l.reader.Close()
	}
	for _, k := range l.links {
		_ = k.Close()
	}
	_ = l.objs.Close()
}

// Remove detaches the programs and removes each pin. It is the way out for
// an operator with root.
func Remove(pinPath string) error {
	entries, err := os.ReadDir(pinPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var errs []error
	for _, e := range entries {
		p := filepath.Join(pinPath, e.Name())
		if l, err := link.LoadPinnedLink(p, nil); err == nil {
			// Unpin removes the last reference, and Close detaches.
			errs = append(errs, l.Unpin(), l.Close())
			continue
		}
		errs = append(errs, os.Remove(p))
	}
	errs = append(errs, os.Remove(pinPath))
	return errors.Join(errs...)
}
