package project

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WorkloadPerson is a load; 1 is full capacity.
type WorkloadPerson struct {
	ID, Name, Role string
	Load           float64
}

// WorkloadOptions word the card.
type WorkloadOptions struct{ Title, Over, Balanced string }

// Workload shows people with load bars.
func Workload[V ui.ListValue[WorkloadPerson]](team V, o WorkloadOptions) ui.Element {
	def(&o.Title, "Workload")
	def(&o.Over, "%d over capacity")
	def(&o.Balanced, "Balanced")
	bad := fmt.Sprintf("project: Workload %q needs people", o.Title)
	read := kit.List[WorkloadPerson](team)
	if read == nil {
		panic(bad)
	}
	id := func(p WorkloadPerson) string { return p.ID }
	now := ui.NewMemoFunc(func() []WorkloadPerson {
		all := read()
		if len(all) == 0 {
			panic(bad)
		}
		names := make([]string, len(all))
		for i, p := range all {
			if p.Load < 0 || p.Load > 2 || !finite(p.Load) {
				panic(fmt.Sprintf("project: Workload %q has load %v for %q", o.Title, p.Load, p.Name))
			}
			names[i] = p.Name
		}
		unique("Workload", names)
		kit.Unique(all, id, fmt.Sprintf("project: Workload %q", o.Title))
		return all
	}, nil)
	over := func() (n int) {
		for _, p := range now.Get() {
			if p.Load > 1 {
				n++
			}
		}
		return n
	}
	return card().Children(func() {
		kit.CardHead("gauge", o.Title, func() {
			kit.Chip(func() string {
				if n := over(); n > 0 {
					return fmt.Sprintf(o.Over, n)
				}
				return o.Balanced
			}, func() s.Color {
				if over() > 0 {
					return s.Palette.Danger
				}
				return s.Palette.Success
			})
		})
		ui.Column().BaseStyle(s.Gap(12), s.Padding(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, id, func(_ string, person func() WorkloadPerson) {
				name, load := func() string { return person().Name }, func() float64 { return person().Load }
				ink := func() s.Color {
					switch v := load(); {
					case v > 1:
						return s.Palette.Danger
					case v >= 0.85:
						return s.Palette.Warning
					}
					return s.Palette.Accent
				}
				arrive(ui.Box().BaseStyle(across, s.Gap(10)).Style(filled)).Children(func() {
					face(name, 8, 0.65)
					ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
						ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
							ui.Text(name).Style(rem(0.8), bold, s.MinWidth(0), s.SingleLine(true))
							kit.Muted(func() string { return person().Role }).Style(rem(0.7), restLine)
							kit.Numeric(func() string { return fmt.Sprintf("%.0f%%", math.Round(load()*100)) }).
								Style(rem(0.75), bold, kept, eased, s.TextColor(ink))
						})
						progress(name, func() float64 { return min(1, load()) }, ink)
					})
				})
			})
		})
	})
}
