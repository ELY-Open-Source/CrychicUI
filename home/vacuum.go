package home

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VacuumState is where a robot vacuum is in its run.
type VacuumState int

const (
	Docked VacuumState = iota
	Cleaning
	Returning
)

// VacuumOptions word the vacuum; States run docked to returning.
type VacuumOptions struct {
	Room, Start, Dock, Battery string
	States                     [3]string
}

var (
	floorBase = s.Height(96)
	actBase   = s.Of(row, s.Justify(s.Center), s.Padding(8, 12))
	actLook   = s.Of(share, pill, s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
		s.Hover(s.Background(s.Palette.SurfaceHover)))
	vacuumInks = [3]s.Color{s.Palette.TextMuted, s.Palette.Accent, s.Palette.Warning}
)

// Vacuum starts and docks a robot vacuum; cue Tap.
func Vacuum[V ui.FloatValue](name string, state *ui.Signal[VacuumState], battery V, o VacuumOptions) ui.Element {
	text := fmt.Sprintf("home: Vacuum %q needs a known state and a battery of 0 to 1", name)
	read := num(battery)
	if strings.TrimSpace(name) == "" || state == nil || read == nil {
		panic(text)
	}
	def(&o.Start, "Start")
	def(&o.Dock, "Dock")
	def(&o.Battery, "%d%%")
	for i, s := range [...]string{"Docked", "Cleaning", "Returning"} {
		def(&o.States[i], s)
	}
	at := valid(state.Get, func(v VacuumState) bool { return v >= Docked && v <= Returning }, text)
	charge := valid(read, func(v float64) bool { return v >= 0 && v <= 1 }, text)
	root := card(cardBase).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Row().BaseStyle(lineBase).Style(filled).Children(func() {
			tile(always("bot"), func() s.Color { return vacuumInks[at.Get()] }, 10, func() bool { return at.Get() != Docked })
			heading(name, 0.9, 1, func() {
				status(8, 0.74, at.Get, o.Room, func(v VacuumState) (string, s.Color) { return o.States[v], vacuumInks[v] })
			})
			ui.Row().BaseStyle(row, s.Gap(4)).Style(kept, s.TextColor(func() s.Color {
				switch v := charge.Get(); {
				case v < 0.2:
					return s.Palette.Danger
				case v < 0.5:
					return s.Palette.Warning
				}
				return s.Palette.Success
			})).Children(func() {
				glyph("battery-charging", 16)
				kit.Numeric(func() string { return fmt.Sprintf(o.Battery, percent(charge.Get())) }).Style(s.FontSize(kit.Rem(0.76)), bold, kept)
			})
		})
		vacuumFloor(at)
		ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
			act := func(label, mark string, ok func(VacuumState) bool, next VacuumState) {
				b := kit.Press(ui.ButtonBase().BaseStyle(actBase).Style(actLook).Label(label).Disabled(func() bool { return !ok(at.Get()) }))
				kit.OnClick(b, sound.Tap, func() {
					state.Set(next)
					root.SetChanged()
					kit.Log("Vacuum", "state", "to", int(next))
				}).Children(func() {
					ui.Row().BaseStyle(row, s.Gap(6)).Children(func() {
						glyph(mark, 14)
						word(label, 0.8).Style(bold)
					})
				})
			}
			act(o.Start, "play", func(v VacuumState) bool { return v != Cleaning }, Cleaning)
			act(o.Dock, "house", func(v VacuumState) bool { return v == Cleaning }, Returning)
		})
	})
}

// vacuumFloor draws the robot sweeping, or on its dock.
func vacuumFloor(state *ui.Memo[VacuumState]) {
	cleaning := func() bool { return state.Get() == Cleaning }
	sweep := spin(pick(cleaning, 9*time.Second, 0))
	back := ui.AnimateTo(func() float32 { return unit(!cleaning()) }, ui.Animation{Duration: 1200 * time.Millisecond, Ease: ui.EaseInOut})
	floor := ui.Box().BaseStyle(floorBase).Style(filled, s.Radius(kit.Radius(1)), soft)
	floor.Draw(rounded(func(p *ui.Painter, r ui.Rect) {
		unit := r.H / 24
		pad, rr := 3*unit, 2.5*unit
		ink := vacuumInks[state.Peek()]
		dock := ui.Rect{X: r.X + pad, Y: r.Y + r.H - pad - rr, W: rr * 2, H: rr}
		p.Fill(dock, s.Palette.Border, unit/2)
		// A lawnmower path: four passes across and back.
		lane := float64(sweep.Peek()) * 4
		pass := math.Min(3, math.Floor(lane))
		f := float32(lane - pass)
		if int(pass)%2 == 1 {
			f = 1 - f
		}
		x0, x1 := r.X+pad+rr, r.X+r.W-pad-rr
		bx, by := x0+(x1-x0)*f, r.Y+pad+rr+(r.H-2*pad-2*rr)*float32(pass)/3
		dx, dy := dock.X+rr, dock.Y-rr*0.2
		x, y := bx+(dx-bx)*back.Peek(), by+(dy-by)*back.Peek()
		p.FillPath(ring(x, y, rr), s.Palette.Background)
		p.StrokePath(ring(x, y, rr), unit/2, ink)
		p.FillPath(ring(x, y-rr*0.45, rr*0.22), ink)
	}))
	repaint(floor, state.Get)
	repaint(floor, sweep.Get)
	repaint(floor, back.Get)
}
