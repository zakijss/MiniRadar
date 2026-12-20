package main

import (
	"image"
	"slices"

	"github.com/zakijss/minideck/qr"
	"github.com/zakijss/minideck/ui"
)

// qrText is what a device's QR code holds: its web page when it serves
// one, so a phone's camera opens it, or else its IP address.
func qrText(h Host) string {
	switch {
	case slices.Contains(h.Ports, 80):
		return "http://" + h.Addr.String() + "/"
	case slices.Contains(h.Ports, 443):
		return "https://" + h.Addr.String() + "/"
	}
	return h.Addr.String()
}

// showQR shows a QR code of a device's address until B (or A) is pressed.
func (a *app) showQR(h Host) {
	s := a.scr
	text := qrText(h)
	code, err := qr.Encode(text)
	if err != nil { // an address is far shorter than a QR code holds
		return
	}
	top := s.StaticFrame(displayName(h), "Scan with your phone's camera", ui.Hint{Button: "B", Label: "Back"})
	area := image.Rect(20, top, ui.W-20, ui.H-62)
	// dark modules on white with a four-module quiet zone, in whole pixels
	// per module, as MiniScale draws its login code
	n := code.Size + 8
	px := min(area.Dy()-30, 300) / n
	side := n * px
	qx, qy := area.Min.X+(area.Dx()-side)/2, area.Min.Y
	s.Fill(image.Rect(qx-4, qy-4, qx+side+4, qy+side+4), ui.Ink)
	s.Fill(image.Rect(qx, qy, qx+side, qy+side), ui.Text)
	for y := range code.Size {
		for x := range code.Size {
			if code.Modules[y][x] {
				mx, my := qx+(x+4)*px, qy+(y+4)*px
				s.Fill(image.Rect(mx, my, mx+px, my+px), ui.Ink)
			}
		}
	}
	s.TextCenter(ui.W/2, qy+side+10, text, ui.Body, ui.Text)
	s.Present()
	for ev := range a.input {
		if ev.Pressed && !ev.Repeat && (ev.Button == ui.B || ev.Button == ui.A || ev.Button == ui.Menu) {
			return
		}
	}
}
