package game

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HealthBarOptions word the bar; Count takes hp and max.
type HealthBarOptions struct{ Label, Count string }

// HealthBar shows hit points; damage leaves a trail that drains.
func HealthBar[H, M ui.FloatValue](hp H, most M, o HealthBarOptions) ui.Element {
	def(&o.Label, "HP")
	type points struct{ hp, most int }
	readHP, readMost := whole(hp), whole(most)
	now := ui.NewMemo(func() points {
		v := points{readHP(), readMost()}
		if v.most <= 0 || v.hp < 0 || v.hp > v.most {
			panic(fmt.Sprintf("game: HealthBar %q needs 0 <= hp <= max and a positive max", o.Label))
		}
		return v
	})
	def(&o.Count, "%d / %d")
	share := ui.NewMemo(func() float32 { return float32(float64(now.Get().hp) / float64(now.Get().most)) })
	ink := func() s.Color {
		switch v := share.Get(); {
		case v <= 0.25:
			return s.Palette.Danger
		case v <= 0.5:
			return s.Palette.Warning
		}
		return s.Palette.Success
	}
	count := func() string { return fmt.Sprintf(o.Count, now.Get().hp, now.Get().most) }
	root := ui.Column().BaseStyle(s.Gap(6)).Style(filled).Role(ui.RoleMeter).Label(o.Label).
		Range(0, 1, func() float64 { return float64(share.Get()) }).Value(count)
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(6)).Style(filled).Children(func() {
			beat := pulse(func() bool { return share.Get() <= 0.25 && now.Get().hp > 0 }, 900*time.Millisecond)
			glyph("heart", 14).Style(eased, s.TextColor(ink), ui.LivePose(func() s.Transform { return s.Transform{Scale: 1 + 0.15*beat.Get()} }))
			ui.Text(o.Label).Style(rem(0.75), bold, restLine)
			kit.Numeric(count).Style(mono, rem(0.75), bold, kept)
		})
		healthTrack(share, ink)
	})
}

// healthTrack draws the bar over its draining trail.
func healthTrack(share *ui.Memo[float32], ink func() s.Color) {
	const wait = 450 * time.Millisecond
	fill, col := ui.AnimateTo(share.Get, ui.Snappy), ui.AnimateColorTo(ink, ui.Snappy)
	c, later := ui.Current(), timer()
	trail, made := ui.NewAnimated(ui.Untrack(share.Get), ui.Smooth), false
	var held float32
	var hit time.Time
	ui.Watch(share.Get, func(v, prev float32) {
		if !made {
			made = true
			return
		}
		now := c.Now()
		if v < prev {
			// The trail holds where the bar was, then drains.
			if now.Sub(hit) > wait {
				held = prev
			}
			held, hit = max(held, prev), now
		}
		rest := wait - now.Sub(hit)
		if rest <= 0 {
			trail.Set(v)
			return
		}
		trail.Set(held)
		later(rest, func() { trail.Set(share.Peek()) })
	})
	b := ui.Box().BaseStyle(s.Height(14)).Style(filled, pill, s.Background(s.Palette.SurfaceHover))
	b.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		at, lag := fill.Peek(), trail.Peek()
		if lag > at {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * lag, H: r.H}, s.Palette.Danger.Alpha(0.35), 999)
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * at, H: r.H}, col.Peek(), 999)
		p.Fill(ui.Rect{X: r.X + r.H/2, Y: r.Y + r.H*0.18, W: max(0, r.W*at-r.H), H: r.H * 0.22}, s.Palette.Background.Alpha(0.3), 999)
	}))
	repaint(b, fill.Get)
	repaint(b, trail.Get)
	repaint(b, col.Get)
}
