package home

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GarageOptions word the door; OpenDoor and CloseDoor take the name.
type GarageOptions struct{ Open, Closed, Opening, Closing, OpenDoor, CloseDoor string }

var (
	houseBase = s.Size(160, 112)
	doorBase  = s.Of(row, s.Justify(s.Center), s.Padding(8, 20))
)

// Garage opens and closes a garage door; cue Toggle.
func Garage(name string, open *ui.Signal[bool], o GarageOptions) ui.Element {
	if strings.TrimSpace(name) == "" || open == nil {
		panic(fmt.Sprintf("home: Garage %q needs an open state", name))
	}
	def(&o.Open, "Open")
	def(&o.Closed, "Closed")
	def(&o.Opening, "Opening…")
	def(&o.Closing, "Closing…")
	def(&o.OpenDoor, "Open %s")
	def(&o.CloseDoor, "Close %s")
	type state struct{ open, moving bool }
	root := card(cardBase, s.Align(s.Center)).Role(ui.RoleGroup)
	return root.Children(func() {
		k := ui.AnimateTo(func() float32 { return unit(open.Get()) }, ui.Animation{Duration: 1800 * time.Millisecond, Ease: ui.EaseInOut})
		garageHouse(k)
		said(func() state { return state{open.Get(), !k.Settled()} }, 1, func(at state) (string, s.Color) {
			switch at {
			case state{true, true}:
				return o.Opening, s.Palette.Warning
			case state{false, true}:
				return o.Closing, s.Palette.Warning
			case state{true, false}:
				return o.Open, s.Palette.Warning
			}
			return o.Closed, s.Palette.Success
		})
		label := pick(open.Get, fmt.Sprintf(o.CloseDoor, name), fmt.Sprintf(o.OpenDoor, name))
		b := kit.Press(ui.ButtonBase().BaseStyle(doorBase).Label(label).
			Style(kept, pill, s.TextColor(s.Palette.AccentText), fill(s.Palette.Accent, s.Palette.Text, 0.12, always(false), 0)))
		kit.OnClick(b, sound.Toggle, func() {
			open.Set(!open.Peek())
			root.SetChanged()
			kit.Log("Garage", "door", "open", open.Peek())
		}).Children(func() {
			ui.Row().BaseStyle(row, s.Gap(6)).Children(func() {
				ui.Icon(pick(open.Get, icon.Must("chevron-down"), icon.Must("chevron-up"))).Style(s.Size(16, 16), kept)
				line(label, 0.82).BaseStyle(s.MaxWidth(240)).Style(bold, kept)
			})
		})
	})
}

// garageHouse draws the door, k of the way open.
func garageHouse(k *ui.Animated) {
	door := ui.Box().BaseStyle(houseBase).Style(kept)
	door.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		unit := r.H / 28
		roof := 5 * unit
		var house ui.Path
		house.MoveTo(r.X, r.Y+roof).LineTo(r.X+r.W/2, r.Y).LineTo(r.X+r.W, r.Y+roof).LineTo(r.X+r.W, r.Y+r.H).
			LineTo(r.X, r.Y+r.H).Close()
		p.FillPath(&house, s.Palette.SurfaceHover)
		bay := ui.Rect{X: r.X + r.W*0.15, Y: r.Y + roof + 3*unit, W: r.W * 0.7, H: r.H - roof - 3*unit}
		p.Fill(bay, s.Palette.Text.Alpha(0.75), 0)
		const panels = 4
		ph := bay.H * (1 - k.Peek()) / panels
		panel := t.Resolve(t.Background).Mix(t.Resolve(t.Border), 0.5)
		for i := range panels {
			p.Fill(ui.Rect{X: bay.X, Y: bay.Y + float32(i)*ph, W: bay.W, H: max(0, ph-unit/2)}, panel, 0)
		}
	}))
	repaint(door, k.Get)
}
