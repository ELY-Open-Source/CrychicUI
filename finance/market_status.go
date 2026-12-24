package finance

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MarketStatusOptions word the card; Next takes the formatted time.
type MarketStatusOptions struct{ Open, Closed, Next, DateFormat, Opens, Closes string }

// MarketStatus shows open or closed with a countdown.
func MarketStatus(open func() bool, next func() time.Time, o MarketStatusOptions) ui.Element {
	if open == nil {
		panic("finance: MarketStatus requires non-nil open")
	}
	due := checked(func() time.Time {
		if next == nil || next().IsZero() {
			panic("finance: MarketStatus needs a next transition")
		}
		return next()
	})
	def(&o.Open, "Market open")
	def(&o.Closed, "Market closed")
	def(&o.Next, "Next %s")
	def(&o.DateFormat, "Jan 02 15:04")
	def(&o.Opens, "Opens in")
	def(&o.Closes, "Closes in")
	open = ui.NewMemo(open).Get
	secs := countdown(due.Get)
	ink := pick(open, s.Palette.Success, s.Palette.TextMuted)
	return card(8, stackBase).Children(func() {
		row(12, func() {
			tile(pick(open, "store", "moon"), ink, 10)
			stack(2, func() {
				ui.Row().BaseStyle(across, s.Gap(8)).Children(func() {
					beacon(open, ink)
					ui.Text(pick(open, o.Open, o.Closed)).Style(bold, kept).ContentTransition(fading)
				})
				line(func() string { return fmt.Sprintf(o.Next, due.Get().Format(o.DateFormat)) }, 0.75).Style(muted, filled)
			})
		})
		ui.Show(func() bool { return secs() > 0 }, func() {
			ui.Row().BaseStyle(across, s.Padding(10, 12)).Style(filled, corners(), surface).Children(func() {
				ui.Text(pick(open, o.Closes, o.Opens)).Style(muted, rem(0.8), s.Grow(1))
				figure(func() string {
					left := max(0, secs())
					return fmt.Sprintf("%02d:%02d:%02d", left/3600, left/60%60, left%60)
				}, 1.3).Style(bold)
			})
		})
	})
}

// countdown follows the whole seconds left until due.
func countdown(due func() time.Time) func() int64 {
	c, ticks, stop := ui.Current(), ui.NewSignal(0), func() {}
	ui.OnCleanup(func() { stop() })
	// Whole seconds from Unix times: Sub saturates past 292 years.
	left := func(now, next time.Time) int64 {
		secs := next.Unix() - now.Unix()
		if next.Nanosecond() > now.Nanosecond() {
			secs++
		}
		return secs
	}
	ui.Effect(func() {
		ticks.Get()
		stop()
		at, next := c.Now(), due()
		if left(at, next) <= 0 {
			return
		}
		frac := time.Duration((next.Nanosecond() - at.Nanosecond() + 1e9) % 1e9)
		if frac == 0 {
			frac = time.Second
		}
		stop = c.After(frac+time.Millisecond, func() { ticks.Set(ticks.Peek() + 1) })
	})
	return func() int64 { ticks.Get(); return left(c.Now(), due()) }
}

// beacon is a dot whose halo pulses while on.
func beacon(on func() bool, ink func() s.Color) {
	halo := ui.Box().BaseStyle(s.Size(16)).Style(kept)
	core := ui.AnimateColorTo(ink, ui.Snappy)
	pulse, beats := ui.NewAnimated(0, ui.Animation{}), ui.NewMemo(on)
	ui.Watch(beats.Get, func(on, _ bool) {
		if !on {
			pulse.Jump(0)
			return
		}
		pulse.Play([]ui.Keyframe{{}, {At: 1600 * time.Millisecond, Value: 1, Ease: ui.Linear}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
	})
	halo.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		if beats.Peek() {
			beat := float32(0.5 + 0.5*math.Sin(2*math.Pi*float64(pulse.Peek())))
			p.Fill(r, core.Peek().Alpha(0.25*beat), 999)
		}
		d := r.W * 0.55
		p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, core.Peek(), 999)
	}))
	repaint(halo, core.Get)
	repaint(halo, pulse.Get)
	repaint(halo, beats.Get)
}
