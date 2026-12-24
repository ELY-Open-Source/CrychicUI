package project

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MilestoneOptions word the milestone; Percent takes a whole percent.
type MilestoneOptions struct{ Date, Percent, Done string }

// Milestone shows a diamond with date and progress.
func Milestone[V ui.FloatValue](title, date string, value V, o MilestoneOptions) ui.Element {
	read := num(value)
	share := ui.NewMemo(func() float64 {
		v := read()
		if title == "" || date == "" || v < 0 || v > 1 || !finite(v) {
			panic(fmt.Sprintf("project: Milestone %q has invalid data", title))
		}
		return v
	})
	def(&o.Date, "Due %s")
	def(&o.Percent, "%d%%")
	def(&o.Done, "Reached")
	reached := func() bool { return share.Get() == 1 }
	ink := reachedInk(reached)
	return card(s.Gap(10), s.Padding(12)).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(12)).Style(filled).Children(func() {
			turnIn(ui.Box().BaseStyle(centered, s.Size(32)).Style(kept), 0.4, -90).Children(func() {
				ui.Box().BaseStyle(s.Size(22)).Style(s.Rotate(45), s.Radius(kit.Space(1)), eased, s.Background(ink))
			})
			ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
				ui.Text(title).Style(rem(0.9), bold, s.SingleLine(true), s.MinWidth(0))
				ui.Box().BaseStyle(across, s.Gap(6)).Style(muted).Children(func() {
					glyph("flag", 12)
					ui.Text(fmt.Sprintf(o.Date, date)).Style(rem(0.75), kept)
				})
			})
			ui.Show(reached, func() {
				kit.Arrive(kit.Chip(o.Done, s.Palette.Success), kit.From{Scale: 0.8, Fade: 1}, 0)
			}, func() {
				kit.Numeric(func() string { return fmt.Sprintf(o.Percent, int(math.Floor(share.Get()*100))) }).
					Style(rem(1), bold, s.TextColor(s.Palette.Accent))
			})
		})
		progress(title, share.Get, ink)
	})
}
