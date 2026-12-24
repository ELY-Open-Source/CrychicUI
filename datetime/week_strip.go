package datetime

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// weekThumb matches one strip's mark between its days.
type weekThumb struct{ of *int }

var (
	stripDay  = s.Of(line, s.Justify(s.Center))
	stripFace = s.Of(middle, s.Gap(2), s.Size(40, 56))
	stripMark = s.Of(s.Position(s.Absolute), s.Insets(0), s.Background(s.Palette.Accent))
)

// WeekStrip picks a day in its week; the mark slides.
func WeekStrip(label string, day *ui.Signal[time.Time]) ui.Element {
	const bad = "datetime: WeekStrip needs a label and a day"
	if label == "" || day == nil {
		panic(bad)
	}
	always(func() bool { return !day.Get().IsZero() }, says(bad))
	where, now := regional(), today()
	first := ui.NewMemo(func() time.Time { d := day.Get(); return midnight(d).AddDate(0, 0, -where().weekday(d)) })
	picked, sync := mirror(func() int { return where().weekday(day.Get()) })
	slide := ui.Animate(&ui.Transition{Animation: ui.Snappy, Match: weekThumb{new(int)}})
	root := ui.Column().Style(start)
	return root.Children(func() {
		ui.RadioGroup(func() {
			for i := range 7 {
				at := func() time.Time { return first.Get().AddDate(0, 0, i) }
				b := kit.Press(ui.RadioBase(picked, i).Label(func() string { return where().write(at(), "yMMMEd") }).BaseStyle(stripDay)).
					Style(rigid, s.Radius(kit.Radius(1)), clear, hovered, s.TextColor(s.Palette.Text),
						s.Checked(clear, s.TextColor(s.Palette.AccentText)))
				b.Children(func() {
					ui.Show(func() bool { return picked.Get() == i }, func() {
						ui.Box().Style(stripMark, s.Radius(kit.Radius(1)), slide)
					})
					ui.Column().BaseStyle(stripFace).Children(func() {
						ui.Text(func() string { return i18n.Weekdays(where().locale, i18n.Narrow, true)[at().Weekday()] }).
							Style(s.FontSize(kit.Rem(0.75)))
						kit.Numeric(func() string { return where().write(at(), "d") }).Style(bold)
						ui.Box().BaseStyle(s.Size(4, 4)).Style(pill, s.Background(func() s.Color {
							switch {
							case !sameDay(at(), now()):
								return s.Palette.Accent.Alpha(0)
							case picked.Get() == i:
								return s.Palette.AccentText
							}
							return s.Palette.Accent
						}))
					})
				})
				kit.OnChange(b, sound.Select).OnChange(func() {
					set(root, day, onDay(first.Peek().AddDate(0, 0, i), day.Peek()))
					sync()
					kit.Log("WeekStrip", "picked", "index", i)
				})
			}
		}).Label(label).BaseStyle(side, s.Gap(4))
	})
}
