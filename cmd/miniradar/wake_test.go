package main

import (
	"context"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zakijss/minideck/ui"
)

// A woken device is watched at its last address, on loopback here, and
// shows Awake once it answers.
func TestWatchWake(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	old := awakePorts
	awakePorts = []int{ln.Addr().(*net.TCPAddr).Port}
	t.Cleanup(func() { awakePorts = old })

	sub, err := newSubnet("lo", netip.MustParseAddr("127.0.0.2"), 8, nil)
	if err != nil {
		t.Fatal(err)
	}
	d := Device{Name: "PC", MAC: "3C:7C:3F:12:AB:9E", IP: "127.0.0.1"}
	a := &app{dir: t.TempDir(), devices: []Device{d}}
	a.watchWake(sub, d)
	if a.wakeState != wakeWaiting || a.wakeRes == nil {
		t.Fatalf("not watching: %q", a.wakeState)
	}
	select {
	case awake := <-a.wakeRes:
		a.woke(awake)
	case <-time.After(5 * time.Second):
		t.Fatal("no answer from loopback")
	}
	if a.wakeState != wakeAwake || a.devices[0].Seen.IsZero() {
		t.Errorf("state %q, seen %v", a.wakeState, a.devices[0].Seen)
	}
	if saved, err := loadDevices(a.dir); err != nil || len(saved) != 1 || saved[0].Seen.IsZero() {
		t.Errorf("devices.json: %v %v", saved, err)
	}

	// an address off the Miyoo's network, or none, is never probed
	for _, ip := range []string{"192.168.1.20", "", "127.0.0.2"} {
		a.watchWake(sub, Device{MAC: d.MAC, IP: ip})
		if a.wakeRes != nil || a.wakeState != "" {
			t.Errorf("%q watched", ip)
		}
	}
}

func TestWakeCheckGivesUp(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if wakeCheck(ctx, netip.MustParseAddr("127.0.0.1"), "", "lo", []int{1}, time.Millisecond) {
		t.Error("answered after the wait ended")
	}
	a := &app{wakeCancel: func() {}, wakeMAC: "3C:7C:3F:12:AB:9E"}
	a.woke(false)
	if a.wakeState != wakeNoAnswer {
		t.Errorf("state %q", a.wakeState)
	}
}

// A press moves through the rows as drawn, even when the scan has found a
// device above the selection since.
func TestSelectionFollowsDrawnRows(t *testing.T) {
	scr, _ := lookScreen(t)
	sub, _ := newSubnet("wlan0", netip.MustParseAddr("192.168.1.27"), 24, nil)
	s := NewScan(sub, func() {})
	add := func(ip string) { s.update(netip.MustParseAddr(ip), func(*Host) {}) }
	add("192.168.1.1")
	add("192.168.1.20")
	s.prog.Phase = phaseDone
	a := &app{scr: scr, sub: sub, scan: s}
	a.drawHosts()
	add("192.168.1.12")
	a.hostKey(ui.Event{Button: ui.Down, Pressed: true})
	if want := netip.MustParseAddr("192.168.1.20"); a.selIP != want {
		t.Errorf("selected %v, want %v", a.selIP, want)
	}
}

func TestDeviceName(t *testing.T) {
	if deviceName(Device{MAC: "3C:7C:3F:12:AB:9E"}) != "3C:7C:3F:12:AB:9E" || deviceName(Device{Name: "PC", MAC: "x"}) != "PC" {
		t.Error("deviceName")
	}
}

// A device that ignores pings and connections is awake once it answers
// ARP, but an entry left from before it slept doesn't count until the
// table has lost it.
func TestWakeCheckARP(t *testing.T) {
	arp := filepath.Join(t.TempDir(), "arp")
	old := arpPath
	arpPath = arp
	t.Cleanup(func() { arpPath = old })
	table := func(flags string) {
		t.Helper()
		b := "IP address       HW type     Flags       HW address            Mask     Device\n" +
			"192.0.2.12       0x1         " + flags + "         3c:7c:3f:12:ab:9e     *        wlan0\n"
		if err := os.WriteFile(arp, []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	addr, mac := netip.MustParseAddr("192.0.2.12"), "3C:7C:3F:12:AB:9E"
	check := func(wait time.Duration) bool {
		ctx, cancel := context.WithTimeout(context.Background(), wait)
		defer cancel()
		return wakeCheck(ctx, addr, mac, "wlan0", nil, 10*time.Millisecond)
	}

	table("0x2") // complete from the start: maybe from before it slept
	if check(100 * time.Millisecond) {
		t.Error("an old ARP entry counted as awake")
	}
	table("0x0") // asleep: no answer
	done := make(chan bool)
	go func() { done <- check(3 * time.Second) }()
	time.Sleep(100 * time.Millisecond)
	table("0x2") // it answered
	if !<-done {
		t.Error("an ARP answer after the wake-up didn't count")
	}
}
