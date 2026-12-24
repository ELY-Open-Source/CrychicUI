package home

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BlindsOptions word the blinds; Level takes the percent open.
type BlindsOptions struct{ Room, Open, Closed, Level, Position string }

var windowBase = s.Size(72, 88)

// Blinds slides blinds open and shut; cue Tick.
func Blinds(name string, open *ui.Signal[float64], o BlindsOptions) ui.Element {
	text := fmt.Sprintf("home: Blinds %q needs an open share of 0 to 1", name)
	if strings.TrimSpace(name) == "" || open == nil {
		panic(text)
	}
	def(&o.Open, "Open")
	def(&o.Closed, "Closed")
	def(&o.Level, "%d%% open")
	def(&o.Position, "Position")
	at := valid(open.Get, func(v float64) bool { return v >= 0 && v <= 1 }, text)
	root := card(cardBase).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Row().BaseStyle(row, s.Gap(14)).Style(filled).Children(func() {
			blindsWindow(at)
			heading(name, 0.92, 2, func() {
				place(o.Room)
				kit.Numeric(func() string {
					switch pct := percent(at.Get()); pct {
					case 0:
						return o.Closed
					case 100:
						return o.Open
					default:
						return fmt.Sprintf(o.Level, pct)
					}
				}).BaseStyle(s.PaddingTop(6)).Style(bold, kept)
			})
		})
		stepped(open, o.Position, func() {
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("Blinds", "moved", "percent", percent(open.Peek()))
		}).Style(filled)
	})
}

// blindsWindow draws the slats down to open's share.
func blindsWindow(open *ui.Memo[float64]) {
	k := ui.AnimateTo(func() float32 { return float32(open.Get()) }, ui.Smooth)
	win := ui.Box().BaseStyle(windowBase).
		Style(kept, s.Radius(kit.Radius(1)), s.BorderWidth(kit.Space(0.75)), s.BorderColor(s.Palette.Border))
	win.Draw(rounded(func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		unit := r.H / 22
		p.Fill(r, s.Palette.Accent.Alpha(0.12), t.Radius)
		p.Line(r.X+r.W/2, r.Y, r.X+r.W/2, r.Y+r.H, 1, s.Palette.Border)
		p.Line(r.X, r.Y+r.H/2, r.X+r.W, r.Y+r.H/2, 1, s.Palette.Border)
		const slats = 10
		drop := r.H * (1 - k.Peek())
		gap := drop / slats
		slat := t.Resolve(t.SurfaceHover).Mix(t.Resolve(t.Border), 0.6)
		for i := range slats {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + float32(i)*gap, W: r.W, H: max(gap*0.8, unit/2)}, slat, 0)
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y + drop, W: r.W, H: unit}, s.Palette.TextMuted, 0)
	}))
	repaint(win, k.Get)
}
