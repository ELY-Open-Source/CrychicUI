package overlay

import (
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Sheet is one sheet of a SheetStack.
type Sheet struct{ ID, Title string }

// SheetStackOptions tune a SheetStack.
type SheetStackOptions struct {
	// Close names each sheet's close button.
	Close string
	// OnClose runs as the user closes the top sheet.
	OnClose func()
}

var stacked = s.Of(ui.Animate(&ui.Transition{Animation: ui.Snappy, ExitDuration: 220 * time.Millisecond}), s.Exit(s.Y(400)))

// SheetStack stacks depth sheets, lower ones scaled back.
func SheetStack(sheets []Sheet, depth *ui.Signal[int], page func(id string), o SheetStackOptions) {
	const bad = "overlay: SheetStack needs titles, a depth 0..len(titles) and a page"
	if len(sheets) == 0 || depth == nil || page == nil {
		panic(bad)
	}
	if slices.ContainsFunc(sheets, func(h Sheet) bool { return h.Title == "" }) {
		panic("overlay: SheetStack titles need text")
	}
	identified("overlay: SheetStack", idsOf(sheets, sheetID))
	ui.Effect(func() {
		if d := depth.Get(); d < 0 || d > len(sheets) {
			panic(bad)
		}
	})
	def(&o.Close, "Close")
	ui.Watch(depth.Get, func(now, was int) {
		switch {
		case now > was:
			sound.Play(sound.Open)
		case now < was:
			sound.Play(sound.Close)
		default:
			return
		}
		kit.Log("SheetStack", "depth", "count", now)
	})
	some := func() bool { return depth.Get() > 0 }
	pop := func() {
		depth.Set(depth.Peek() - 1)
		call(o.OnClose)
	}
	shown := ui.NewSignal(depth.Peek() > 0)
	ui.Watch(some, func(on, _ bool) { shown.Set(on) })
	ui.Watch(shown.Get, func(on, _ bool) {
		if !on && depth.Peek() > 0 {
			// Escape closes the top sheet alone.
			pop()
			shown.Set(depth.Peek() > 0)
		}
	})
	ui.DialogBase(shown, func(back, panel ui.Element) {
		ignoreHeld(panel)
		kit.Arrive(back.Style(s.Background(kit.Shade(0.3))), kit.From{Fade: 1}, 0)
		panel.Style(over).Children(func() {
			ui.For(func() []Sheet { return sheets[:depth.Get()] }, sheetID, func(h Sheet) {
				i := slices.Index(sheets, h)
				under := func() float32 { return float32(max(0, depth.Get()-1-i)) }
				lift := kit.Space(3)
				sheet := ui.Column().BaseStyle(s.Padding(20), s.Gap(12)).Style(over, stacked, paper, shadow(-4, 24, 0.2), s.Top(kit.Space(16)),
					s.Radius(kit.Radius(2)), s.Origin(0.5, 0), s.Y(func() float32 { return -lift() * under() }),
					s.Scale(func() float32 { return 1 - 0.05*under() }))
				sheet.Role(ui.RoleDialog).Label(h.Title).Disabled(func() bool { return under() > 0 })
				kit.Arrive(sheet, kit.From{Y: 400}, 0).Children(func() {
					heading(h.Title, o.Close, pop)
					page(h.ID)
				})
			})
		})
	})
}

func sheetID(h Sheet) string { return h.ID }
