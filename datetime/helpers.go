// Package datetime holds date, time and clock components.
package datetime

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	// BaseStyle replaces a base's own row, so it is restated.
	side   = s.Direction(s.Horizontal)
	line   = s.Of(side, s.Align(s.Center))
	middle = s.Of(s.Align(s.Center), s.Justify(s.Center))
	apart  = s.Of(side, s.Justify(s.SpaceBetween))
	start  = s.AlignSelf(s.Start)
	wide   = s.Width(s.Fill)
	rigid  = s.NoShrink(true)
	bold   = s.FontWeight(s.Bold)
	single = s.SingleLine(true)
	pill   = s.Radius(999)
	small  = s.Of(s.Size(16, 16), rigid)

	// An element keeps one Animate.
	snappy = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	smooth = ui.Animate(&ui.Transition{Animation: ui.Smooth})

	clear   = s.Background(s.Palette.Accent.Alpha(0))
	hovered = s.Hover(s.Background(s.Palette.SurfaceHover))
	chosen  = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
	band    = s.Background(s.Palette.Accent.Alpha(0.14))

	pushBase = s.Of(line, s.Justify(s.Center), s.Padding(6, 14))
	tileBase = s.Of(line, s.Justify(s.Center), s.Height(36))
	tileRows = s.Gap(6)
	tileRow  = s.Of(side, s.Gap(6))
)

// fluid animates looks, place and size alike.
func fluid(a ui.Animation) s.Attr {
	return ui.Animate(&ui.Transition{Animation: a, Colors: true, Opacity: true, Shadow: true, Pose: true, Position: true, Size: true})
}

// region is how the viewer writes dates and times.
type region struct {
	locale string
	first  int
	twelve bool
}

// regional follows the viewer's region and language.
func regional() func() region {
	c := ui.Current()
	return ui.NewMemo(func() region {
		r := c.Region().Get()
		locale := r.FormatLocale(c.Locale())
		cycle := r.HourCycle
		if cycle == 0 {
			cycle = i18n.HourCycle(locale)
		}
		return region{locale, int(r.FirstWeekday), cycle == 12}
	}).Get
}

// write formats x by an ICU skeleton.
func (r region) write(x time.Time, skeleton string) string {
	return i18n.FormatDate(r.locale, x, i18n.DateOptions{Skeleton: skeleton})
}

// weekday counts x's days since its week began.
func (r region) weekday(x time.Time) int { return (int(x.Weekday()) - r.first + 7) % 7 }

// timed is value's result, renewed at the time it names.
func timed[T comparable](value func(now time.Time) (T, time.Time)) func() T {
	type held struct {
		v     T
		until time.Time
	}
	c, tick, cancel := ui.Current(), ui.NewSignal(0), func() {}
	latest := ui.NewMemoFunc(func() held {
		tick.Get()
		v, until := value(c.Now())
		return held{v, until}
	}, nil)
	ui.OnCleanup(func() { cancel() })
	ui.Effect(func() {
		until := latest.Get().until
		cancel()
		if !until.IsZero() {
			cancel = c.After(until.Sub(c.Now()), func() { tick.Set(tick.Peek() + 1) })
		}
	})
	return ui.NewMemo(func() T { return latest.Get().v }).Get
}

// every is the time, read anew once each step begins.
func every(step time.Duration) func() time.Time {
	return timed(func(now time.Time) (time.Time, time.Time) { return now, now.Truncate(step).Add(step) })
}

// today is the time, read anew at each midnight.
func today() func() time.Time {
	return timed(func(now time.Time) (time.Time, time.Time) { return now, tomorrow(now) })
}

// mirror follows read for a control; sync undoes refused edits.
func mirror[T comparable](read func() T) (part *ui.Signal[T], sync func()) {
	part = ui.NewSignal(ui.Untrack(read))
	ui.Watch(read, func(v, _ T) { part.Set(v) })
	return part, func() { part.Set(ui.Untrack(read)) }
}

// always panics with text now or once ok fails.
func always(ok func() bool, text func() string) {
	check := func() {
		if !ok() {
			panic(text())
		}
	}
	ui.Untrack(func() bool { check(); return true })
	ui.Effect(check)
}

// says is a fixed panic text.
func says(text string) func() string { return func() string { return text } }

// set edits date for the user, false if it stays.
func set(root ui.Element, date *ui.Signal[time.Time], next time.Time) bool {
	if next.Equal(date.Peek()) {
		return false
	}
	date.Set(next)
	root.SetChanged()
	return true
}

// pick is set with a cue and a log line.
func pick(root ui.Element, date *ui.Signal[time.Time], next time.Time, component string, args ...any) {
	set(root, date, next)
	sound.Play(sound.Select)
	kit.Log(component, "picked", args...)
}

// forward reports in's edits as root's, with a cue.
func forward(in, root ui.Element, cue sound.Cue, log func()) ui.Element {
	return kit.OnChange(in, cue).OnChange(func() {
		root.SetChanged()
		log()
	})
}

// sameDay reports whether a and b share a calendar day.
func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// midnight is the start of t's day.
func midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// monthOf is the first day of t's month, at midnight.
func monthOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

// onDay keeps clock's time of day on day's date.
func onDay(day, clock time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), clock.Hour(), clock.Minute(), clock.Second(),
		clock.Nanosecond(), clock.Location())
}

// addMonths moves t n months, clamping to the last day.
func addMonths(t time.Time, n int) time.Time {
	first := time.Date(t.Year(), t.Month()+time.Month(n), 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(t.Day(), last)-1)
}

// monthIndex numbers months so later months sort higher.
func monthIndex(t time.Time) int { return t.Year()*12 + int(t.Month()) }

