//go:build screenshot

// Renders the Remove ACL screen to HTML for the README screenshot.
// Run via scripts/screenshot.sh, which puts a fake IOS `ssh` on PATH.
package tui

import (
	"fmt"
	"html"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func hex(c tcell.Color, def string) string {
	if c == tcell.ColorDefault {
		return def
	}
	return fmt.Sprintf("#%06x", c.Hex())
}

func TestScreenshot(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	sim.Init()
	a := NewApp()
	a.tapp.SetScreen(sim)
	go a.Run()
	time.Sleep(300 * time.Millisecond)
	sim.SetSize(96, 13)
	sim.PostEvent(tcell.NewEventResize(96, 13))
	key := func(k tcell.Key, r rune) {
		sim.InjectKey(k, r, tcell.ModNone)
		time.Sleep(400 * time.Millisecond)
	}
	time.Sleep(2 * time.Second) // auto-connect to the single device
	key(tcell.KeyRune, 'r')
	time.Sleep(1500 * time.Millisecond)
	key(tcell.KeyEnter, 0)
	key(tcell.KeyDown, 0) // Vlan1 -> Vlan10
	key(tcell.KeyDown, 0) // -> Vlan20
	key(tcell.KeyEnter, 0)
	time.Sleep(1500 * time.Millisecond)
	key(tcell.KeyTab, 0)
	key(tcell.KeyEnter, 0)
	key(tcell.KeyEnter, 0)
	key(tcell.KeyTab, 0)
	key(tcell.KeyEnter, 0)
	time.Sleep(2500 * time.Millisecond)
	a.tapp.Draw()
	time.Sleep(300 * time.Millisecond)

	cells, w, h := sim.GetContents()
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html><body style="margin:0;background:#1e1e2e"><pre id=t style="margin:0;padding:14px 16px;font:15px/1.25 'DejaVu Sans Mono',monospace;color:#cdd6f4;background:#1e1e2e;display:inline-block">`)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := cells[y*w+x]
			fg, bg, attr := c.Style.Decompose()
			ch := " "
			if len(c.Runes) > 0 && c.Runes[0] != 0 {
				ch = string(c.Runes)
			}
			st := "color:" + hex(fg, "#cdd6f4")
			if bg != tcell.ColorDefault && bg != tcell.ColorBlack {
				st += ";background:" + hex(bg, "#1e1e2e")
			}
			if attr&tcell.AttrBold != 0 {
				st += ";font-weight:bold"
			}
			if attr&tcell.AttrReverse != 0 {
				st = "color:#1e1e2e;background:" + hex(fg, "#cdd6f4")
			}
			fmt.Fprintf(&b, `<span style="%s">%s</span>`, st, html.EscapeString(ch))
		}
		b.WriteString("\n")
	}
	b.WriteString("</pre></body></html>")
	os.WriteFile(os.Getenv("OUT"), []byte(b.String()), 0o644)
	a.tapp.Stop()
}
