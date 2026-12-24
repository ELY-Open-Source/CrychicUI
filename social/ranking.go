package social

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RankedUser is one weekly leaderboard row.
type RankedUser struct {
	User  User
	Score int
}

// RankingOptions word the card; Score formats the grouped score.
type RankingOptions struct{ Title, Score string }

func rankedID(r RankedUser) string { return r.User.ID }

// Ranking shows a weekly leaderboard.
func Ranking[V ui.ListValue[RankedUser]](users V, o RankingOptions) ui.Element {
	all := listed(users, rankedID, "social: Ranking needs users", func(all []RankedUser) {
		for i, row := range all {
			validUser("Ranking", row.User)
			if row.Score < 0 || i > 0 && row.Score > all[i-1].Score {
				panic(fmt.Sprintf("social: Ranking %q needs a score of at most the row above, not negative", row.User.Name))
			}
		}
		unique("Ranking", column(all, rankedID))
	})
	def(&o.Title, "This week")
	def(&o.Score, "%s pts")
	c, number := ui.Current(), numbers()
	medal := func(i int) s.Color {
		switch i {
		case 0:
			return s.Palette.Warning
		case 2:
			t := c.Theme()
			return t.Resolve(t.Warning).Mix(t.Resolve(t.Danger), 0.45)
		}
		return s.Palette.TextMuted
	}
	top := ui.NewMemo(func() int {
		l := all.Get()
		if len(l.ids) == 0 {
			return 1
		}
		return max(l.at[l.ids[0]].item.Score, 1)
	})
	return card().Role(ui.RoleList).Children(func() {
		kit.CardHead("trophy", o.Title, nil)
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			arrive := kit.Stagger()
			each(all, func(_ string, at func() spot[RankedUser]) {
				first := func() bool { return at().index == 0 }
				who := func() User { return at().item.User }
				line := ui.Box().BaseStyle(rowBase, s.Padding(6, 8)).
					Style(filled, s.Radius(kit.Radius(1)), s.When(first, s.Background(s.Palette.Warning.Alpha(0.08))))
				arrive(line).Children(func() {
					ink := func() s.Color { return medal(at().index) }
					ui.Box().BaseStyle(centered, s.Size(24)).Style(kept, round, s.TextColor(ink), s.Background(func() s.Color {
						if at().index > 2 {
							return ink().Alpha(0)
						}
						return ink().Alpha(0.18)
					})).Children(func() {
						ui.Text(func() string { return fmt.Sprint(at().index + 1) }).Style(size(0.75), bold, kept)
					})
					avatar(who, 9)
					ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
						ui.Text(func() string { return who().Name }).Style(size(0.85), bold, fullLine)
						rankBar(first, func() float32 { return float32(at().item.Score) / float32(top.Get()) })
					})
					kit.Numeric(func() string { return fmt.Sprintf(o.Score, number(at().item.Score)) }).Style(size(0.8), bold, kept)
				})
			})
		})
	})
}

// rankBar grows to share, the first one gold.
func rankBar(first func() bool, share func() float32) {
	grow := ui.Keyframes([]ui.Keyframe{{}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	part, gold := ui.AnimateTo(share, ui.Smooth), ui.NewMemo(first)
	bar := ui.Box().BaseStyle(s.Height(4)).Style(filled, round, s.Background(s.Palette.SurfaceHover))
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		ink := s.Palette.Accent
		if gold.Peek() {
			ink = s.Palette.Warning
		}
		r.W *= grow.Peek() * part.Peek()
		p.Fill(r, ink, 999)
	}))
	repaint(bar, grow.Get, part.Get, func() float32 { return unit(gold.Get()) })
}
