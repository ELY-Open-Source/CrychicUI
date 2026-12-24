package learn

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StudyDay is one day's study minutes.
type StudyDay struct {
	ID, Label string
	Minutes   int
	Today     bool
}

// StudyStreakOptions word the week; Goal is daily minutes.
type StudyStreakOptions struct {
	Title, Streak, Week, Minutes string
	Goal                         int
}

// checkDays panics on days no week can show.
func checkDays(title string, all []StudyDay) {
	total, today := 0, 0
	for _, d := range all {
		if d.Minutes < 0 || d.Minutes > math.MaxInt-total {
			panic(fmt.Sprintf("learn: StudyStreak day %q has %d minutes", d.Label, d.Minutes))
		}
		total += d.Minutes
		if d.Today {
			today++
		}
	}
	unique("StudyStreak", column(all, func(d StudyDay) string { return d.Label }))
	if today > 1 {
		panic(fmt.Sprintf("learn: StudyStreak %q has %d days marked today", title, today))
	}
}

// StudyStreak shows a week of study days against a goal.
func StudyStreak[D ui.ListValue[StudyDay], N ui.FloatValue](days D, streak N, o StudyStreakOptions) ui.Element {
	def(&o.Title, "Study streak")
	bad := fmt.Sprintf("learn: StudyStreak %q needs 1 to 7 days, a streak and a goal of at least 0", o.Title)
	read, count := kit.List[StudyDay](days), whole(streak)
	if read == nil || o.Goal < 0 {
		panic(bad)
	}
	week := listed(fmt.Sprintf("learn: StudyStreak %q", o.Title), read, func(d StudyDay) string { return d.ID }, func(all []StudyDay) {
		if len(all) == 0 || len(all) > 7 {
			panic(bad)
		}
		checkDays(o.Title, all)
	})
	def(&o.Streak, "%d-day streak")
	def(&o.Week, "%s this week")
	def(&o.Minutes, "%d min")
	if o.Goal == 0 {
		o.Goal = 20
	}
	return card(stackBase).Role(ui.RoleGroup).Label(o.Title).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(12)).Style(filled).Children(func() {
			kit.Arrive(tile("flame", s.Palette.Warning, 11), kit.From{Scale: 0.5, Fade: 1}, 0)
			ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
				kit.Muted(o.Title).Style(rem(0.72), fullLine)
				kit.Numeric(func() string {
					n := count()
					if n < 0 {
						panic(bad)
					}
					return fmt.Sprintf(o.Streak, n)
				}).Style(rem(1.1), bold, fullLine)
			})
			kit.Chip(func() string {
				total := 0
				for _, d := range week.all.Get() {
					total += d.Minutes
				}
				return fmt.Sprintf(o.Week, fmt.Sprintf(o.Minutes, total))
			}, s.Palette.Accent)
		})
		ui.Row().Style(filled, s.Gap(kit.Space(1)), s.Justify(s.SpaceBetween)).Children(func() {
			arrive := kit.Stagger()
			week.each(func(_ string, day func() StudyDay, at func() int) {
				col := ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center), s.Padding(6, 0)).Style(flexible, s.Basis(0), s.Radius(kit.Radius(1)),
					s.When(func() bool { return day().Today }, s.Background(s.Palette.Accent.Alpha(0.08))))
				arrive(col).Children(func() { studyDay(day, o, time.Duration(ui.Untrack(at))*60*time.Millisecond) })
			})
		})
	})
}

// studyDay is a day's name, goal ring and minutes.
func studyDay(day func() StudyDay, o StudyStreakOptions, delay time.Duration) {
	label := func() string { return day().Label }
	minutes := func() string { return fmt.Sprintf(o.Minutes, day().Minutes) }
	share := ui.NewMemo(func() float64 { return min(1, float64(day().Minutes)/float64(o.Goal)) })
	met := func() bool { return day().Minutes >= o.Goal }
	ui.Text(label).Style(rem(0.66), bold, fullLine, middle,
		s.TextColor(either(func() bool { return day().Today }, s.Palette.Accent, s.Palette.TextMuted)))
	ringed := disc(8).Style(s.TextColor(s.Palette.Warning)).Role(ui.RoleMeter).Label(label).Range(0, 1, share).Value(minutes)
	grow := drawIn(500*time.Millisecond, delay)
	repaint(ringed, func() { grow.Get(); share.Get() })
	ringed.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		if share.Peek() >= 1 {
			p.FillPath(ring(r.X+r.W/2, r.Y+r.H/2, r.W/2), s.Palette.Warning.Alpha(0.2*grow.Peek()))
		}
		arc(p, r, 0.75/8, grow.Peek()*float32(share.Peek()), s.Palette.Warning)
	}))
	ringed.Children(func() { ui.Show(met, func() { glyph("flame", 16) }) })
	kit.Muted(minutes).Style(rem(0.6), fullLine, middle)
}
