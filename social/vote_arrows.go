package social

import (
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VoteArrowsOptions are the vote labels.
type VoteArrowsOptions struct{ Up, Down string }

// VoteArrows changes scores; cue Tick.
func VoteArrows(score, vote *ui.Signal[int], o VoteArrowsOptions) ui.Element {
	const bad = "social: VoteArrows needs score and valid vote"
	if score == nil {
		panic(bad)
	}
	ballot(vote, bad)
	return arrows(score.Get, score.Set, vote, o)
}

// arrows votes on a score held anywhere.
func arrows(score func() int, set func(int), vote *ui.Signal[int], o VoteArrowsOptions) ui.Element {
	def(&o.Up, "Upvote")
	def(&o.Down, "Downvote")
	number, up, down := numbers(), is(vote, 1), is(vote, -1)
	root := ui.Column().BaseStyle(s.Gap(2), s.Align(s.Center), s.Padding(4)).Style(kept, round, s.AlignSelf(s.Start), recolor).Role(ui.RoleGroup)
	root.Style(s.Background(s.Palette.Surface), s.When(up, s.Background(s.Palette.Accent.Alpha(0.1))), s.When(down, s.Background(s.Palette.Danger.Alpha(0.1))))
	arrow := func(delta int, label, mark string, ink s.Color) {
		on := is(vote, delta)
		// cast is the score and vote a press leads to.
		cast := func() (value, next int, ok bool) {
			if next = delta; on() {
				next = 0
			}
			value, ok = votedScore(score(), vote.Get(), next)
			return value, next, ok
		}
		near := warm(on, ink)
		b := ui.ButtonBase().BaseStyle(centered, s.Size(32)).Label(label).Checked(on).Disabled(func() bool {
			_, _, ok := cast()
			return !ok
		})
		kit.Press(b.Style(kept, round, s.Background(ink.Alpha(0)), s.TextColor(hue(on, ink, s.Palette.TextMuted)),
			over(func() s.Attr { return s.Of(s.Background(ink.Alpha(0.14)), s.TextColor(near())) }))).Children(func() {
			ui.Show(on, func() { kit.Arrive(glyph(mark, 20), kit.From{Y: float32(delta) * spaces(2), Scale: 1.3}, 0) }, func() { glyph(mark, 20) })
		})
		kit.OnClick(b, sound.Tick, func() {
			value, next, _ := cast()
			set(value)
			vote.Set(next)
			kit.Log("VoteArrows", "voted", "vote", next, "score", value)
			root.SetChanged()
		})
	}
	return root.Children(func() {
		arrow(1, o.Up, "arrow-big-up", s.Palette.Accent)
		kit.Numeric(func() string { return number(score()) }).Style(size(0.9), bold, kept, recolor, s.TextColor(s.Palette.Text),
			s.When(up, accented), s.When(down, s.TextColor(s.Palette.Danger)))
		arrow(-1, o.Down, "arrow-big-down", s.Palette.Danger)
	})
}

func votedScore(score, current, next int) (int, bool) {
	value, ok := checkedAdd(score, -current)
	if !ok || next == 0 {
		return value, ok
	}
	return checkedAdd(value, next)
}

func checkedAdd(a, b int) (int, bool) {
	if b > 0 && a > math.MaxInt-b || b < 0 && a < math.MinInt-b {
		return a, false
	}
	return a + b, true
}
