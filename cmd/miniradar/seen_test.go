package main

import (
	"context"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

// A scan's MACs go first, upper case and once each; older ones follow and
// the list stays capped.
func TestMergeSeen(t *testing.T) {
	got := mergeSeen([]string{"aa:bb:cc:dd:ee:01", "", "AA:BB:CC:DD:EE:02"}, []string{"AA:BB:CC:DD:EE:02", "AA:BB:CC:DD:EE:03"})
	want := []string{"AA:BB:CC:DD:EE:01", "AA:BB:CC:DD:EE:02", "AA:BB:CC:DD:EE:03"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	var many []string
	for i := range maxSeen + 10 {
		many = append(many, fmt.Sprintf("AA:BB:CC:DD:%02X:%02X", i>>8, i&0xff))
	}
	if got := mergeSeen([]string{"AA:BB:CC:00:00:00"}, many); len(got) != maxSeen || got[0] != "AA:BB:CC:00:00:00" {
		t.Errorf("len %d, first %s: want %d, the new one first", len(got), got[0], maxSeen)
	}
}

// scanOf is a finished scan of 192.168.1.0/24 that found macs, the
// first being the router's.
func scanOf(macs ...string) (*Scan, Subnet) {
	sub, _ := newSubnet("wlan0", netip.MustParseAddr("192.168.1.27"), 24, nil)
	s := NewScan(sub, func() {})
	for i, m := range macs {
		addr := netip.AddrFrom4([4]byte{192, 168, 1, byte(i + 1)})
		s.hosts[addr] = &Host{Addr: addr, MAC: m, Router: i == 0}
	}
	s.prog.Phase = phaseDone
	return s, sub
}

// Devices are New only against earlier scans of the same network: home's
// devices don't count at work, and a network never scanned before has
// nothing New.
func TestSeenPerNetwork(t *testing.T) {
	dir := t.TempDir()
	home, sub := scanOf("AA:00:00:00:00:01", "AA:00:00:00:00:02")
	a := &app{dir: dir, sub: sub, scan: home}
	a.recordSeen()
	if got := loadSeen(dir); len(got) != 1 || got[0].ID != "router AA:00:00:00:00:01" || len(got[0].MACs) != 2 {
		t.Fatalf("seen.json %+v", got)
	}

	// the next session, at work: same subnet, another router
	work, _ := scanOf("BB:00:00:00:00:01", "BB:00:00:00:00:02")
	a = &app{dir: dir, sub: sub, scan: work, seen: loadSeen(dir)}
	a.known = knownMACs(a.seen)
	if a.isNew(Host{MAC: "BB:00:00:00:00:02"}) {
		t.Error("a device on a network never scanned before is New")
	}
	a.recordSeen()

	// back home: a device found at work only is New there
	home, _ = scanOf("AA:00:00:00:00:01", "AA:00:00:00:00:02", "BB:00:00:00:00:02")
	a = &app{dir: dir, sub: sub, scan: home, seen: loadSeen(dir)}
	a.known = knownMACs(a.seen)
	if a.isNew(Host{MAC: "aa:00:00:00:00:02"}) {
		t.Error("a device seen at home before is New")
	}
	if !a.isNew(Host{MAC: "BB:00:00:00:00:02"}) {
		t.Error("a device seen only at work isn't New at home")
	}
	if a.isNew(Host{MAC: "CC:00:00:00:00:09", Self: true}) || a.isNew(Host{}) {
		t.Error("the Miyoo, or a device without a MAC, is New")
	}
	a.recordSeen()
	if got := loadSeen(dir); len(got) != 2 || got[0].ID != "router AA:00:00:00:00:01" {
		t.Errorf("seen.json %+v", got)
	}
}

// An older seen.json, one list for every network, is kept: the first
// network scanned takes it over, and another network doesn't share it.
func TestSeenLegacy(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "seen.json"), []byte(`{"macs":["AA:00:00:00:00:01","AA:00:00:00:00:02"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	home, sub := scanOf("AA:00:00:00:00:01", "AA:00:00:00:00:03")
	a := &app{dir: dir, sub: sub, scan: home, seen: loadSeen(dir)}
	a.known = knownMACs(a.seen)
	if a.isNew(Host{MAC: "AA:00:00:00:00:02"}) || !a.isNew(Host{MAC: "AA:00:00:00:00:03"}) {
		t.Error("the old list isn't used for the first network")
	}
	a.recordSeen()
	if got := loadSeen(dir); len(got) != 1 || got[0].ID != "router AA:00:00:00:00:01" || len(got[0].MACs) != 3 {
		t.Errorf("seen.json %+v", got)
	}
	// the same session moves to another network
	a.scan, _ = scanOf("BB:00:00:00:00:01", "BB:00:00:00:00:02")
	if a.isNew(Host{MAC: "BB:00:00:00:00:02"}) {
		t.Error("the old list was used for a second network")
	}
}

// Without the router's MAC, a network is known by its subnet once the
// scan has ended; the least recently scanned networks drop off.
func TestSeenNetID(t *testing.T) {
	s, sub := scanOf("")
	a := &app{sub: sub, scan: s}
	if id := a.netID(); id != "subnet 192.168.1.0/24" {
		t.Errorf("id %q", id)
	}
	s.prog.Phase = phaseFind
	if id := a.netID(); id != "" {
		t.Errorf("id %q while the router's MAC may still come", id)
	}
	var nets []seenNet
	for i := range maxNets + 3 {
		nets = recordNet(nets, fmt.Sprint(i), []string{"AA:00:00:00:00:01"})
	}
	if len(nets) != maxNets || nets[0].ID != fmt.Sprint(maxNets+2) {
		t.Errorf("%d networks, first %q", len(nets), nets[0].ID)
	}
}

// A device saved for Wake is listed under its saved name.
func TestSavedName(t *testing.T) {
	a := &app{devices: []Device{{Name: "Gaming PC", MAC: "3C:7C:3F:12:AB:9E"}}}
	h := a.savedName(Host{Addr: netip.MustParseAddr("192.168.1.12"), MAC: "3c:7c:3f:12:ab:9e", Name: "DESKTOP-1", NameFrom: "NetBIOS"})
	if h.Name != "Gaming PC" || h.NameFrom != "saved" {
		t.Errorf("got %q from %q", h.Name, h.NameFrom)
	}
	if h := a.savedName(Host{MAC: "00:11:22:33:44:55", Name: "nas"}); h.Name != "nas" {
		t.Errorf("an unsaved device renamed to %q", h.Name)
	}
}

// A finished scan stamps when and where it found each device saved for
// Wake, and keeps that in devices.json.
func TestRecordSeenSaved(t *testing.T) {
	dir := t.TempDir()
	s := NewScan(Subnet{}, func() {})
	addr := netip.MustParseAddr("192.168.1.12")
	s.hosts[addr] = &Host{Addr: addr, MAC: "3c:7c:3f:12:ab:9e"}
	s.prog.Phase = phaseDone
	a := &app{dir: dir, scan: s, devices: []Device{{Name: "Gaming PC", MAC: "3C:7C:3F:12:AB:9E", IP: "192.168.1.5"}, {Name: "NAS", MAC: "00:11:22:33:44:55"}}}
	a.recordSeen()
	ds, err := loadDevices(dir)
	if err != nil || len(ds) != 2 {
		t.Fatalf("devices.json: %v %+v", err, ds)
	}
	if ds[0].Seen.IsZero() || ds[0].IP != "192.168.1.12" {
		t.Errorf("found device: %+v", ds[0])
	}
	if !ds[1].Seen.IsZero() {
		t.Errorf("device not found was stamped: %+v", ds[1])
	}
}

// Probes start no faster than the pace, however many workers there are.
func TestParallelPace(t *testing.T) {
	start := time.Now()
	var n atomic.Int64
	parallel(context.Background(), 20, 8, 5*time.Millisecond, func(int) { n.Add(1) })
	if d := time.Since(start); n.Load() != 20 || d < 90*time.Millisecond {
		t.Errorf("%d probes in %v", n.Load(), d)
	}
}
