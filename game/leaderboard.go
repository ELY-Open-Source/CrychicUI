package game

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Player is one ranked player; Prev 0 means new.
type Player struct {
	ID, Name string
	Score    int64
	Prev     int
}

// LeaderboardOptions word the board.
type LeaderboardOptions struct{ Title, New string }

// Leaderboard ranks players by score with movement arrows.
func Leaderboard[L ui.ListValue[Player]](players L, o LeaderboardOptions) ui.Element {
	def(&o.Title, "Leaderboard")
	bad := fmt.Sprintf("game: Leaderboard %q needs players", o.Title)
	read, id := kit.List[Player](players), func(p Player) string { return p.ID }
	if read == nil {
		panic(bad)
	}
	now := checked(read, id, fmt.Sprintf("game: Leaderboard %q", o.Title), func(all []Player) {
		if len(all) == 0 {
			panic(bad)
		}
		for i, p := range all {
			if p.Prev < 0 || i > 0 && p.Score > all[i-1].Score {
				panic(fmt.Sprintf("game: Leaderboard %q needs scores high to low and a last rank of at least 0", p.Name))
			}
		}
		unique("Leaderboard", names(all, func(p Player) string { return p.Name }))
	})
	def(&o.New, "New")
	number := grouped()
	bronze := blend(s.Palette.Warning, s.Palette.Danger, 0.45)
	root := card().Role(ui.RoleList).Label(o.Title)
	return root.Children(func() {
		kit.CardHead("trophy", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(len(now.Get())) }, s.Palette.Accent)
		})
		ui.Column().BaseStyle(s.Gap(2), s.Padding(6)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, id, func(_ string, at func() int, player func() Player) {
				name := func() string { return player().Name }
				row := ui.Box().BaseStyle(across, s.Gap(12), s.Padding(8)).Style(rowLook, s.Radius(kit.Radius(1)),
					ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Position: true}))
				arrive(row).Children(func() {
					badge := ui.Box().BaseStyle(centered, s.Size(28)).Style(kept, pill, s.Dynamic(func() s.Attr {
						if at() > 2 {
							return s.Of()
						}
						ink := [...]s.Color{s.Palette.Warning, s.Palette.TextMuted, bronze()}[at()]
						return s.Of(s.Background(ink.Alpha(0.18)), s.TextColor(ink))
					}))
					badge.Children(func() { kit.Numeric(func() string { return fmt.Sprint(at() + 1) }).Style(rem(0.8), bold, kept) })
					display.Avatar(name, nil).Style(s.Size(kit.Space(8)))
					ui.Text(name).Style(rem(0.85), bold, restLine)
					move(func() int { return player().Prev }, func() int { return at() + 1 }, o.New)
					kit.Numeric(func() string { return number(player().Score) }).BaseStyle(s.MaxWidth(112)).
						Style(rem(0.85), bold, kept, s.SingleLine(true))
				})
			})
		})
	})
}

// move shows how far a player climbed or fell.
func move(prev, rank func() int, fresh string) {
	type step struct {
		fresh bool
		up    int
	}
	ui.Box().BaseStyle(across, s.Justify(s.End), s.Gap(2), s.Width(48)).Style(kept).Children(func() {
		ui.DynamicOn(func() step {
			if prev() == 0 {
				return step{fresh: true}
			}
			return step{up: prev() - rank()}
		}, func(v step) {
			mark, from, n, ink := "arrow-up", float32(8), v.up, s.Palette.Success
			switch {
			case v.fresh:
				kit.Arrive(kit.Chip(fresh, s.Palette.Accent), popping, 0)
				return
			case v.up == 0:
				ui.Box().BaseStyle(s.Size(10, 2)).Style(pill, s.Background(s.Palette.TextMuted))
				return
			case v.up < 0:
				mark, from, n, ink = "arrow-down", -8, -v.up, s.Palette.Danger
			}
			kit.Arrive(glyph(mark, 14).Style(inked(ink)), kit.From{Y: from, Fade: 1}, 0)
			ui.Text(fmt.Sprint(n)).Style(rem(0.72), bold, inked(ink), s.MinWidth(0), s.SingleLine(true))
		})
	})
}
