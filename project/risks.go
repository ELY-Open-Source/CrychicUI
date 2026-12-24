package project

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Risk rates likelihood and impact from 1 to 5.
type Risk struct {
	ID, Title          string
	Likelihood, Impact int
}

// RisksOptions word the card, axes and severity tags.
type RisksOptions struct{ Title, Likelihood, Impact, Low, Medium, High string }

var cellBase = s.Of(s.Height(48), s.Gap(2), s.Padding(3))

// Risks shows a likelihood by impact grid.
func Risks[V ui.ListValue[Risk]](risks V, o RisksOptions) ui.Element {
	def(&o.Title, "Risks")
	def(&o.Likelihood, "Likelihood")
	def(&o.Impact, "Impact")
	def(&o.Low, "Low")
	def(&o.Medium, "Medium")
	def(&o.High, "High")
	bad := fmt.Sprintf("project: Risks %q needs risks", o.Title)
	read := kit.List[Risk](risks)
	if read == nil {
		panic(bad)
	}
	id := func(risk Risk) string { return risk.ID }
	now := ui.NewMemoFunc(func() []Risk {
		all := read()
		if len(all) == 0 {
			panic(bad)
		}
		titles := make([]string, len(all))
		for i, risk := range all {
			if risk.Likelihood < 1 || risk.Likelihood > 5 || risk.Impact < 1 || risk.Impact > 5 {
				panic(fmt.Sprintf("project: Risks %q has %q off the 5 by 5 grid", o.Title, risk.Title))
			}
			titles[i] = risk.Title
		}
		unique("Risks", titles)
		kit.Unique(all, id, fmt.Sprintf("project: Risks %q", o.Title))
		return all
	}, nil)
	level := func(score int) (string, s.Color) {
		switch {
		case score >= 12:
			return o.High, s.Palette.Danger
		case score >= 5:
			return o.Medium, s.Palette.Warning
		}
		return o.Low, s.Palette.Success
	}
	line := s.Of(s.Direction(s.Horizontal), s.Gap(3))
	return card().Children(func() {
		kit.CardHead("shield-alert", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(len(now.Get())) }, s.Palette.TextMuted)
		})
		ui.Column().BaseStyle(s.Gap(3), s.Padding(12)).Style(filled).Children(func() {
			kit.Muted(o.Impact).Style(rem(0.65), bold)
			for impact := 5; impact >= 1; impact-- {
				ui.Box().BaseStyle(line).Style(filled).Children(func() {
					kit.Muted(fmt.Sprint(impact)).BaseStyle(s.Width(16)).Style(rem(0.65), kept, s.AlignSelf(s.Center))
					for likelihood := 1; likelihood <= 5; likelihood++ {
						_, ink := level(likelihood * impact)
						riskCell(func() (here []Risk) {
							for _, risk := range now.Get() {
								if risk.Likelihood == likelihood && risk.Impact == impact {
									here = append(here, risk)
								}
							}
							return here
						}, ink, 0.06+0.012*float32(likelihood*impact))
					}
				})
			}
			ui.Box().BaseStyle(line).Style(filled).Children(func() {
				ui.Box().BaseStyle(s.Width(16)).Style(kept)
				for likelihood := 1; likelihood <= 5; likelihood++ {
					ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.Center)).Style(flexible, s.Basis(0)).Children(func() {
						kit.Muted(fmt.Sprint(likelihood)).Style(rem(0.65))
					})
				}
			})
			ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.End)).Style(filled).Children(func() {
				kit.Muted(o.Likelihood).Style(rem(0.65), bold)
			})
		})
		ranked := func() []Risk {
			all := slices.Clone(now.Get())
			slices.SortStableFunc(all, func(a, b Risk) int { return cmp.Compare(b.Likelihood*b.Impact, a.Likelihood*a.Impact) })
			return all
		}
		ui.Column().BaseStyle(s.Padding(4, 8, 8, 8)).Style(filled, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			arrive := kit.Stagger()
			rows(ranked, id, func(_ string, risk func() Risk) {
				name := func() string { name, _ := level(risk().Likelihood * risk().Impact); return name }
				ink := func() s.Color { _, ink := level(risk().Likelihood * risk().Impact); return ink }
				arrive(ui.Box().BaseStyle(across, s.Gap(8), s.Padding(6, 4)).Style(filled)).Children(func() {
					ui.Box().BaseStyle(s.Size(8)).Style(kept, s.Radius(999), s.Background(ink))
					ui.Text(func() string { return risk().Title }).Style(rem(0.8), restLine)
					kit.Muted(func() string { return fmt.Sprintf("%d×%d", risk().Likelihood, risk().Impact) }).Style(rem(0.7), kept)
					kit.Chip(name, ink)
				})
			})
		})
	})
}

// riskCell names two of its risks and counts the rest.
func riskCell(here func() []Risk, ink s.Color, tint float32) {
	ui.Column().BaseStyle(cellBase).Style(flexible, s.Basis(0), s.Radius(kit.Space(1)), s.Background(ink.Alpha(tint))).Children(func() {
		rows(func() []Risk { all := here(); return all[:min(len(all), 2)] }, func(risk Risk) string { return risk.ID },
			func(_ string, risk func() Risk) {
				kit.Arrive(ui.Text(func() string { return risk().Title }).BaseStyle(s.Padding(1, 4)).Style(rem(0.6), bold, s.MinWidth(0),
					s.SingleLine(true), s.Radius(999), s.Background(s.Palette.Background), s.TextColor(ink), s.BorderWidth(1),
					s.BorderColor(ink.Alpha(0.4))), kit.From{Scale: 0.7, Fade: 1}, 0)
			})
		ui.Show(func() bool { return len(here()) > 2 }, func() {
			kit.Muted(func() string { return fmt.Sprintf("+%d", len(here())-2) }).Style(rem(0.6), bold)
		})
	})
}
