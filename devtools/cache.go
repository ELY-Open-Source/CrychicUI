package devtools

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CacheStats describe a cache; History holds hit rates, 0..1.
type CacheStats struct {
	Hits, Misses, Keys, Evictions, Size, Capacity int64
	History                                       []float64
}

// rate is hits over requests; ok is false before any.
func (v CacheStats) rate() (rate float64, ok bool) {
	if requests := float64(v.Hits) + float64(v.Misses); requests > 0 {
		return float64(v.Hits) / requests, true
	}
	return 0, false
}

func (v CacheStats) ink() s.Color {
	switch rate, ok := v.rate(); {
	case !ok:
		return s.Palette.TextMuted
	case rate >= 0.9:
		return s.Palette.Success
	case rate >= 0.7:
		return s.Palette.Warning
	}
	return s.Palette.Danger
}

// CacheOptions word the card.
type CacheOptions struct{ Title, HitRate, Hits, Misses, Keys, Evictions, Of, Idle string }

// Cache shows a cache's hit rate and size.
func Cache(stats func() CacheStats, o CacheOptions) ui.Element {
	def(&o.Title, "Cache")
	read := orZero(stats)
	now := checked(func() CacheStats {
		v := read()
		if v.Hits < 0 || v.Misses < 0 || v.Keys < 0 || v.Evictions < 0 || v.Size < 0 || v.Capacity <= 0 || v.Size > v.Capacity {
			panic(fmt.Sprintf("devtools: Cache %q needs non-negative counts and a size within a positive capacity", o.Title))
		}
		for _, h := range v.History {
			if !finite(h) || h < 0 || h > 1 {
				panic(fmt.Sprintf("devtools: Cache %q hit rate %v is outside 0..1", o.Title, h))
			}
		}
		return v
	})
	def(&o.HitRate, "hit rate")
	def(&o.Hits, "Hits")
	def(&o.Misses, "Misses")
	def(&o.Keys, "Keys")
	def(&o.Evictions, "Evictions")
	def(&o.Of, "of")
	def(&o.Idle, "No requests")
	return card(ui.RoleGroup).Children(func() {
		kit.CardHead("zap", o.Title, nil)
		ui.Column().BaseStyle(s.Gap(12), s.Padding(12, 16, 16, 16)).Style(filled).Children(func() {
			ui.Box().BaseStyle(across, s.Gap(16)).Style(filled).Children(func() {
				cacheGauge(now.Get, o)
				cacheCounts(now.Get, o)
			})
			cacheSize(now.Get, o)
			ui.Show(func() bool { return len(now.Get().History) > 1 }, func() {
				chart(o.HitRate, 48, 700*time.Millisecond, 1.0/24, 0.12, func() ([]float64, float64, float64) {
					all := now.Get().History
					if len(all) == 0 {
						return nil, 0, 1
					}
					// Scale from just under the lowest rate, so changes show.
					lo, _ := bounds("Cache", all)
					return all, max(0, lo-0.05), 1
				}, func() s.Color { return now.Get().ink() })
			})
		})
	})
}

// cacheGauge is a ring filled to the hit rate.
func cacheGauge(now func() CacheStats, o CacheOptions) {
	rate := func() float64 { v, _ := now().rate(); return v }
	gauge := ui.Box().BaseStyle(centered, s.Size(104)).Style(kept).Role(ui.RoleMeter).Label(o.HitRate).Range(0, 1, rate)
	sweep := drawIn(900 * time.Millisecond)
	share := ui.AnimateTo(func() float32 { return float32(rate()) }, ui.Smooth)
	col := ui.AnimateColorTo(func() s.Color { return now().ink() }, ui.Snappy)
	paints(gauge, 0, func() { sweep.Get(); share.Get(); col.Get() }, func(p *ui.Painter, r ui.Rect) {
		w := r.H / 13
		cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, min(r.W, r.H)/2-w/2
		p.StrokePath(ring(cx, cy, rr), w, s.Palette.SurfaceHover)
		if k := share.Peek() * sweep.Peek(); k > 0 {
			p.StrokePath(ring(cx, cy, rr).Trim(0, k), w, col.Peek())
		}
	}).Children(func() {
		ui.Column().BaseStyle(s.Align(s.Center)).Children(func() {
			kit.Numeric(func() string {
				v := now()
				rate, ok := v.rate()
				if !ok {
					return o.Idle
				}
				pct := rate * 100
				// Never 100% with a miss, nor 0% with a hit.
				if v.Misses > 0 {
					pct = min(pct, 99.9)
				}
				if v.Hits > 0 {
					pct = max(pct, 0.1)
				}
				return strconv.FormatFloat(pct, 'f', 1, 64) + "%"
			}).Style(rem(1.05), bold, kept)
			kit.Muted(o.HitRate).Style(rem(0.62), kept)
		})
	})
}

// cacheCounts is the four counters in a grid.
func cacheCounts(now func() CacheStats, o CacheOptions) {
	number := numbers()
	ui.Box().BaseStyle(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(8)).Style(flexible).Children(func() {
		arrive := kit.Stagger()
		for _, stat := range []struct {
			name string
			n    func(CacheStats) int64
		}{
			{o.Hits, func(v CacheStats) int64 { return v.Hits }}, {o.Misses, func(v CacheStats) int64 { return v.Misses }},
			{o.Keys, func(v CacheStats) int64 { return v.Keys }}, {o.Evictions, func(v CacheStats) int64 { return v.Evictions }},
		} {
			cell := ui.Column().BaseStyle(wordBase, s.Padding(8)).Style(s.MinWidth(0), s.Radius(kit.Radius(1)),
				s.Background(s.Palette.SurfaceHover.Alpha(0.6)))
			arrive(cell).Children(func() {
				kit.Muted(stat.name).Style(rem(0.65), bold, fullLine)
				kit.Numeric(func() string { return number(stat.n(now())) }).Style(rem(0.9), bold, fullLine)
			})
		}
	})
}

// cacheSize is the bytes used of the capacity.
func cacheSize(now func() CacheStats, o CacheOptions) {
	ui.Column().BaseStyle(s.Gap(6)).Style(filled).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(4)).Style(filled).Children(func() {
			glyph("hard-drive", 14).Style(muted)
			typography.Bytes(func() int64 { return now().Size }).Style(rem(0.75), bold, kept)
			kit.Muted(o.Of).Style(rem(0.75), kept)
			typography.Bytes(func() int64 { return now().Capacity }).Style(rem(0.75), muted, kept)
		})
		fill := func() float64 { return float64(now().Size) / float64(now().Capacity) }
		meter(o.Title, fill, func() s.Color {
			if fill() >= 0.9 {
				return s.Palette.Warning
			}
			return s.Palette.Accent
		}, 1.5)
	})
}
