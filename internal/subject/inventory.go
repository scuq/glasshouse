package subject

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

// Root is the root of the cgroup tree.
const Root = "/sys/fs/cgroup"

// keepGone is how long the inventory keeps a removed cgroup. An event of the
// ring buffer can arrive after the cgroup of its program is gone.
const keepGone = 60 * time.Second

// minRescan limits the scans that an unknown cgroup ID causes.
const minRescan = 200 * time.Millisecond

// Inventory holds the subjects of one cgroup tree.
type Inventory struct {
	root string
	now  func() time.Time

	mu       sync.Mutex
	byID     map[uint64]*Subject
	gone     map[uint64]goneEntry
	lastScan time.Time
}

type goneEntry struct {
	s  *Subject
	at time.Time
}

// New gives an inventory of the cgroup tree at root, with no scan.
func New(root string) *Inventory {
	return &Inventory{
		root: root,
		now:  time.Now,
		byID: map[uint64]*Subject{},
		gone: map[uint64]goneEntry{},
	}
}

// Scan reads the full tree. A cgroup that is not in the tree now moves to
// the removed cgroups for keepGone.
func (inv *Inventory) Scan() error {
	found := map[uint64]*Subject{}
	err := filepath.WalkDir(inv.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// A cgroup can go between the read of its parent and its own read.
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if !d.IsDir() {
			return nil
		}
		id, ok := cgroupID(path)
		if !ok {
			return nil
		}
		rel, _ := filepath.Rel(inv.root, path)
		s := Classify("/" + filepath.ToSlash(rel))
		if rel == "." {
			s = Classify("/")
		}
		s.ID = id
		found[id] = &s
		return nil
	})
	if err != nil {
		return err
	}
	now := inv.now()
	inv.mu.Lock()
	defer inv.mu.Unlock()
	for id, s := range inv.byID {
		if _, ok := found[id]; !ok {
			inv.gone[id] = goneEntry{s, now}
		}
	}
	for id, g := range inv.gone {
		if _, back := found[id]; back || now.Sub(g.at) > keepGone {
			delete(inv.gone, id)
		}
	}
	inv.byID = found
	inv.lastScan = now
	return nil
}

func cgroupID(path string) (uint64, bool) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return st.Ino, true
}

// Get gives the subject of a cgroup ID, also of a removed one.
func (inv *Inventory) Get(id uint64) (Subject, bool) {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	if s, ok := inv.byID[id]; ok {
		return *s, true
	}
	if g, ok := inv.gone[id]; ok {
		return *g.s, true
	}
	return Subject{}, false
}

// Resolve gives the subject of an event: the cgroup itself, else its nearest
// known ancestor, else the user of uid. ancestors holds the IDs of the
// levels 1 to n below the root, as bpf_get_current_ancestor_cgroup_id gives
// them. A level deeper than the cgroup gives 0.
//
// If the cgroup is unknown, Resolve scans the tree one time, at most one time
// in minRescan. The second result is false if the subject is not the cgroup
// itself.
func (inv *Inventory) Resolve(id uint64, ancestors []uint64, uid uint32) (Subject, bool) {
	if s, ok := inv.Get(id); ok {
		return s, true
	}
	inv.mu.Lock()
	stale := inv.now().Sub(inv.lastScan) >= minRescan
	inv.mu.Unlock()
	if stale {
		_ = inv.Scan()
		if s, ok := inv.Get(id); ok {
			return s, true
		}
	}
	for i := len(ancestors) - 1; i >= 0; i-- {
		if ancestors[i] == 0 || ancestors[i] == id {
			continue
		}
		if s, ok := inv.Get(ancestors[i]); ok {
			return s, false
		}
	}
	if s, ok := inv.userOf(int(uid)); ok {
		return s, false
	}
	s := Classify("/")
	if id, ok := cgroupID(inv.root); ok {
		s.ID = id
	}
	return s, false
}

func (inv *Inventory) userOf(uid int) (Subject, bool) {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	for _, s := range inv.byID {
		if s.Kind == KindUser && s.UID == uid && s.Unit == "" {
			return *s, true
		}
	}
	return Subject{}, false
}

// All gives a copy of the subjects that are in the tree now.
func (inv *Inventory) All() []Subject {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	out := make([]Subject, 0, len(inv.byID))
	for _, s := range inv.byID {
		out = append(out, *s)
	}
	return out
}

// Follow scans the tree each interval until stop closes. A scan finds each
// new and each removed cgroup. Resolve scans between two intervals when an
// event names a cgroup that the last scan did not see.
func (inv *Inventory) Follow(interval time.Duration, stop <-chan struct{}) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			_ = inv.Scan()
		}
	}
}
