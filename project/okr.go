package project

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KeyResult is one objective key result.
type KeyResult struct {
	ID, Title       string
	Current, Target float64
}

// OKROptions word the card; Owner and Period are optional.
type OKROptions struct{ Owner, Period, Label string }

// OKR shows an objective with key result bars.
func OKR[V ui.ListValue[KeyResult]](objective string, results V, o OKROptions) ui.Element {
	bad := fmt.Sprintf("project: OKR %q needs key results", objective)
	read := kit.List[KeyResult](results)
	if objective == "" || read == nil {
		panic(bad)
	}
	def(&o.Label, "KR%d")
	id := func(r KeyResult) string { return r.ID }
	now := ui.NewMemoFunc(func() []KeyResult {
		all := read()
		if len(all) == 0 {
			panic(bad)
		}
		titles := make([]string, len(all))
		for i, r := range all {
			if r.Current < 0 || r.Target <= 0 || !finite(r.Current) || !finite(r.Target) {
				panic(fmt.Sprintf("project: OKR %q has an invalid result %q", objective, r.Title))
			}
			titles[i] = r.Title
		}
		unique("OKR", titles)
		kit.Unique(all, id, fmt.Sprintf("project: OKR %q", objective))
		return all
	}, nil)
	share := func(r KeyResult) float64 { return min(1, r.Current/r.Target) }
	score := func() float64 {
		sum := 0.0
		for _, r := range now.Get() {
			sum += share(r)
		}
		return sum / float64(len(now.Get()))
	}
	ink := func(v func() float64) func() s.Color {
		return func() s.Color {
			switch at := v(); {
			case at >= 0.7:
				return s.Palette.Success
			case at >= 0.4:
				return s.Palette.Warning
			}
			return s.Palette.Danger
		}
	}
	number := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	return card().Children(func() {
		ui.Column().BaseStyle(s.Gap(10), s.Padding(12)).Style(filled, s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(10)).Style(filled).Children(func() {
				tile("target", always(s.Palette.Accent))
				ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
					ui.Text(objective).Style(rem(0.9), bold, filled)
					if o.Owner != "" || o.Period != "" {
						ui.Box().BaseStyle(across, s.Gap(6)).Style(filled).Children(func() {
							if o.Owner != "" {
								face(func() string { return o.Owner }, 5, 0.5)
								kit.Muted(o.Owner).Style(rem(0.72), kept)
							}
							kit.Muted(o.Period).Style(rem(0.72), restLine)
						})
					}
				})
				kit.Chip(func() string { return fmt.Sprintf("%d%%", percent(score())) }, ink(score))
			})
			progress(objective, score, ink(score))
		})
		ui.Column().BaseStyle(s.Gap(12), s.Padding(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, id, func(k string, result func() KeyResult) {
				title, level := func() string { return result().Title }, func() float64 { return share(result()) }
				last := 0
				place := func() int {
					if i := slices.IndexFunc(now.Get(), func(r KeyResult) bool { return r.ID == k }); i >= 0 {
						last = i + 1
					}
					return last
				}
				arrive(ui.Column().BaseStyle(s.Gap(6)).Style(filled)).Children(func() {
					ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
						kit.Muted(func() string { return fmt.Sprintf(o.Label, place()) }).BaseStyle(s.Padding(1, 6)).
							Style(rem(0.65), bold, kept, s.Radius(999), s.Background(s.Palette.SurfaceHover))
						ui.Text(title).Style(rem(0.8), flexible)
						kit.Numeric(func() string { return number(result().Current) + "/" + number(result().Target) }).
							BaseStyle(s.MaxWidth(120)).Style(rem(0.75), bold, kept, s.SingleLine(true), muted)
					})
					progress(title, level, ink(level))
				})
			})
		})
	})
}
