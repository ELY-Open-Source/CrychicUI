package devtools

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MemoryOptions word the card; Value, Peak and Limit are formats.
type MemoryOptions struct{ Title, Value, Peak, Limit string }

// heap is the samples as drawn, scaled by peak.
type heap struct {
	now, hi, limit, peak float64
	scaled               []float64
}

// Memory charts heap use over time against a limit.
func Memory[V ui.ListValue[float64], L ui.FloatValue](samples V, limit L, o MemoryOptions) ui.Element {
	read, most, given := listed[float64](samples), num(limit), o.Title
	now := checked(func() heap {
		all, top := read(), most()
		lo, hi := bounds("Memory", all)
		if lo < 0 || !finite(top) || top <= 0 || len(all) < 2 {
			panic(fmt.Sprintf("devtools: Memory %q needs two or more non-negative samples and a positive limit", given))
		}
		// Scale by the peak first so headroom cannot overflow.
		v := heap{now: all[len(all)-1], hi: hi, limit: top, peak: max(hi, top), scaled: make([]float64, len(all))}
		for i, n := range all {
			v.scaled[i] = n / v.peak
		}
		return v
	})
	def(&o.Title, "Heap")
	def(&o.Value, "%s MB")
	def(&o.Peak, "Peak %s")
	def(&o.Limit, "Limit %s")
	ink := func() s.Color {
		switch v := now.Get(); {
		case v.now >= v.limit*0.9:
			return s.Palette.Danger
		case v.now >= v.limit*0.7:
			return s.Palette.Warning
		}
		return s.Palette.Accent
	}
	size := func(v float64) string {
		return fmt.Sprintf(o.Value, strconv.FormatFloat(math.Round(v), 'g', 6, 64))
	}
	return card(ui.RoleGroup, s.Gap(12), s.Padding(16)).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(12)).Style(filled).Children(func() {
			tile("memory-stick", ink, 9)
			ui.Column().Style(flexible).Children(func() {
				kit.Muted(o.Title).Style(rem(0.75), bold)
				kit.Numeric(func() string { return size(now.Get().now) }).Style(rem(1.3), bold, kept)
			})
			ui.Column().BaseStyle(s.Gap(4), s.Align(s.End)).Children(func() {
				kit.Chip(func() string { return fmt.Sprintf(o.Peak, size(now.Get().hi)) }, s.Palette.Warning)
				kit.Chip(func() string { return fmt.Sprintf(o.Limit, size(now.Get().limit)) }, s.Palette.Danger)
			})
		})
		chart := ui.Box().BaseStyle(s.Height(112)).Style(filled).Role(ui.RoleImage).Label(o.Title)
		draw, col := drawIn(800*time.Millisecond), ui.AnimateColorTo(ink, ui.Snappy)
		paints(chart, 0, func() { now.Get(); draw.Get(); col.Get() }, func(p *ui.Painter, r ui.Rect) {
			v, space := now.Peek(), r.H/28
			ly := r.Y + r.H - r.H*float32(v.limit/v.peak/1.1)
			for x := r.X; space > 0 && x < r.X+r.W; x += 3 * space {
				p.Line(x, ly, min(x+1.5*space, r.X+r.W), ly, 1, s.Palette.Danger.Alpha(0.6))
			}
			shaded(p, r, v.scaled, 0, 1.1, draw.Peek(), space/2, col.Peek(), col.Peek().Alpha(0.15))
		})
	})
}
