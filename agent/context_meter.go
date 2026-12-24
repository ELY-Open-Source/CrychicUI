package agent

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContextMeterOptions tune a ContextMeter.
type ContextMeterOptions struct {
	Label, Tokens, Warning string
}

var meterBase = s.Of(across, s.Gap(12), s.Padding(8, 12))

// ContextMeter is a ring of context used; warns near full.
func ContextMeter(used func() int, limit int, o ContextMeterOptions) ui.Element {
	need("ContextMeter", "used", used)
	now := valid(used, func(n int) bool { return n >= 0 && limit > 0 && n <= limit }, func(n int) string {
		return fmt.Sprintf("agent: ContextMeter needs 0 ≤ used ≤ limit, got %d of %d", n, limit)
	})
	def(&o.Label, "Context window")
	def(&o.Tokens, "%s of %s tokens")
	def(&o.Warning, "Older messages will be summarized")
	share := func() float64 { return float64(now.Get()) / float64(limit) }
	ink := meterInk(share)
	root := ui.Row().BaseStyle(meterBase).Style(hugged, bordered, rounded(), s.Background(s.Palette.Background)).Role(ui.RoleGroup).Label(o.Label)
	return root.Children(func() {
		contextRing(o.Label, share, ink)
		ui.Column().BaseStyle(s.Gap(2)).Children(func() {
			ui.Text(o.Label).Style(bold, oneLine)
			kit.Numeric(func() string { return fmt.Sprintf(o.Tokens, short(now.Get()), short(limit)) }).Style(rem(0.8), muted)
			ui.Show(func() bool { return share() >= 0.8 }, func() {
				kit.Arrive(note(o.Warning, 0.75).Style(s.TextColor(ink)), kit.From{Y: 4, Fade: 1}, 0)
			})
		})
	})
}

// contextRing is the arc and percent of a share.
func contextRing(label string, share func() float64, ink func() s.Color) {
	ring := ui.Box().BaseStyle(centered, s.Size(48)).Style(kept).Role(ui.RoleProgress).Label(label).Range(0, 1, share)
	arc := ui.AnimateTo(func() float32 { return float32(share()) }, ui.Smooth)
	col := ui.AnimateColorTo(ink, ui.Snappy)
	repaint(ring, func() {
		arc.Get()
		col.Get()
	})
	ring.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		side := min(r.W, r.H)
		w := side * 5 / 48
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, side/2-w
		var track, fill ui.Path
		p.StrokePath(track.Circle(cx, cy, rad), w, s.Palette.Border)
		if at := arc.Peek(); at > 0 {
			p.Transform(ui.Rotation(-90).Around(cx, cy), func() { p.StrokePath(fill.Circle(cx, cy, rad).Trim(0, at), w, col.Peek()) })
		}
	}))
	ring.Children(func() {
		kit.Numeric(func() string { return fmt.Sprintf("%.0f%%", share()*100) }).Style(rem(0.75), bold)
	})
}

// short writes n as 950, 12.4k or 1.2M.
func short(n int) string {
	switch {
	case n >= 1_000_000:
		return trim(fmt.Sprintf("%.1f", float64(n)/1e6)) + "M"
	case n >= 1000:
		return trim(fmt.Sprintf("%.1f", float64(n)/1e3)) + "k"
	}
	return fmt.Sprint(n)
}

func trim(s string) string {
	if len(s) > 2 && s[len(s)-2:] == ".0" {
		return s[:len(s)-2]
	}
	return s
}
