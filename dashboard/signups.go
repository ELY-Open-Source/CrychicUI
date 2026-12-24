package dashboard

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SignupDay is one day's signup count.
type SignupDay struct {
	ID, Label string
	Count     int
}

// SignupsOptions word the card; Total takes the sum.
type SignupsOptions struct{ Title, Total string }

var (
	signupsBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(6), s.Height(104))
	namesBase   = s.Of(across, s.Gap(6))
)

// Signups charts signups by day; hover shows a count.
func Signups[V ui.ListValue[SignupDay]](days V, o SignupsOptions) ui.Element {
	def(&o.Title, "Signups")
	def(&o.Total, "%s total")
	list := listed(items[SignupDay](days), func(d SignupDay) string { return d.ID }, fmt.Sprintf("dashboard: Signups %q", o.Title), func(all []SignupDay) {
		if len(all) == 0 || len(all) > 14 {
			panic("dashboard: Signups needs 1–14 days")
		}
		total := 0
		for _, d := range all {
			if d.Label == "" || d.Count < 0 || total > math.MaxInt-d.Count {
				panic(fmt.Sprintf("dashboard: Signups day %q needs a label and a count that sums", d.Label))
			}
			total += d.Count
		}
	})
	sums := ui.NewMemo(func() (v struct{ peak, total int }) {
		v.peak = 1
		for _, d := range list.all.Get() {
			v.peak = max(v.peak, d.Count)
			v.total += d.Count
		}
		return v
	})
	over := ui.NewSignal(picked[string]{})
	shown := ui.NewMemo(func() SignupDay {
		if i := list.at(over.Get().key); over.Get().on && i >= 0 {
			return list.all.Get()[i]
		}
		return list.all.Get()[list.last()]
	})
	number := numbers()
	return card().Children(func() {
		kit.CardHead("user-plus", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Total, number(sums.Get().total)) }, s.Palette.Accent)
		})
		stack(s.Gap(4), s.Padding(12)).Children(func() {
			rise := drawIn(700 * time.Millisecond)
			ui.Box().BaseStyle(signupsBase).Style(filled).Role(ui.RoleImage).Label(o.Title).Children(func() {
				list.each(func(id string, day func() SignupDay, _ func() int) {
					bar(over, id, 26, func() float64 { return float64(day().Count) / float64(sums.Get().peak) }, func(on bool) s.Color {
						if on {
							return s.Palette.Accent
						}
						return s.Palette.Accent.Alpha(0.45)
					}, rise)
				})
			})
			ui.Box().BaseStyle(namesBase).Style(filled).Children(func() {
				list.each(func(_ string, day func() SignupDay, _ func() int) {
					kit.Muted(func() string { return day().Label }).Style(rem(0.65), share, s.TextAlign(s.Center), s.SingleLine(true))
				})
			})
			ui.Box().BaseStyle(readBase).Style(filled).Children(func() {
				kit.Numeric(func() string { return number(shown.Get().Count) }).Style(rem(1.3), bold, kept)
				kit.Muted(func() string { return shown.Get().Label }).ContentTransition(ui.ContentTransition{}).Style(rem(0.8), restLine)
			})
		})
	})
}
