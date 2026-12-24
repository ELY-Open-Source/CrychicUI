package game

import (
	"fmt"
	"math"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatPointsOptions word the panel; Raise and Lower take names.
type StatPointsOptions struct{ Title, Points, Raise, Lower string }

// StatPoints spends points, never below start values; cue Tick.
func StatPoints(stats *ui.Signal[[]Stat], points *ui.Signal[int], o StatPointsOptions) ui.Element {
	def(&o.Title, "Attributes")
	bad := fmt.Sprintf("game: StatPoints %q needs stats and points of at least 0", o.Title)
	if stats == nil || points == nil {
		panic(bad)
	}
	id := func(k Stat) string { return k.ID }
	now := checked(stats.Get, id, fmt.Sprintf("game: StatPoints %q", o.Title), func(all []Stat) {
		if len(all) == 0 || points.Get() < 0 {
			panic(bad)
		}
		for _, k := range all {
			if k.Value < 0 {
				panic(fmt.Sprintf("game: StatPoints %q value %d is negative", k.Name, k.Value))
			}
		}
		unique("StatPoints", names(all, func(k Stat) string { return k.Name }))
	})
	def(&o.Points, "%d points")
	def(&o.Raise, "Raise %s")
	def(&o.Lower, "Lower %s")
	top := func() int {
		n := 1
		for _, k := range now.Get() {
			n = max(n, k.Value)
		}
		return n
	}
	root := card().Role(ui.RoleGroup).Label(o.Title)
	spend := func(id string, delta int) {
		all := slices.Clone(stats.Peek())
		i := slices.IndexFunc(all, func(k Stat) bool { return k.ID == id })
		all[i].Value += delta
		stats.Set(all)
		points.Set(points.Peek() - delta)
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("StatPoints", "spent", "stat", i, "delta", delta, "left", points.Peek())
	}
	// base keeps each stat's first value, also once it left.
	base := map[string]int{}
	return root.Children(func() {
		kit.CardHead("swords", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Points, points.Get()) },
				either(func() bool { return points.Get() > 0 }, s.Palette.Warning, s.Palette.TextMuted))
		})
		ui.Column().BaseStyle(s.Gap(4), s.Padding(8, 12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, id, func(id string, _ func() int, stat func() Stat) {
				floor, ok := base[id]
				if !ok {
					floor = ui.Untrack(stat).Value
					base[id] = floor
				}
				name := func() string { return stat().Name }
				raised := func() bool { return stat().Value > floor }
				refund := func() bool { return raised() && points.Get() < math.MaxInt }
				can := func() bool { return points.Get() > 0 && stat().Value < math.MaxInt }
				arrive(ui.Box().BaseStyle(across, s.Gap(10), s.Padding(4, 0)).Style(filled)).Children(func() {
					ui.Text(name).BaseStyle(s.Width(88)).Style(rem(0.82), bold, kept, s.SingleLine(true))
					ui.Box().Style(flexible).Children(func() {
						meter(name, func() float64 { return float64(stat().Value) / float64(top()) },
							ui.AnimateColorTo(either(raised, s.Palette.Warning, s.Palette.Accent), ui.Snappy), 1.5)
					})
					statStep("minus", func() string { return fmt.Sprintf(o.Lower, name()) }, refund, func() { spend(id, -1) })
					kit.Numeric(func() string { return fmt.Sprint(stat().Value) }).BaseStyle(s.Width(32)).
						Style(rem(0.95), bold, kept, eased, s.TextAlign(s.Center), s.TextColor(either(raised, s.Palette.Warning, s.Palette.Text)))
					statStep("plus", func() string { return fmt.Sprintf(o.Raise, name()) }, can, func() { spend(id, 1) })
				})
			})
		})
	})
}

// statStep is a round button that runs fn while on.
func statStep(mark string, label func() string, on func() bool, fn func()) {
	b := kit.Press(ui.ButtonBase().BaseStyle(centered, s.Size(28)).Style(quietLook)).
		Label(label).Disabled(func() bool { return !on() })
	b.OnClick(func() {
		if ui.Untrack(on) {
			fn()
		}
	}).Children(func() { glyph(mark, 14) })
}
