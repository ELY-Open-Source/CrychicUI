package schedule

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	across   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	abreast  = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch))
	centered = s.Of(s.Align(s.Center), s.Justify(s.Center))
	filled   = s.Width(s.Fill)
	kept     = s.NoShrink(true)
	flexible = s.Of(s.Grow(1), s.MinWidth(0))
	share    = s.Of(flexible, s.Basis(0))
	oneLine  = s.Of(s.MinWidth(0), s.SingleLine(true))
	restLine = s.Of(flexible, s.SingleLine(true))
	bold     = s.FontWeight(s.Bold)
	round    = s.Radius(999)
	overlaid = s.Position(s.Absolute)
	eased    = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	seven    = s.Columns(s.Repeat(7, s.Fr(1)))

	pillBase  = s.Of(across, s.Justify(s.Center), s.Gap(4), s.Padding(4, 10))
	badgeBase = s.Of(across, s.Gap(4), s.Padding(2, 8))
	rowBase   = s.Of(across, s.Gap(12), s.Padding(6, 12))
	hourBase  = s.Of(s.Padding(0, 6, 0, 0), s.Height(40))
	dayBase   = s.Height(24 * 40)
	eventBase = s.Of(s.Align(s.Stretch), s.Padding(3, 4, 3, 6))

	// hovering lights a list row under the pointer.
	hovering = s.Of(eased, s.Background(s.Palette.SurfaceHover.Alpha(0)), s.Hover(s.Background(s.Palette.SurfaceHover.Alpha(0.6))))
)

// rem is a font size of n root sizes.
func rem(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// blend mixes k of the text color into ink.
func blend(ink func() s.Color, k float32) func() s.Color {
	c := ui.Current()
	return func() s.Color {
		t := c.Theme()
		return t.Resolve(ink()).Mix(t.Resolve(t.Text), k)
	}
}

// tintOf is the color of the event e gives.
func tintOf(e func() Event) func() s.Color { return func() s.Color { return inks[e().Tint] } }

// washed is ink's faint fill, stronger when hovered or chosen.
func washed(ink func() s.Color, rest, lit float32) s.Attr {
	return s.Dynamic(func() s.Attr {
		over := s.Background(ink().Alpha(lit))
		return s.Of(s.Background(ink().Alpha(rest)), s.Hover(over), s.Checked(over))
	})
}

// card is the shared arriving card surface.
func card(base ...s.Attr) ui.Element {
	root := kit.Card().BaseStyle(base...).Style(filled).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0)
}

// pill is a choice chip tinted by ink while on.
func pill[V ui.StringValue](label V, on func() bool, ink s.Color, content func()) ui.Element {
	b := ui.ButtonBase().BaseStyle(pillBase).Label(label).Checked(on)
	return kit.Press(b).Style(kept, round, s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
		s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Checked(s.Background(ink.Alpha(0.14)), s.BorderColor(ink), s.TextColor(ink))).Children(content)
}

// badge is a rounded state with an icon.
func badge(ink func() s.Color, content func()) ui.Element {
	return ui.Box().BaseStyle(badgeBase).Style(kept, round, s.TextColor(ink),
		s.Background(func() s.Color { return ink().Alpha(0.12) })).Children(content)
}

// tile is a tinted rounded icon square.
func tile[V ui.StringValue](name V, ink func() s.Color) ui.Element {
	return ui.Box().BaseStyle(centered, s.Size(32)).Style(kept, s.Radius(kit.Radius(1)), s.TextColor(ink),
		s.Background(func() s.Color { return ink().Alpha(0.12) })).Children(func() { glyph(name, 16) })
}

// meta is a muted icon and text line.
func meta[V ui.StringValue](name string, text V) ui.Element {
	return ui.Box().BaseStyle(across, s.Gap(6)).Style(filled, s.MinWidth(0), s.TextColor(s.Palette.TextMuted)).Children(func() {
		glyph(name, 12)
		ui.Text(text).Style(rem(0.75), restLine)
	})
}

// place shows where e is, if it says.
func place(e func() Event) {
	ui.Show(func() bool { return e().Place != "" }, func() { meta("map-pin", func() string { return e().Place }) })
}

// barred draws a bar of ink along el's left edge.
func barred(el ui.Element, units float32, ink func() s.Color) ui.Element {
	now := ui.NewMemo(ink)
	ui.Effect(func() {
		now.Get()
		el.Repaint()
	})
	return el.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: p.Theme().Space(units), H: r.H}, now.Peek(), 0)
	})
}

