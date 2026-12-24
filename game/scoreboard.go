package game

import (
	"fmt"
	"math"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Team is one side of a scoreboard.
type Team struct {
	Name  string
	Score int
}

// ScoreboardOptions word the board; Add takes a team name.
type ScoreboardOptions struct{ Period, Add, Point string }

// Scoreboard shows two scores that roll and bump; cue Pop.
func Scoreboard(teams *ui.Signal[[2]Team], o ScoreboardOptions) ui.Element {
	if teams == nil {
		panic("game: Scoreboard needs two teams")
	}
	now := ui.NewMemo(func() [2]Team {
		all := teams.Get()
		for _, tm := range all {
			if strings.TrimSpace(tm.Name) == "" || tm.Score < 0 {
				panic(fmt.Sprintf("game: Scoreboard team %q needs a name and a score of at least 0", tm.Name))
			}
		}
		if all[0].Name == all[1].Name {
			panic(fmt.Sprintf("game: Scoreboard has two teams named %q", all[0].Name))
		}
		return all
	})
	def(&o.Add, "Add a point to %s")
	def(&o.Point, "+1")
	root := card(across, s.Gap(8), s.Padding(20, 16)).Role(ui.RoleGroup)
	side := func(i int) {
		// A press ends as the teams swap sides.
		ui.DynamicOn(func() string { return now.Get()[i].Name }, func(name string) {
			size, bump := bounce(1.25)
			score := func() int { return now.Get()[i].Score }
			ui.Column().BaseStyle(s.Gap(8), s.Align(s.Center)).Style(flexible, s.Basis(0)).Children(func() {
				display.Avatar(name, nil)
				ui.Text(name).BaseStyle(s.MaxWidth(144)).Style(rem(0.85), bold, s.SingleLine(true))
				kit.Numeric(func() string { return fmt.Sprint(score()) }).Style(rem(2.6), bold, fullLine, eased, s.TextAlign(s.Center),
					s.TextColor(either(func() bool { return score() > now.Get()[1-i].Score }, s.Palette.Accent, s.Palette.Text)),
					ui.LivePose(ui.AnimatedPose{Scale: size}))
				b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Justify(s.Center), s.Padding(4, 14)).Style(quietLook)).
					Label(fmt.Sprintf(o.Add, name)).Disabled(func() bool { return score() == math.MaxInt })
				b.OnClick(func() {
					all := teams.Peek()
					if all[i].Score == math.MaxInt {
						return
					}
					all[i].Score++
					teams.Set(all)
					bump()
					root.SetChanged()
					sound.Play(sound.Pop)
					kit.Log("Scoreboard", "scored", "side", i, "score", all[i].Score)
				}).Children(func() { ui.Text(o.Point).Style(rem(0.8), bold, kept) })
			})
		})
	}
	return root.Children(func() {
		side(0)
		ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center)).Style(kept).Children(func() {
			ui.Box().BaseStyle(s.Size(16, 3)).Style(pill, s.Background(s.Palette.TextMuted))
			if o.Period != "" {
				kit.Chip(o.Period, s.Palette.Accent)
			}
		})
		side(1)
	})
}
