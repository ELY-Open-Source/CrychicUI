package devtools

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RateLimitOptions word the card; Used takes used and limit.
type RateLimitOptions struct{ Title, Used, Left, Limited, Resets, Reset string }

// quota is what is used of a limit.
type quota struct{ used, limit int64 }

func (q quota) share() float64 { return float64(q.used) / float64(q.limit) }

func (q quota) ink() s.Color {
	switch {
	case q.used >= q.limit:
		return s.Palette.Danger
	case q.share() >= 0.8:
		return s.Palette.Warning
	}
	return s.Palette.Accent
}

// RateLimit shows requests against a limit; reset is optional.
func RateLimit(used, limit func() int64, reset func() time.Time, o RateLimitOptions) ui.Element {
	def(&o.Title, "Rate limit")
	spent, most, until := orBad(used), orBad(limit), orZero(reset)
	now := checked(func() quota {
		q := quota{spent(), most()}
		if q.used < 0 || q.limit <= 0 {
			panic(fmt.Sprintf("devtools: RateLimit %q needs used of at least 0 and a positive limit", o.Title))
		}
		return q
	})
	def(&o.Used, "%s of %s requests")
	def(&o.Left, "%s left")
	def(&o.Limited, "Limited")
	def(&o.Resets, "Resets in %s")
	def(&o.Reset, "Window reset")
	number, ink := numbers(), func() s.Color { return now.Get().ink() }
	full := func() bool { return now.Get().used >= now.Get().limit }
	return card(ui.RoleStatus, s.Gap(12), s.Padding(16)).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(12)).Style(filled).Children(func() {
			tile("gauge", ink, 9)
			ui.Column().Style(flexible).Children(func() {
				kit.Muted(o.Title).Style(rem(0.75), bold)
				kit.Numeric(func() string {
					pct := min(100, math.Round(now.Get().share()*100))
					if !full() {
						pct = min(pct, 99)
					}
					return fmt.Sprintf("%.0f%%", pct)
				}).Style(rem(1.4), bold, kept, s.TextColor(ui.AnimateColorTo(ink, ui.Snappy).Get))
			})
			ui.Show(full, func() {
				kit.Arrive(kit.Chip(o.Limited, s.Palette.Danger), kit.From{Scale: 0.8, Fade: 1}, 0)
			}, func() {
				kit.Chip(func() string { return fmt.Sprintf(o.Left, number(now.Get().limit-now.Get().used)) }, ink)
			})
		})
		meter(o.Title, func() float64 { return now.Get().share() }, ink, 2)
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			kit.Muted(func() string { return fmt.Sprintf(o.Used, number(now.Get().used), number(now.Get().limit)) }).
				Style(rem(0.75), flexible)
			ui.Show(func() bool { return !until().IsZero() }, func() {
				left := countdown(until)
				ui.Box().BaseStyle(across, s.Gap(4)).Style(kept, muted).Children(func() {
					glyph("timer", 14)
					kit.Numeric(func() string {
						if left.Get() > 0 {
							return fmt.Sprintf(o.Resets, span(left.Get()))
						}
						return o.Reset
					}).Style(rem(0.75), kept)
				})
			})
		})
	})
}