// check pops in while on.
func check(on func() bool, name string, size float32, look ...s.Attr) {
	ui.Show(on, func() { kit.Arrive(glyph(name, size).Style(look...), kit.From{Scale: 0.4, Fade: 1}, 0) })
}

// block places an event's box in its day's column.
type block func(id string, e func() Event, top, height func() float32)

// dayColumn lays a day's events by time; draw makes each.
func dayColumn(day func() time.Time, events func() []Event, now func() time.Time, draw block) {
	hourH, least := kit.Space(10), kit.Space(5)
	col := ui.Box().BaseStyle(dayBase).Style(share, s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border))
	col.Draw(func(p *ui.Painter, r ui.Rect) {
		for h := 1; h < 24; h++ {
			y := r.Y + float32(h)*r.H/24
			p.Line(r.X, y, r.X+r.W, y, 1, s.Palette.Border.Alpha(0.6))
		}
	})
	packed := ui.NewMemoFunc(func() [][]Event { return lanes(events(), day(), 0.5) }, nil)
	col.Children(func() {
		ui.Row().Style(overlaid, s.Insets(0)).Children(func() {
			places(func() int { return len(packed.Get()) }, func(i int) {
				ui.Box().Style(share, s.Height(s.Fill)).Children(func() {
					rows(func() []Event {
						if all := packed.Get(); i < len(all) {
							return all[i]
						}
						return nil
					}, eventID, func(id string, e func() Event) {
						draw(id, e, func() float32 {
							from, _, _ := span(e(), day())
							return hours(from, day()) * hourH()
						}, func() float32 {
							from, to, _ := span(e(), day())
							return max((hours(to, day())-hours(from, day()))*hourH(), least())
						})
					})
				})
			})
		})
		ui.Show(func() bool { return sameDate(now(), day()) }, func() {
			up := kit.Space(0.75)
			line := ui.Box().BaseStyle(s.Height(6)).Style(overlaid, s.Left(0), s.Right(0),
				s.Top(func() float32 { return hours(now(), day())*hourH() - up() }))
			line.Draw(func(p *ui.Painter, r ui.Rect) {
				mid := r.Y + r.H/2
				p.Fill(ui.Rect{X: r.X, Y: mid - 1, W: r.W, H: 2}, s.Palette.Danger, 0)
				p.Fill(ui.Rect{X: r.X - r.H/2, Y: r.Y, W: r.H, H: r.H}, s.Palette.Danger, r.H/2)
			})
		})
	})
}

// eventBox is a tinted block with bar, title, time.
func eventBox(b ui.Element, e func() Event, loc func() *time.Location) ui.Element {
	ink := tintOf(e)
	b.BaseStyle(eventBase).Style(eased, s.Radius(kit.Space(1)), s.Overflow(s.Clip), s.TextColor(blend(ink, 0.35)), washed(ink, 0.14, 0.26))
	return barred(b, 0.75, ink).Children(func() {
		ui.Text(func() string { return e().Title }).Style(rem(0.7), bold, oneLine)
		ui.Text(func() string { return eventText(e(), loc()) }).Style(rem(0.6), oneLine, s.Opacity(0.8))
	})
}

// gutter is the hour label column.
func gutter() {
	ui.Column().BaseStyle(s.Width(44)).Style(kept).Children(func() {
		for h := range 24 {
			ui.Box().BaseStyle(hourBase).Children(func() {
				kit.Muted(time.Date(2000, 1, 1, h, 0, 0, 0, time.UTC).Format("15:04")).Style(rem(0.65), s.AlignSelf(s.End))
			})
		}
	})
}

// firstHour opens the grid at the earliest event, else 8.
func firstHour(days []time.Time, events []Event) float32 {
	first, found := float32(24), false
	for _, day := range days {
		for _, e := range events {
			if from, _, ok := span(e, day); ok {
				first, found = min(first, max(0, float32(int(hours(from, day)))-1)), true
			}
		}
	}
	if !found {
		return 8
	}
	return first
}

// opened is a scroll state that starts at an hour.
func opened(hour func() float32) *ui.ScrollState {
	scroll, hourH, done := ui.NewScrollState(), kit.Space(10), false
	ui.Effect(func() {
		if h := hourH(); !done {
			done = true
			scroll.ScrollTo(0, hour()*h)
		}
	})
	return scroll
}