// monthAt is the first day of the month numbered index.
func monthAt(index int, loc *time.Location) time.Time {
	return time.Date(0, time.Month(index), 1, 0, 0, 0, 0, loc)
}

// withYearMonth moves t to y and mo, clamping the day.
func withYearMonth(t time.Time, y int, mo time.Month) time.Time {
	first := time.Date(y, mo, 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
	return first.AddDate(0, 0, min(t.Day(), first.AddDate(0, 1, -1).Day())-1)
}

// dayBefore reports whether a's day comes before b's.
func dayBefore(a, b time.Time) bool { return !sameDay(a, b) && a.Before(b) }

// days counts calendar days from a to b.
func days(a, b time.Time) int {
	ay, am, ad := a.Date()
	by, bm, bd := b.In(a.Location()).Date()
	return int(time.Date(by, bm, bd, 0, 0, 0, 0, time.UTC).Sub(time.Date(ay, am, ad, 0, 0, 0, 0, time.UTC)) / (24 * time.Hour))
}

// tomorrow is the midnight after t.
func tomorrow(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
}

// daysIn counts the days of t's month.
func daysIn(t time.Time) int { return monthOf(t).AddDate(0, 1, -1).Day() }

// numbers writes from through to, counting either way.
func numbers(from, to int) []string {
	step := 1
	if to < from {
		step = -1
	}
	var out []string
	for n := from; n != to+step; n += step {
		out = append(out, strconv.Itoa(n))
	}
	return out
}

// clock writes d as minutes and seconds, rounding up.
func clock(d time.Duration) string {
	secs := int64((d + time.Second - 1) / time.Second)
	return fmt.Sprintf("%d:%02d", secs/60, secs%60)
}

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// def sets an empty copy field to its English default.
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// fades cross-fades e's text as it changes.
func fades(e ui.Element) ui.Element { return e.ContentTransition(ui.ContentTransition{}) }

// head is a title between previous and next buttons.
func head(title func() string, prev, next string, step func(by int)) {
	ui.Row().BaseStyle(line, s.Gap(4)).Style(wide).Children(func() {
		button.IconButton(prev, "chevron-left", func() { step(-1) })
		fades(ui.Text(title)).Style(bold, s.Grow(1), s.TextAlign(s.Center))
		button.IconButton(next, "chevron-right", func() { step(1) })
	})
}

// tile is a grid choice tinted when chosen.
func tile(label func() string, on func() bool, muted bool, choose func()) {
	b := kit.Press(ui.ButtonBase().Label(label).Checked(on).BaseStyle(tileBase)).
		Style(s.Grow(1), s.Basis(0), s.Radius(kit.Radius(1)), clear)
	if muted {
		b.Style(s.TextColor(s.Palette.TextMuted))
	}
	b.Style(hovered, s.Hover(s.TextColor(s.Palette.Text)), s.Checked(chosen)).OnClick(choose).
		Children(func() { ui.Text(label) })
}

// tiles lays n tiles out in rows of per.
func tiles(n, per int, each func(i int)) {
	ui.Column().BaseStyle(tileRows).Style(wide).Children(func() {
		for r := 0; r < n; r += per {
			ui.Row().BaseStyle(tileRow).Style(wide).Children(func() {
				for i := r; i < min(r+per, n); i++ {
					each(i)
				}
			})
		}
	})
}

// act is a button whose cue its component plays.
func act[L ui.StringValue](label L, solid bool, off func() bool, click func()) ui.Element {
	b := kit.Press(ui.ButtonBase().Label(label).BaseStyle(pushBase)).Style(rigid, s.Radius(kit.Radius(1))).OnClick(click)
	from, ink := s.Palette.Surface, s.Palette.Text
	if solid {
		from, ink = s.Palette.Accent, s.Palette.AccentText
	}
	c := ui.Current()
	b.Style(s.Background(from), s.TextColor(ink), s.Dynamic(func() s.Attr {
		t := c.Theme()
		return s.Hover(s.Background(t.Resolve(from).Mix(t.Resolve(s.Palette.Text), 0.08)))
	}))
	if off != nil {
		b.Disabled(off)
	}
	return b.Children(func() { ui.Text(label).Style(single) })
}

// handoff keeps the focus on a button made anew.
type handoff struct {
	now        ui.Element
	held, ring bool
}

// take has the next button take e's focus.
func (h *handoff) take(e ui.Element) { h.held, h.ring = e.Focused(), e.FocusVisible() }

// made is the button that now shows.
func (h *handoff) made(e ui.Element) {
	h.now = e
	if h.held {
		h.held = false
		e.Focus(ui.FocusOptions{NoRing: !h.ring})
	}
}

// segment strokes a straight line at any angle.
func segment(p *ui.Painter, x0, y0, x1, y1, width float32, col s.Color) {
	var l ui.Path
	p.StrokePath(l.MoveTo(x0, y0).LineTo(x1, y1), width, col)
}

// ring draws frac of a circle around content.
func ring(frac func() float32, ink func() s.Color, content func()) {
	box, shown := ui.Box().BaseStyle(s.Size(144, 144), middle).Style(rigid), ui.AnimateTo(frac, ui.Smooth)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		w := r.W / 18
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
		var track ui.Path
		p.StrokePath(track.Circle(cx, cy, rad), w, s.Palette.Border)
		if k := shown.Peek(); k > 0 {
			p.Transform(ui.Rotation(-90).Then(ui.Translation(cx, cy)), func() {
				var arc ui.Path
				p.StrokePath(arc.Circle(0, 0, rad).Trim(0, k), w, ui.Untrack(ink))
			})
		}
	})
	ui.Effect(func() {
		shown.Get()
		ink()
		box.Repaint()
	})
	box.Children(content)
}
