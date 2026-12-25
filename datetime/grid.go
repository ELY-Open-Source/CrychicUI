package datetime

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	cellBase = s.Of(s.Size(32, 28), middle)
	miniBase = s.Of(s.Size(24, 22), middle)
	cellRing = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Accent))
)

// look is how one day cell shows.
type look struct{ chosen, band, dot bool }

// sheet is what a grid of days shows and reports.
type sheet struct {
	// month is the monthIndex shown.
	month  func() int
	cursor *ui.Signal[time.Time]
	// compact shrinks the cells and lets them carry dots.
	compact bool
	look    func(day, month time.Time) look
	pick    func(day time.Time)
	// hover is the day under the pointer; nil if unused.
	hover *ui.Signal[time.Time]
	// focus moves the keyboard to the grid as it shows.
	focus bool
}

// grid lays out a month's six weeks.
func grid(sh sheet) {
	c, now, where := ui.Current(), today(), regional()
	month := func(index int) time.Time { return monthAt(index, sh.cursor.Peek().Location()) }
	g := ui.Column().BaseStyle(s.Gap(2)).Style(rigid).Focusable().Role(ui.RoleTable).
		Label(func() string { return where().write(month(sh.month()), "yMMMM") })
	if sh.focus {
		g.AutoFocus()
	}
	move := func(to func(from time.Time) time.Time) func() {
		return func() { sh.cursor.Set(to(sh.cursor.Peek())) }
	}
	ahead := func(by int) func(time.Time) time.Time {
		return func(t time.Time) time.Time {
			if c.Direction() == ui.RightToLeft {
				return t.AddDate(0, 0, -by)
			}
			return t.AddDate(0, 0, by)
		}
	}
	take := func() { sh.pick(sh.cursor.Peek()) }
	g.OnShortcut(0, ui.KeyLeft, move(ahead(-1))).OnShortcut(0, ui.KeyRight, move(ahead(1))).
		OnShortcut(0, ui.KeyUp, move(func(t time.Time) time.Time { return t.AddDate(0, 0, -7) })).
		OnShortcut(0, ui.KeyDown, move(func(t time.Time) time.Time { return t.AddDate(0, 0, 7) })).
		OnShortcut(0, ui.KeyPageUp, move(func(t time.Time) time.Time { return addMonths(t, -1) })).
		OnShortcut(0, ui.KeyPageDown, move(func(t time.Time) time.Time { return addMonths(t, 1) })).
		OnShortcut(0, ui.KeyEnter, take).OnShortcut(0, ui.KeySpace, take)
	if sh.hover != nil {
		// A cell that goes does not tell the pointer left.
		ui.Watch(sh.month, func(int, int) { sh.hover.Set(time.Time{}) })
	}
	base, width := cellBase, s.Width(32)
	if sh.compact {
		base, width = miniBase, s.Width(24)
	}
	g.Children(func() {
		ui.DynamicOn(where, func(r region) {
			names := i18n.Weekdays(r.locale, i18n.Short, true)
			if sh.compact {
				names = i18n.Weekdays(r.locale, i18n.Narrow, true)
			}
			ui.Row().Children(func() {
				for i := range 7 {
					ui.Text(names[(r.first+i)%7]).BaseStyle(width).Role(ui.RoleColumnHeader).
						Style(s.TextAlign(s.Center), s.FontSize(kit.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
				}
			})
			kit.Slide(sh.month, func(index int) {
				m := month(index)
				first := m.AddDate(0, 0, -r.weekday(m))
				for row := range 6 {
					ui.Row().Role(ui.RoleRow).Children(func() {
						for col := range 7 {
							ui.Box().Role(ui.RoleCell).Children(func() {
								cell(sh, g, base, r, first.AddDate(0, 0, row*7+col), m, now)
							})
						}
					})
				}
			})
		})
	})
}

// cell is one day of a grid.
func cell(sh sheet, g ui.Element, base s.Attr, r region, day, m time.Time, now func() time.Time) {
	shown := ui.NewMemo(func() look { return sh.look(day, m) })
	b := ui.Box().BaseStyle(base).Role(ui.RoleButton).Label(r.write(day, "yMMMMd")).
		Checked(func() bool { return shown.Get().chosen })
	ink := s.TextColor(s.Palette.Text)
	if day.Month() != m.Month() {
		ink = s.TextColor(s.Palette.TextMuted)
	}
	b.Style(snappy, s.Radius(kit.Radius(1)), clear, ink, s.Dynamic(func() s.Attr {
		var fill, edge s.Attr
		switch lk := shown.Get(); {
		case lk.chosen:
			return chosen
		case lk.band:
			fill = band
		case g.Focused() && sameDay(day, sh.cursor.Get()):
			fill = s.Background(s.Palette.SurfaceHover)
		default:
			fill = hovered
		}
		if sameDay(day, now()) {
			edge = cellRing
		}
		return s.Of(fill, edge)
	}))
	b.OnClick(func() {
		sh.cursor.Set(day)
		sh.pick(day)
	})
	if sh.hover != nil {
		b.OnHover(func(in bool) {
			if in {
				sh.hover.Set(day)
			} else if sh.hover.Peek().Equal(day) {
				sh.hover.Set(time.Time{})
			}
		})
	}
	b.Children(func() {
		ui.Column().BaseStyle(s.Align(s.Center)).Children(func() {
			ui.Text(r.write(day, "d"))
			if sh.compact {
				ui.Show(func() bool { return shown.Get().dot }, func() {
					ui.Box().BaseStyle(s.Size(4, 4)).Style(pill, s.Background(func() s.Color {
						if shown.Get().chosen {
							return s.Palette.AccentText
						}
						return s.Palette.Accent
					}))
				})
			}
		})
	})
}

// paged is sh under a head that turns its months.
func paged(at time.Time, skeleton, prev, next string, sh sheet) {
	def(&prev, "Previous month")
	def(&next, "Next month")
	where, cursor := regional(), ui.NewSignal(at)
	sh.cursor, sh.month = cursor, func() int { return monthIndex(cursor.Get()) }
	head(func() string { return where().write(monthOf(cursor.Get()), skeleton) }, prev, next, func(by int) {
		cursor.Set(addMonths(monthOf(cursor.Peek()), by))
	})
	grid(sh)
}
