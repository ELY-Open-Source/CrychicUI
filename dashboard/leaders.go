package dashboard

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Leader is one performer; Detail is a team or role.
type Leader struct {
	ID, Name, Detail string
	Score            int
}

// LeadersOptions word the card.
type LeadersOptions struct{ Title string }

var leaderBase = s.Of(across, s.Gap(12), s.Padding(6, 8))

// Leaders ranks performers by score; the top three wear medals.
func Leaders[V ui.ListValue[Leader]](people V, o LeadersOptions) ui.Element {
	def(&o.Title, "Leaderboard")
	list := listed(items[Leader](people), func(p Leader) string { return p.ID }, fmt.Sprintf("dashboard: Leaders %q", o.Title), func(all []Leader) {
		if len(all) == 0 {
			panic("dashboard: Leaders needs people")
		}
		for i, p := range all {
			if p.Score < 0 || i > 0 && p.Score > all[i-1].Score {
				panic(fmt.Sprintf("dashboard: Leaders %q needs a score of zero or more, sorted high to low", p.Name))
			}
		}
		unique("Leaders", column(all, func(p Leader) string { return p.Name }))
	})
	number := numbers()
	return card().Children(func() {
		kit.CardHead("trophy", o.Title, nil)
		stack(s.Gap(2), s.Padding(8)).Children(func() {
			arrive := kit.Stagger()
			list.each(func(_ string, person func() Leader, place func() int) {
				name := func() string { return person().Name }
				row := ui.Box().BaseStyle(leaderBase).Style(filled, s.Radius(kit.Radius(1)), lit)
				arrive(row).Children(func() {
					medal(place)
					display.Avatar(name, nil)
					ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
						line().Children(func() {
							ui.Text(name).Style(rem(0.85), bold, restLine)
							kit.Numeric(func() string { return number(person().Score) }).Style(rem(0.85), bold, kept)
						})
						kit.Muted(func() string { return person().Detail }).Style(rem(0.75), fullLine).
							Hidden(func() bool { return person().Detail == "" })
						progress(name, func() float64 {
							return min(1, float64(person().Score)/float64(max(1, list.all.Get()[0].Score)))
						}, ui.NewAnimatedColor(s.Palette.Accent, ui.Snappy))
					})
				})
			})
		})
	})
}

// medal is a rank; the top three get discs.
func medal(place func() int) {
	c := ui.Current()
	ink := func() s.Color {
		switch place() {
		case 0:
			return s.Palette.Warning
		case 2:
			return mixed(c.Theme(), s.Palette.Warning, s.Palette.Danger, 0.45)
		}
		return s.Palette.TextMuted
	}
	back := func() s.Color {
		if place() > 2 {
			return s.Transparent
		}
		return ink().Alpha(0.18)
	}
	ui.Box().BaseStyle(middle, s.Size(24)).Style(kept, pill, s.Background(back)).Children(func() {
		kit.Numeric(func() string { return strconv.Itoa(place() + 1) }).Style(rem(0.75), bold, kept, s.TextColor(ink))
	})
}
