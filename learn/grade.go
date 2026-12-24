package learn

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GradeOptions word the badge; Letters run A to F.
type GradeOptions struct {
	Label, Score string
	Letters      [5]string
}

// gradeBand is a score's letter, 0 for A.
func gradeBand(score float64) int {
	for i, floor := range []float64{90, 80, 70, 60} {
		if score >= floor {
			return i
		}
	}
	return 4
}

// Grade shows a letter grade for a 0–100 score.
func Grade[V ui.FloatValue](score V, o GradeOptions) ui.Element {
	read := num(score)
	now := ui.NewMemo(func() float64 {
		v := read()
		if !(v >= 0 && v <= 100) {
			panic(fmt.Sprintf("learn: Grade %q needs a score of 0 to 100, got %v", o.Label, v))
		}
		return v
	})
	now.Peek()
	def(&o.Score, "%s%%")
	for i, l := range [...]string{"A", "B", "C", "D", "F"} {
		def(&o.Letters[i], l)
	}
	inks := [...]func() s.Color{always(s.Palette.Success), always(s.Palette.Accent), always(s.Palette.Warning),
		blend(s.Palette.Warning, s.Palette.Danger, 0.5), always(s.Palette.Danger)}
	band := func() int { return gradeBand(now.Get()) }
	root := ui.Box().BaseStyle(across, s.Gap(12)).Role(ui.RoleStatus).Label(func() string { return o.Letters[band()] })
	return root.Children(func() {
		ui.DynamicOn(band, func(at int) {
			ink := inks[at]
			badge := ui.Box().BaseStyle(centered, s.Size(64)).Style(kept, s.Radius(kit.Radius(1.5)), s.Background(faint(ink, 0.14)),
				s.BorderWidth(kit.Space(0.5)), s.BorderColor(faint(ink, 0.5)), s.TextColor(ink))
			kit.Arrive(badge, kit.From{Scale: 0.5, Fade: 1}, 0).Children(func() {
				ui.Text(o.Letters[at]).BaseStyle(s.MaxWidth(56)).Style(rem(1.9), bold, s.SingleLine(true))
			})
		})
		ui.Column().BaseStyle(s.Gap(2)).Style(s.MinWidth(0)).Children(func() {
			kit.Numeric(func() string { return fmt.Sprintf(o.Score, fmt.Sprint(math.Floor(now.Get()*10)/10)) }).
				Style(rem(1.1), bold, kept)
			if o.Label != "" {
				kit.Muted(o.Label).BaseStyle(s.MaxWidth(200)).Style(rem(0.74), s.SingleLine(true))
			}
		})
	})
}
