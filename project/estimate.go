package project

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EstimateOptions word the picker; Unit takes the points.
type EstimateOptions struct {
	Points      []int
	Label, Unit string
}

// Estimate selects story point chips; cue Select.
func Estimate(points *ui.Signal[int], o EstimateOptions) ui.Element {
	const bad = "project: Estimate needs nonnegative points"
	if points == nil {
		panic(bad)
	}
	now := ui.NewMemo(func() int {
		n := points.Get()
		if n < 0 {
			panic(bad)
		}
		return n
	})
	if len(o.Points) == 0 {
		o.Points = []int{1, 2, 3, 5, 8, 13}
	}
	for i, value := range o.Points {
		if value <= 0 || slices.Contains(o.Points[:i], value) {
			panic(fmt.Sprintf("project: Estimate option %d is not positive or repeats", value))
		}
	}
	def(&o.Label, "Story points")
	def(&o.Unit, "%d pts")
	root := ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			glyph("gauge", 14).Style(muted)
			ui.Text(o.Label).Style(rem(0.8), bold, flexible)
			ui.Show(func() bool { return now.Get() > 0 }, func() {
				kit.Arrive(kit.Chip(func() string { return fmt.Sprintf(o.Unit, now.Get()) }, s.Palette.Accent), kit.From{Scale: 0.8, Fade: 1}, 0)
			})
		})
		ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(6)).Children(func() {
			arrive := kit.Stagger()
			for _, value := range o.Points {
				text := fmt.Sprint(value)
				b := kit.Press(ui.ButtonBase().BaseStyle(centered, s.Size(36)).Style(s.Radius(kit.Radius(1)),
					s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.TextColor(s.Palette.Text),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
					s.Checked(s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))).
					Label(text).Checked(func() bool { return now.Get() == value }).OnClick(func() {
					if points.Peek() == value {
						return
					}
					points.Set(value)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Estimate", "selected", "points", value)
				})
				arrive(b).Children(func() { kit.Numeric(text).Style(rem(0.85), bold) })
			}
		})
	})
}
