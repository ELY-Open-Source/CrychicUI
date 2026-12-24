package game

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WheelSlice is one slice of a SpinWheel.
type WheelSlice struct{ ID, Text string }

// SpinWheelOptions word the wheel; Result takes the slice.
type SpinWheelOptions struct {
	Spin, Result string
	Rand         func(n int) int
}

// land is the angle that points at slice i.
func land(i, n int) float64 { return mod(-(float64(i)+0.5)*2*math.Pi/float64(n), 2*math.Pi) }

// under is the slice pointed at, turned by phi.
func under(phi float64, n int) int { return int(mod(-phi, 2*math.Pi)/(2*math.Pi/float64(n))) % n }

// spinTurn is where the wheel turns from and to.
type spinTurn struct{ from, to float64 }

// SpinWheel spins to a random slice; cue Tick per slice.
func SpinWheel[L ui.ListValue[WheelSlice]](list L, picked *ui.Signal[string], o SpinWheelOptions) ui.Element {
	def(&o.Spin, "Spin")
	bad := fmt.Sprintf("game: SpinWheel %q needs 2 to 12 slices and a pick in range", o.Spin)
	read, id := kit.List[WheelSlice](list), func(w WheelSlice) string { return w.ID }
	if picked == nil || read == nil {
		panic(bad)
	}
	// where is the picked slice, -1 for none.
	where := func(all []WheelSlice, id string) int {
		return slices.IndexFunc(all, func(w WheelSlice) bool { return w.ID == id })
	}
	now := checked(read, id, fmt.Sprintf("game: SpinWheel %q", o.Spin), func(all []WheelSlice) {
		if len(all) < 2 || len(all) > 12 || picked.Get() != "" && where(all, picked.Get()) < 0 {
			panic(bad)
		}
		for _, w := range all {
			if strings.TrimSpace(w.Text) == "" {
				panic(fmt.Sprintf("game: SpinWheel %q has a blank slice", o.Spin))
			}
		}
	})
	def(&o.Result, "Landed on %s")
	if o.Rand == nil {
		o.Rand = chance()
	}
	pick := func() int {
		if picked.Get() == "" {
			return -1
		}
		return where(now.Get(), picked.Get())
	}
	type aim struct{ at, n int }
	seen, turn, u := aim{-1, 0}, ui.NewSignal(spinTurn{}), ui.NewAnimated(1, ui.Animation{})
	// A new pick or count turns the wheel there.
	ui.Watch(func() aim { return aim{pick(), len(now.Get())} }, func(v, _ aim) {
		if v == seen {
			return
		}
		seen = v
		to := turn.Peek().to
		if v.at >= 0 {
			to = land(v.at, v.n)
		}
		turn.Set(spinTurn{to, to})
	})
	phi := ui.NewMemo(func() float64 {
		t := turn.Get()
		return t.from + (t.to-t.from)*(1-math.Pow(1-float64(u.Get()), 3))
	})
	spinning := ui.NewMemo(func() bool { return u.Get() < 1 && turn.Get().from != turn.Get().to })
	ui.Watch(func() int { return under(phi.Get(), len(now.Get())) }, func(int, int) {
		if spinning.Peek() {
			sound.Play(sound.Tick)
		}
	})
	root := card(stageBase).Role(ui.RoleGroup)
	return root.Children(func() {
		wheel := ui.Box().BaseStyle(s.Size(240)).Style(kept)
		repaint(wheel, phi.Get)
		repaint(wheel, now.Get)
		wheel.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) { drawWheel(p, r, len(now.Peek()), phi.Peek()) }))
		wheel.Children(func() {
			space := kit.Space(1)
			rows(now.Get, id, func(_ string, at func() int, slice func() WheelSlice) {
				ui.Text(func() string { return slice().Text }).BaseStyle(s.Width(72)).
					Style(rem(0.68), bold, inked(s.Palette.AccentText), placed, s.Left(kit.Space(21)), s.Top(kit.Space(28)),
						s.TextAlign(s.Center), s.SingleLine(true), ui.LivePose(func() s.Transform {
							sin, cos := math.Sincos((float64(at())+0.5)*2*math.Pi/float64(len(now.Get())) + phi.Get())
							return s.Transform{X: 18 * space() * float32(sin), Y: -18 * space() * float32(cos)}
						}))
			})
		})
		shown(ui.Text(func() string {
			if i := pick(); i >= 0 {
				return fmt.Sprintf(o.Result, now.Get()[i].Text)
			}
			return ""
		}).Style(rem(0.95), bold, kept), func() bool { return pick() >= 0 && !spinning.Get() })
		action(o.Spin, "rotate-ccw", func() {
			if spinning.Peek() {
				return
			}
			all := now.Peek()
			n := len(all)
			i := o.Rand(n)
			if i < 0 || i >= n {
				panic(fmt.Sprintf("game: SpinWheel %q Rand gave %d for %d slices", o.Spin, i, n))
			}
			from, to := mod(turn.Peek().to, 2*math.Pi), land(i, n)
			for to < from+8*math.Pi {
				to += 2 * math.Pi
			}
			seen = aim{i, n}
			u.Jump(0)
			u.Play([]ui.Keyframe{{}, {At: 3 * time.Second, Value: 1}})
			turn.Set(spinTurn{from, to})
			picked.Set(all[i].ID)
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("SpinWheel", "spun", "slice", i)
		}).Busy(spinning)
	})
}

// drawWheel paints n slices turned by phi, and the pointer.
func drawWheel(p *ui.Painter, r ui.Rect, n int, phi float64) {
	t := p.Theme()
	inks := []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger,
		mixed(t, s.Palette.Accent, s.Palette.Danger, 0.5), mixed(t, s.Palette.Success, s.Palette.Accent, 0.5)}
	step, u := 2*math.Pi/float64(n), r.W/60
	cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-u
	for i := range n {
		ink := inks[i%len(inks)]
		if i == n-1 && n%len(inks) == 1 {
			ink = inks[2]
		}
		a := float64(i)*step + phi
		p.FillPath(wedge(cx, cy, rr, a, a+step), ink.Alpha(0.85))
	}
	p.StrokePath(ring(cx, cy, rr), 0.75*u, s.Palette.Background)
	p.FillPath(ring(cx, cy, 4*u), s.Palette.Background)
	p.FillPath(ring(cx, cy, 2.5*u), s.Palette.Text)
	var tip ui.Path
	tip.MoveTo(cx-2.5*u, r.Y).LineTo(cx+2.5*u, r.Y).LineTo(cx, r.Y+5*u)
	p.FillPath(tip.Close(), s.Palette.Text)
}

// mod is a non-negative remainder.
func mod(a, b float64) float64 {
	r := math.Mod(a, b)
	if r < 0 {
		r += b
	}
	return r
}
