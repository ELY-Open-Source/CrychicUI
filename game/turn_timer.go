package game

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TurnTimerOptions word the timer; Warn defaults to 10 seconds.
type TurnTimerOptions struct {
	Turn, Over string
	Warn       time.Duration
}

// TurnTimer drains a ring; nearing deadline plays Warning once.
func TurnTimer[P ui.StringValue](player P, deadline func() time.Time, total time.Duration, o TurnTimerOptions) ui.Element {
	const bad = "game: TurnTimer %q needs a player, a turn of a second or more and a warning within it"
	name := words(player)
	if name == nil {
		panic(fmt.Sprintf(bad, ""))
	}
	if deadline == nil {
		panic(fmt.Sprintf("game: TurnTimer %q requires non-nil deadline", ui.Untrack(name)))
	}
	who := ui.NewMemo(func() string {
		n := name()
		if strings.TrimSpace(n) == "" || total < time.Second || o.Warn < 0 || o.Warn > total {
			panic(fmt.Sprintf(bad, n))
		}
		return n
	})
	def(&o.Turn, "%s's turn")
	def(&o.Over, "Time's up")
	if o.Warn == 0 {
		o.Warn = min(10*time.Second, total)
	}
	turn := func() string { return fmt.Sprintf(o.Turn, who.Get()) }
	root := card(across, s.Gap(16), s.Padding(16)).Role(ui.RoleStatus).Label(turn)
	c, later, left := ui.Current(), timer(), ui.NewSignal(int64(0))
	near := func(secs int64) bool { return secs > 0 && secs <= int64(o.Warn/time.Second) }
	end := ui.NewMemo(deadline)
	var warned time.Time
	var tick func()
	tick = func() {
		until := end.Peek()
		secs, wake := countdown(c.Now(), until)
		left.Set(secs)
		if secs > 0 {
			later(wake, tick)
		}
		if near(secs) && !warned.Equal(until) {
			warned = until
			sound.Play(sound.Warning)
			kit.Log("TurnTimer", "warned", "left", secs)
		}
	}
	ui.Watch(end.Get, func(_, _ time.Time) { tick() })
	over, warn := func() bool { return left.Get() == 0 }, func() bool { return near(left.Get()) }
	ink := func() s.Color {
		switch {
		case over():
			return s.Palette.Danger
		case warn():
			return s.Palette.Warning
		}
		return s.Palette.Success
	}
	return root.Children(func() {
		turnDial(func() float32 { return float32(min(1, float64(left.Get())/total.Seconds())) }, ink, warn).Children(func() {
			kit.Numeric(func() string { return clock(left.Get()) }).Style(mono, rem(1.05), bold, kept, eased,
				s.TextColor(func() s.Color {
					if over() || warn() {
						return ink()
					}
					return s.Palette.Text
				}))
		})
		ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
			ui.Text(turn).Style(rem(0.95), bold, fullLine)
			ui.Row().Children(func() {
				ui.Show(over, func() { kit.Arrive(kit.Chip(o.Over, s.Palette.Danger), popping, 0) }, func() {
					kit.Muted(clock(int64(total/time.Second))).Style(mono, rem(0.72), kept)
				})
			})
		})
	})
}

// turnDial is a draining ring that pulses near its end.
func turnDial(share func() float32, ink func() s.Color, warn func() bool) ui.Element {
	arc, col := ui.AnimateTo(share, ui.Smooth), ui.AnimateColorTo(ink, ui.Snappy)
	beat := pulse(warn, time.Second)
	dial := ui.Box().BaseStyle(centered, s.Size(96)).
		Style(kept, ui.LivePose(func() s.Transform { return s.Transform{Scale: 1 + 0.06*beat.Get()} }))
	repaint(dial, arc.Get)
	repaint(dial, col.Get)
	return dial.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		w := p.Theme().Space(2)
		cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
		p.StrokePath(ring(cx, cy, rr), w, s.Palette.SurfaceHover)
		if arc.Peek() > 0 {
			p.StrokePath(ring(cx, cy, rr).Trim(0, arc.Peek()), w, col.Peek())
		}
	}))
}
