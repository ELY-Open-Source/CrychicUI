package game

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Reward is one day's prize.
type Reward struct{ ID, Icon, Amount string }

// DailyRewardOptions word the calendar; Day takes a number.
type DailyRewardOptions struct{ Title, Day, Claim, Done, Streak string }

// DailyReward shows days of rewards; claiming today's plays Success.
func DailyReward[L ui.ListValue[Reward]](rewards L, claimed *ui.Signal[int], o DailyRewardOptions) ui.Element {
	def(&o.Title, "Daily rewards")
	bad := fmt.Sprintf("game: DailyReward %q needs rewards and 0 <= claimed <= days", o.Title)
	read, id := kit.List[Reward](rewards), func(r Reward) string { return r.ID }
	if claimed == nil || read == nil {
		panic(bad)
	}
	now := checked(read, id, fmt.Sprintf("game: DailyReward %q", o.Title), func(all []Reward) {
		if n := claimed.Get(); len(all) == 0 || n < 0 || n > len(all) {
			panic(bad)
		}
		for i, r := range all {
			if r.Icon == "" || r.Amount == "" {
				panic(fmt.Sprintf("game: DailyReward %q day %d needs an icon and amount", o.Title, i+1))
			}
		}
	})
	def(&o.Day, "Day %d")
	def(&o.Claim, "Claim")
	def(&o.Done, "All claimed")
	def(&o.Streak, "%d-day streak")
	root := card().Role(ui.RoleGroup).Label(o.Title)
	return root.Children(func() {
		kit.CardHead("gift", o.Title, func() {
			ui.Show(func() bool { return claimed.Get() > 0 }, func() {
				kit.Chip(func() string { return fmt.Sprintf(o.Streak, claimed.Get()) }, s.Palette.Warning)
			})
		})
		ui.Column().BaseStyle(s.Gap(12), s.Padding(12)).Style(filled).Children(func() {
			grid := ui.Box().BaseStyle(s.Gap(6)).Style(filled, s.Columns(func() s.TrackList { return s.Repeat(max(1, min(7, len(now.Get()))), s.Fr(1)) }))
			grid.Children(func() {
				arrive := kit.Stagger()
				rows(now.Get, id, func(_ string, at func() int, reward func() Reward) {
					arrive(rewardDay(reward, func() string { return fmt.Sprintf(o.Day, at()+1) }, func() int { return at() - claimed.Get() }))
				})
			})
			all := func() bool { return claimed.Get() == len(now.Get()) }
			label := either(all, o.Done, o.Claim)
			b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Justify(s.Center), s.Gap(6), s.Padding(8)).
				Style(filled, s.Radius(kit.Radius(1)), s.TextColor(s.Palette.Background),
					fill(always(s.Palette.Warning), blend(s.Palette.Warning, s.Palette.Text, 0.15)))).Label(label).Disabled(all)
			b.OnClick(func() {
				if claimed.Peek() >= len(now.Peek()) {
					return
				}
				claimed.Set(claimed.Peek() + 1)
				root.SetChanged()
				sound.Play(sound.Success)
				kit.Log("DailyReward", "claimed", "day", claimed.Peek())
			})
			b.Children(func() {
				glyph("gift", 16)
				ui.Text(label).Style(rem(0.85), bold, kept)
			})
		})
	})
}

// rewardDay is a day's cell; ahead counts days from today.
func rewardDay(reward func() Reward, day func() string, ahead func() int) ui.Element {
	got, today := func() bool { return ahead() < 0 }, func() bool { return ahead() == 0 }
	center := s.Of(fullLine, s.TextAlign(s.Center))
	cell := ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center), s.Padding(8, 4)).Style(s.MinWidth(0), eased, s.Radius(kit.Radius(1)),
		s.BorderWidth(1), s.BorderColor(either(today, s.Palette.Warning, s.Palette.Border.Alpha(0))),
		s.Background(func() s.Color {
			switch {
			case got():
				return s.Palette.Success.Alpha(0.1)
			case today():
				return s.Palette.Warning.Alpha(0.14)
			}
			return s.Palette.SurfaceHover.Alpha(0.6)
		}))
	return cell.Children(func() {
		kit.Muted(day).Style(rem(0.6), bold, center)
		ui.Box().Style(centered, s.Size(22)).Children(func() {
			ui.Show(got, func() {
				kit.Arrive(glyph("circle-check", 22).Style(inked(s.Palette.Success)), kit.From{Scale: 0.4, Fade: 1}, 0)
			}, func() {
				glyph(func() string { return reward().Icon }, 22).Style(s.TextColor(either(today, s.Palette.Warning, s.Palette.TextMuted)))
			})
		})
		ui.Text(func() string { return reward().Amount }).Style(rem(0.66), bold, center)
	})
}
