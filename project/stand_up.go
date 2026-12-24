package project

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StandUpPerson is one stand-up report; Blockers is optional.
type StandUpPerson struct {
	ID, Name, Yesterday, Today, Blockers string
}

// StandUpOptions word the sections and status chips.
type StandUpOptions struct{ Yesterday, Today, Blockers, None, Blocked, OnTrack string }

// StandUp shows yesterday, today, and blockers per person.
func StandUp[V ui.ListValue[StandUpPerson]](team V, o StandUpOptions) ui.Element {
	const bad = "project: StandUp needs people"
	read := kit.List[StandUpPerson](team)
	if read == nil {
		panic(bad)
	}
	id := func(p StandUpPerson) string { return p.ID }
	now := ui.NewMemoFunc(func() []StandUpPerson {
		all := read()
		if len(all) == 0 {
			panic(bad)
		}
		names := make([]string, len(all))
		for i, p := range all {
			if p.Yesterday == "" || p.Today == "" {
				panic(fmt.Sprintf("project: StandUp report for %q needs yesterday and today", p.Name))
			}
			names[i] = p.Name
		}
		unique("StandUp", names)
		kit.Unique(all, id, "project: StandUp")
		return all
	}, nil)
	def(&o.Yesterday, "Yesterday")
	def(&o.Today, "Today")
	def(&o.Blockers, "Blockers")
	def(&o.None, "No blockers")
	def(&o.Blocked, "Blocked")
	def(&o.OnTrack, "On track")
	return ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleGroup).Children(func() {
		arrive := kit.Stagger()
		rows(now.Get, id, func(_ string, person func() StandUpPerson) {
			name, blocked := func() string { return person().Name }, func() bool { return person().Blockers != "" }
			arrive(kit.Card().BaseStyle(s.Gap(10), s.Padding(12)).Style(filled)).Children(func() {
				ui.Box().BaseStyle(across, s.Gap(10)).Style(filled).Children(func() {
					face(name, 8, 0.65)
					ui.Text(name).Style(rem(0.85), bold, restLine)
					kit.Chip(func() string {
						if blocked() {
							return o.Blocked
						}
						return o.OnTrack
					}, func() s.Color {
						if blocked() {
							return s.Palette.Danger
						}
						return s.Palette.Success
					})
				})
				reportLine("history", o.Yesterday, func() string { return person().Yesterday }, s.Palette.TextMuted)
				reportLine("calendar-check", o.Today, func() string { return person().Today }, s.Palette.Accent)
				ui.Show(blocked, func() {
					reportLine("octagon-alert", o.Blockers, func() string { return person().Blockers }, s.Palette.Danger).
						Style(s.Background(s.Palette.Danger.Alpha(0.08)))
				}, func() {
					ui.Box().BaseStyle(across, s.Gap(8), s.Padding(0, 8)).Style(s.TextColor(s.Palette.Success)).Children(func() {
						glyph("circle-check", 14)
						ui.Text(o.None).Style(rem(0.75), kept)
					})
				})
			})
		})
	})
}

// reportLine is a marked section of a report.
func reportLine(mark, label string, text func() string, ink s.Color) ui.Element {
	return ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8), s.Padding(6, 8)).
		Style(filled, s.Radius(kit.Radius(1))).Children(func() {
		glyph(mark, 14).Style(s.TextColor(ink))
		ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
			kit.Muted(label).Style(rem(0.65), bold)
			ui.Text(text).Style(rem(0.8), filled)
		})
	})
}
