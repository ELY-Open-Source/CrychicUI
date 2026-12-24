package dashboard

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UsersOptions word the card.
type UsersOptions struct{ Title string }

var (
	usersBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(4), s.Height(112))
	readBase  = s.Of(across, s.Gap(8), s.Padding(8, 0, 0, 0))
)

// reading is the point a chart reads out.
type reading struct{ value, label, change string }

// Users charts active users as bars; hover shows a day.
func Users[V ui.ListValue[Point]](points V, o UsersOptions) ui.Element {
	def(&o.Title, "Active users")
	type crowd struct {
		points []Point
		peak   float64
	}
	read := items[Point](points)
	now := ui.NewMemoFunc(func() crowd {
		v := crowd{points: read()}
		if len(v.points) < 2 || len(v.points) > 31 {
			panic("dashboard: Users needs 2–31 points")
		}
		for _, p := range v.points {
			if p.Label == "" || p.Value < 0 || !finite(p.Value) {
				panic(fmt.Sprintf("dashboard: Users point %q needs a label and a count of zero or more", p.Label))
			}
			v.peak = max(v.peak, p.Value)
		}
		if v.peak == 0 {
			v.peak = 1
		}
		return v
	}, nil)
	count := func() int { return len(now.Get().points) }
	over := ui.NewSignal(picked[int]{})
	number := numbers()
	shown := ui.NewMemo(func() reading {
		all, at := now.Get().points, count()-1
		if v := over.Get(); v.on && v.key < at {
			at = v.key
		}
		r := reading{value: number(all[at].Value), label: all[at].Label}
		if prev := all[max(at-1, 0)].Value; at > 0 && prev > 0 {
			change := 100 * ((all[at].Value - prev) / prev)
			if !finite(change) {
				panic("dashboard: Users change overflows")
			}
			r.change = fmt.Sprintf("%+.1f%%", change)
		}
		return r
	})
	return card().Children(func() {
		kit.CardHead("users", o.Title, nil)
		stack(tightBox).Children(func() {
			rise := drawIn(700 * time.Millisecond)
			ui.Box().BaseStyle(usersBase).Style(filled).Role(ui.RoleImage).Label(o.Title).Children(func() {
				places(count, func(i int) {
					bar(over, i, 28, func() float64 {
						if i >= count() {
							return 0
						}
						return now.Get().points[i].Value / now.Get().peak
					}, func(on bool) s.Color {
						if on || i == count()-1 {
							return s.Palette.Accent
						}
						return s.Palette.Accent.Alpha(0.35)
					}, rise)
				})
			})
			ends(func() string { return now.Get().points[0].Label }, func() string { return now.Get().points[count()-1].Label })
			ui.Box().BaseStyle(readBase).Style(filled, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
				kit.Numeric(func() string { return shown.Get().value }).Style(rem(1.5), bold, kept)
				kit.Muted(func() string { return shown.Get().label }).ContentTransition(ui.ContentTransition{}).Style(rem(0.8), restLine)
				deltaChip(func() string { return shown.Get().change })
			})
		})
	})
}
