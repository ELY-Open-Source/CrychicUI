package dashboard

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RangeBarOptions word the bar; Day and Days take the length.
type RangeBarOptions struct{ Compare, Previous, Next, Format, Day, Days string }

var (
	rangeBase   = s.Of(across, s.Gap(4), s.Padding(6))
	roundBase   = s.Of(middle, s.Size(32))
	datesBase   = s.Of(across, s.Gap(8), s.Padding(0, 4))
	compareBase = s.Of(across, s.Gap(6), s.Padding(4, 10))
	compareLook = s.Of(kept, pill, s.BorderWidth(1), s.BorderColor(s.Palette.Border), lit,
		s.Checked(s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent)))
)

// calendarDay counts days; Sub saturates past 292 years.
func calendarDay(d time.Time) int64 {
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400
}

// RangeBar steps a range by its length; cue Select.
func RangeBar(start, end *ui.Signal[time.Time], compare *ui.Signal[bool], o RangeBarOptions) ui.Element {
	const bad = "dashboard: RangeBar needs a start before its end and a compare flag"
	if start == nil || end == nil || compare == nil {
		panic(bad)
	}
	def(&o.Compare, "Compare")
	def(&o.Previous, "Previous")
	def(&o.Next, "Next")
	def(&o.Format, "Jan 2, 2006")
	def(&o.Day, "%d day")
	def(&o.Days, "%d days")
	span := ui.NewMemo(func() int {
		if start.Get().After(end.Get()) {
			panic(bad)
		}
		return int(calendarDay(end.Get()) - calendarDay(start.Get()))
	})
	root := kit.Card().BaseStyle(rangeBase).Style(filled).Role(ui.RoleGroup)
	shift := func(sign int) {
		days := sign * max(1, span.Peek())
		start.Set(start.Peek().AddDate(0, 0, days))
		end.Set(end.Peek().AddDate(0, 0, days))
		root.SetChanged()
		kit.Log("RangeBar", "shifted", "days", days)
	}
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
		stepButton(o.Previous, "chevron-left", func() { shift(-1) })
		stepButton(o.Next, "chevron-right", func() { shift(1) })
		ui.Box().BaseStyle(datesBase).Style(flexible).Children(func() {
			glyph("calendar", 14).Style(muted)
			ui.Text(func() string { return start.Get().Format(o.Format) + " – " + end.Get().Format(o.Format) }).
				ContentTransition(ui.ContentTransition{}).Style(rem(0.85), bold, restLine)
			kit.Chip(func() string {
				if span.Get() == 1 {
					return fmt.Sprintf(o.Day, span.Get())
				}
				return fmt.Sprintf(o.Days, span.Get())
			}, s.Palette.TextMuted)
		})
		b := kit.Press(ui.ButtonBase().BaseStyle(compareBase).Style(compareLook)).Label(o.Compare).Checked(compare)
		kit.OnClick(b, sound.Select, func() {
			compare.Set(!compare.Peek())
			root.SetChanged()
			kit.Log("RangeBar", "compare", "value", compare.Peek())
		})
		b.Children(func() {
			glyph(either(compare.Get, "check", "git-compare"), 14).ContentTransition(ui.ContentTransition{})
			ui.Text(o.Compare).Style(rem(0.8), bold, kept)
		})
	})
}

// stepButton is a round icon button; cue Select.
func stepButton(name, mark string, fn func()) {
	b := roundButton(name, roundBase)
	kit.OnClick(b, sound.Select, fn).Children(func() { glyph(mark, 16) })
}

// roundButton is a named round button, lit on hover.
func roundButton(name string, base s.Attr) ui.Element {
	return kit.Press(ui.ButtonBase().BaseStyle(base).Style(kept, pill, lit)).Label(name).Tooltip(name)
}
