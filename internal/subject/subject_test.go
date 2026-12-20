package subject

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/scuq/glasshouse/internal/zone"
)

const ctr = "libpod-0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef.scope"

func TestClassify(t *testing.T) {
	cases := []struct {
		path string
		kind Kind
		uid  int
		unit string
		zone zone.Zone
	}{
		{"/", KindOther, -1, "", zone.System},
		{"/init.scope", KindService, -1, "init.scope", zone.System},
		{"/system.slice", KindOther, -1, "", zone.System},
		{"/system.slice/cron.service", KindService, -1, "cron.service", zone.System},
		{"/system.slice/farglassd.service", KindService, -1, "farglassd.service", zone.Edge},
		{"/system.slice/jad-gateway.service/sub", KindService, -1, "jad-gateway.service", zone.Edge},
		{"/system.slice/system-getty.slice/getty@tty1.service", KindService, -1, "getty@tty1.service", zone.System},
		{"/user.slice", KindOther, -1, "", zone.System},
		{"/user.slice/user-1000.slice", KindUser, 1000, "", zone.User},
		{"/user.slice/user-1000.slice/session-3.scope", KindUser, 1000, "", zone.User},
		{"/user.slice/user-1000.slice/user@1000.service", KindUser, 1000, "", zone.User},
		{"/user.slice/user-1000.slice/user@1000.service/app.slice/jad.service", KindUser, 1000, "jad.service", zone.User},
		{"/user.slice/user-1000.slice/user@1000.service/app.slice/app-farglass-firefox-42.scope", KindApp, 1000, "app-farglass-firefox-42.scope", zone.App},
		{"/user.slice/user-1000.slice/user@1000.service/user.slice/" + ctr, KindContainer, 1000, ctr, zone.App},
		{"/user.slice/user-1000.slice/user@1000.service/user.slice/" + ctr + "/container", KindContainer, 1000, ctr, zone.App},
		{"/user.slice/user-1000.slice/user@1000.service/user.slice/libpod-conmon-0123.scope", KindApp, 1000, "libpod-conmon-0123.scope", zone.App},
		{"/user.slice/user-1000.slice/user@1000.service/init.scope", KindUser, 1000, "", zone.User},
		{"/user.slice/user-x.slice", KindOther, -1, "", zone.System},
		{"/machine.slice/machine-qemu.scope", KindContainer, -1, "machine-qemu.scope", zone.App},
	}
	for _, c := range cases {
		s := Classify(c.path)
		if s.Kind != c.kind || s.UID != c.uid || s.Unit != c.unit || s.Zone != c.zone {
			t.Errorf("Classify(%q) = %s uid %d unit %q zone %s, want %s uid %d unit %q zone %s",
				c.path, s.Kind, s.UID, s.Unit, s.Zone, c.kind, c.uid, c.unit, c.zone)
		}
	}
}

// tree makes a fake cgroup tree in a temporary directory. The IDs are the
// inode numbers of its directories, as in the real tree.
func tree(t *testing.T, paths ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, p := range paths {
		if err := os.MkdirAll(filepath.Join(root, p), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func id(t *testing.T, root, path string) uint64 {
	t.Helper()
	v, ok := cgroupID(filepath.Join(root, path))
	if !ok {
		t.Fatalf("no ID for %s", path)
	}
	return v
}

func TestScanFindsAndRemoves(t *testing.T) {
	root := tree(t, "system.slice/cron.service", "user.slice/user-1000.slice")
	inv := New(root)
	if err := inv.Scan(); err != nil {
		t.Fatal(err)
	}
	cron := id(t, root, "system.slice/cron.service")
	if s, ok := inv.Get(cron); !ok || s.Unit != "cron.service" {
		t.Fatalf("Get(cron) = %+v %v", s, ok)
	}
	if err := os.Mkdir(filepath.Join(root, "system.slice/ssh.service"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "system.slice/cron.service")); err != nil {
		t.Fatal(err)
	}
	if err := inv.Scan(); err != nil {
		t.Fatal(err)
	}
	if s, ok := inv.Get(id(t, root, "system.slice/ssh.service")); !ok || s.Zone != zone.Edge {
		t.Fatalf("the new ssh.service: %+v %v", s, ok)
	}
	// A removed cgroup stays known for late events.
	if s, ok := inv.Get(cron); !ok || s.Unit != "cron.service" {
		t.Fatalf("the removed cron.service: %+v %v", s, ok)
	}
	for _, s := range inv.All() {
		if s.ID == cron {
			t.Fatal("All lists a removed cgroup")
		}
	}
}

// TestShortCgroup is the cgroup of F004 that starts and stops in less than
// one second, between two scans. Its event gets the nearest known ancestor.
func TestShortCgroup(t *testing.T) {
	app := "user.slice/user-1000.slice/user@1000.service/app.slice"
	root := tree(t, app)
	inv := New(root)
	if err := inv.Scan(); err != nil {
		t.Fatal(err)
	}
	short := filepath.Join(root, app, "run-p1-i2.scope")
	if err := os.Mkdir(short, 0o755); err != nil {
		t.Fatal(err)
	}
	shortID, _ := cgroupID(short)
	if err := os.Remove(short); err != nil {
		t.Fatal(err)
	}
	anc := []uint64{
		id(t, root, "user.slice"),
		id(t, root, "user.slice/user-1000.slice"),
		id(t, root, "user.slice/user-1000.slice/user@1000.service"),
		id(t, root, app),
		shortID,
		0,
	}
	s, exact := inv.Resolve(shortID, anc, 1000)
	if exact {
		t.Fatal("Resolve says exact for a cgroup that no scan saw")
	}
	if s.Path != "/"+app || s.UID != 1000 || s.Kind != KindUser {
		t.Fatalf("Resolve = %+v, want the user subject of app.slice", s)
	}
}

func TestResolveFallsBackToUser(t *testing.T) {
	root := tree(t, "user.slice/user-1001.slice")
	inv := New(root)
	if err := inv.Scan(); err != nil {
		t.Fatal(err)
	}
	s, exact := inv.Resolve(99999999, []uint64{1, 2, 3}, 1001)
	if exact || s.Kind != KindUser || s.UID != 1001 {
		t.Fatalf("Resolve = %+v %v, want user 1001", s, exact)
	}
	s, _ = inv.Resolve(99999999, nil, 4242)
	if s.Path != "/" {
		t.Fatalf("Resolve = %+v, want the root", s)
	}
}

func TestResolveScansNewCgroup(t *testing.T) {
	root := tree(t, "system.slice")
	inv := New(root)
	clock := time.Unix(1000, 0)
	inv.now = func() time.Time { return clock }
	if err := inv.Scan(); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "system.slice/new.service"), 0o755); err != nil {
		t.Fatal(err)
	}
	nid := id(t, root, "system.slice/new.service")
	// The last scan is recent: no scan, thus the ancestor.
	if _, exact := inv.Resolve(nid, nil, 0); exact {
		t.Fatal("Resolve scanned in less than minRescan")
	}
	clock = clock.Add(minRescan)
	if s, exact := inv.Resolve(nid, nil, 0); !exact || s.Unit != "new.service" {
		t.Fatalf("Resolve = %+v %v, want new.service after a scan", s, exact)
	}
}
