package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/zakijss/minideck/atomicfile"
)

// seen.json lists, for each network, the MAC addresses earlier scans
// found there, newest first, so a device that network hasn't had before
// can be marked New. A network is known by its router's MAC address (the
// same at every visit, whatever the addresses), or by its subnet when the
// router's MAC isn't known.

// maxSeen caps each network's list, and maxNets the networks kept: a few
// kilobytes each. The oldest drop off first.
const (
	maxSeen = 512
	maxNets = 16
)

// seenNet is one network's devices.
type seenNet struct {
	ID   string   `json:"id"`
	MACs []string `json:"macs"`
}

// legacyID holds the single list of older versions, which didn't tell
// networks apart: the first network scanned takes it over.
const legacyID = ""

// loadSeen reads seen.json, the network scanned last first; a missing or
// unreadable file is an empty list (and then nothing is marked New,
// rather than everything).
func loadSeen(dir string) []seenNet {
	var f struct {
		Networks []seenNet `json:"networks"`
		MACs     []string  `json:"macs"` // before networks were told apart
	}
	b, err := os.ReadFile(filepath.Join(dir, "seen.json"))
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("seen: %v", err)
		}
		return nil
	}
	if err := json.Unmarshal(b, &f); err != nil {
		log.Printf("seen.json: %v", err)
		return nil
	}
	if len(f.Networks) == 0 && len(f.MACs) > 0 {
		return []seenNet{{ID: legacyID, MACs: f.MACs}}
	}
	return f.Networks
}

// saveSeen writes seen.json.
func saveSeen(dir string, nets []seenNet) error {
	b, err := json.Marshal(struct {
		Networks []seenNet `json:"networks"`
	}{nets})
	if err != nil {
		return err
	}
	return atomicfile.Write(filepath.Join(dir, "seen.json"), append(b, '\n'), 0o644)
}

// knownMACs is seen.json as sets, by network: what was found before this
// session.
func knownMACs(nets []seenNet) map[string]map[string]bool {
	out := make(map[string]map[string]bool, len(nets))
	for _, n := range nets {
		set := make(map[string]bool, len(n.MACs))
		for _, m := range n.MACs {
			set[m] = true
		}
		out[n.ID] = set
	}
	return out
}

// mergeSeen puts the MACs a scan found first, then the older ones it
// didn't find, keeping the newest maxSeen.
func mergeSeen(found, old []string) []string {
	out := make([]string, 0, len(found)+len(old))
	for _, m := range append(slices.Clone(found), old...) {
		m = strings.ToUpper(m)
		if m != "" && !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	return out[:min(len(out), maxSeen)]
}

// recordNet merges what a scan of network id found into nets: that network
// goes first, taking over the older versions' single list if it is new,
// and the least recently scanned drop off past maxNets.
func recordNet(nets []seenNet, id string, found []string) []seenNet {
	var old []string
	i := slices.IndexFunc(nets, func(n seenNet) bool { return n.ID == id })
	if i < 0 {
		i = slices.IndexFunc(nets, func(n seenNet) bool { return n.ID == legacyID })
	}
	if i >= 0 {
		old = nets[i].MACs
		nets = slices.Delete(slices.Clone(nets), i, i+1)
	}
	nets = append([]seenNet{{ID: id, MACs: mergeSeen(found, old)}}, nets...)
	return nets[:min(len(nets), maxNets)]
}

// netID names the network scanned: "router AA:BB:CC:DD:EE:FF", or
// "subnet 192.168.1.0/24" once a scan ended without the router's MAC. It
// is "" while that isn't known yet.
func (a *app) netID() string {
	if a.scan == nil {
		return ""
	}
	for _, h := range a.scan.Hosts() {
		if h.Router && h.MAC != "" {
			return "router " + strings.ToUpper(h.MAC)
		}
	}
	if a.scan.Running() || !a.sub.Net.IsValid() {
		return ""
	}
	return "subnet " + a.sub.Net.String()
}

// isNew reports whether a scanned device wasn't found on this network by
// any scan before this session's. With no earlier scans of the network,
// nothing is new.
func (a *app) isNew(h Host) bool {
	if h.MAC == "" || h.Self {
		return false
	}
	id := a.netID()
	if id == "" {
		return false
	}
	known, ok := a.known[id]
	if !ok {
		known = a.known[legacyID] // until a network takes it over
	}
	return len(known) > 0 && !known[strings.ToUpper(h.MAC)]
}

// recordSeen adds a finished scan's devices to seen.json, once per scan.
func (a *app) recordSeen() {
	if a.scan == nil || a.scan.Running() || a.recorded == a.scan {
		return
	}
	a.recorded = a.scan
	var found []string
	for _, h := range a.scan.Hosts() {
		found = append(found, h.MAC)
	}
	if id := a.netID(); id != "" {
		if _, ok := a.known[legacyID]; ok && !slices.ContainsFunc(a.seen, func(n seenNet) bool { return n.ID == id }) {
			// this network takes over the old list: it isn't another's too
			a.known[id] = a.known[legacyID]
			delete(a.known, legacyID)
		}
		a.seen = recordNet(a.seen, id, found)
	}
	if err := saveSeen(a.dir, a.seen); err != nil {
		log.Printf("seen: %v", err) // only New marks are lost: not worth a notice
	}
	// when and where the scan found each device saved for Wake
	now, saw := time.Now(), false
	for _, h := range a.scan.Hosts() {
		for i, d := range a.devices {
			if h.MAC != "" && strings.EqualFold(d.MAC, h.MAC) {
				a.devices[i].Seen, a.devices[i].IP, saw = now, h.Addr.String(), true
			}
		}
	}
	if saw {
		if err := saveDevices(a.dir, a.devices); err != nil {
			log.Printf("devices: %v", err)
		}
	}
}
