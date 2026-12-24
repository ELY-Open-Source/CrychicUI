package learn

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Course is a course with lessons done of total.
type Course struct {
	Title, Author, Level string
	Lessons, Done        int
	Minutes              int
	Cover                ui.ImageSource
}

// CourseCardOptions word the card; Lessons and Time take counts.
type CourseCardOptions struct{ Lessons, Lesson, Time, Short, Progress, Complete string }

var (
	bandLook = s.Of(filled, s.Overflow(s.Clip), s.Background(s.Palette.Accent.Alpha(0.16)))
	fullBox  = s.Of(filled, s.Height(s.Fill))
)

// CourseCard shows a course with its cover and progress.
func CourseCard(course func() Course, o CourseCardOptions) ui.Element {
	now := ui.NewMemoFunc(func() (k Course) {
		if course != nil {
			k = course()
		}
		if blank(k.Title) || blank(k.Author) || k.Lessons < 1 || k.Done < 0 || k.Done > k.Lessons || k.Minutes < 0 {
			panic(fmt.Sprintf("learn: CourseCard %q needs an author, lessons and 0 <= done <= lessons", k.Title))
		}
		return k
	}, nil)
	now.Peek()
	def(&o.Lessons, "%d lessons")
	def(&o.Lesson, "1 lesson")
	def(&o.Time, "%dh %02dm")
	def(&o.Short, "%d min")
	def(&o.Progress, "%d%% complete")
	def(&o.Complete, "Completed")
	done := func() bool { return now.Get().Done == now.Get().Lessons }
	title := func() string { return now.Get().Title }
	return card().Style(s.Overflow(s.Clip)).Children(func() {
		courseBand(now)
		ui.Column().BaseStyle(s.Gap(8), s.Padding(14)).Style(filled).Children(func() {
			ui.Text(title).Style(rem(0.95), bold, filled)
			ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
				author := func() string { return now.Get().Author }
				display.Avatar(author, nil).Style(s.Size(kit.Space(6)))
				ui.Text(author).Style(rem(0.76), bold, s.MinWidth(0), s.SingleLine(true))
			})
			ui.Box().BaseStyle(across, s.Gap(8)).Style(filled, muted).Children(func() {
				glyph("book-open", 14)
				ui.Text(func() string {
					if n := now.Get().Lessons; n != 1 {
						return fmt.Sprintf(o.Lessons, n)
					}
					return o.Lesson
				}).Style(rem(0.72), kept)
				ui.Box().BaseStyle(s.Size(3)).Style(kept, round, s.Background(s.Palette.TextMuted))
				glyph("clock", 14)
				ui.Text(func() string {
					if m := now.Get().Minutes; m >= 60 {
						return fmt.Sprintf(o.Time, m/60, m%60)
					}
					return fmt.Sprintf(o.Short, now.Get().Minutes)
				}).Style(rem(0.72), s.MinWidth(0), s.SingleLine(true))
			})
			meter(title, func() float64 { return float64(now.Get().Done) / float64(now.Get().Lessons) },
				either(done, s.Palette.Success, s.Palette.Accent))
			ui.Box().BaseStyle(across).Style(filled).Children(func() {
				ui.Show(done, func() {
					ui.Box().BaseStyle(across, s.Gap(4)).Style(s.TextColor(s.Palette.Success)).Children(func() {
						glyph("circle-check", 14)
						ui.Text(o.Complete).Style(rem(0.74), bold, kept)
					})
				}, func() {
					kit.Muted(func() string { return fmt.Sprintf(o.Progress, percent(now.Get().Done, now.Get().Lessons)) }).
						Style(rem(0.74), bold, kept)
				})
			})
		})
	})
}

// courseBand is the cover, or a mark, and the level.
func courseBand(now *ui.Memo[Course]) {
	ui.Box().BaseStyle(s.Height(112)).Style(bandLook).Children(func() {
		ui.Show(func() bool { return now.Get().Cover != nil }, func() {
			ui.Image(func() ui.ImageSource { return now.Get().Cover }).Fit(ui.Cover).Style(fullBox)
		}, func() {
			ui.Box().BaseStyle(centered).Style(fullBox, s.TextColor(s.Palette.Accent)).
				Children(func() { glyph("graduation-cap", 40) })
		})
		level := func() string { return now.Get().Level }
		ui.Show(func() bool { return level() != "" }, func() {
			ui.Box().Style(s.Position(s.Absolute), s.Left(kit.Space(3)), s.Top(kit.Space(3))).
				Children(func() { kit.Chip(level, s.Palette.Accent) })
		})
	})
}
