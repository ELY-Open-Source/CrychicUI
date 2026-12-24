package datetime

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FiscalYearOptions tune a FiscalYear.
type FiscalYearOptions struct {
	// Quarters name the four quarters.
	Quarters [4]string
}

// FiscalYear fills four quarter bars by the time elapsed.
func FiscalYear(label string, begins func() time.Time, o FiscalYearOptions) ui.Element {
	const bad = "datetime: FiscalYear needs a label and a start at a month's first midnight"
	if label == "" || begins == nil {
		panic(bad)
	}
	if o.Quarters == ([4]string{}) {
		o.Quarters = [4]string{"Q1", "Q2", "Q3", "Q4"}
	}
	from := ui.NewMemo(func() time.Time {
		at := begins()
		if at.IsZero() || !at.Equal(monthOf(at)) {
			panic(bad)
		}
		return at
	}).Get
	// Bars move once an hour, on the hour.
	now := timed(func(now time.Time) (time.Time, time.Time) {
		hour := now.Truncate(time.Hour)
		if !hour.Before(addMonths(from(), 12)) {
			return hour, time.Time{}
		}
		return hour, hour.Add(time.Hour)
	})
	root := ui.Column().BaseStyle(s.Gap(8)).Style(wide)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		ui.Text(label).Style(bold)
		ui.Row().BaseStyle(side, s.Gap(8)).Style(wide).Children(func() {
			for q, name := range o.Quarters {
				ui.Column().BaseStyle(s.Gap(4)).Style(s.Grow(1), s.Basis(0)).Children(func() {
					feedback.ProgressBar(name, func() float64 {
						lo, hi := addMonths(from(), 3*q), addMonths(from(), 3*q+3)
						return min(max(float64(now().Sub(lo))/float64(hi.Sub(lo)), 0), 1)
					})
					kit.Muted(name).Style(s.FontSize(kit.Rem(0.75)))
				})
			}
		})
	})
}
