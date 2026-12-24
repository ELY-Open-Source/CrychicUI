package data

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// slot is a column; units of spacing set its width.
type slot struct {
	Column
	units float32
}

func slots(cols []Column) []slot {
	out := make([]slot, len(cols))
	for i, col := range cols {
		out[i].Column = col
	}
	return out
}

// columns checks a table's columns.
func columns(component, label string, cols []Column) {
	if label == "" || len(cols) == 0 {
		panic(fmt.Sprintf("data: %s %q needs columns", component, label))
	}
	for _, col := range cols {
		checkColumn(component, label, col.Title, col.Width)
	}
}

func checkColumn(component, label, title string, width float32) {
	if title == "" || width < 0 || !finite(width) {
		panic(fmt.Sprintf("data: %s %q columns need titles and finite widths", component, label))
	}
}

// table is the frame of a table.
func table(label string) ui.Element { return frame(label).Role(ui.RoleTable) }

// line lays a row of cells after lead.
func line(cols []slot, lead func(), cell func(col int)) ui.Element {
	return cells(ui.RoleCell, cols, lead, cell)
}

func cells(role ui.AccessRole, cols []slot, lead func(), cell func(col int)) ui.Element {
	return ui.Box().BaseStyle(lineBase).Style(filled).Role(ui.RoleRow).Children(func() {
		if lead != nil {
			ui.Box().BaseStyle(centered).Role(role).Children(lead)
		}
		for i, col := range cols {
			box := ui.Row().Role(role)
			switch {
			case col.units > 0:
				box.Style(s.Width(kit.Space(col.units)), kept)
			case col.Width > 0:
				box.Style(s.Width(col.Width), kept)
			default:
				box.Style(rest)
			}
			if col.End {
				box.Style(s.Justify(s.End))
			}
			box.Children(func() { cell(i) })
		}
	})
}

// head shows column titles.
func head(cols []slot, lead func()) ui.Element {
	return cells(ui.RoleColumnHeader, cols, lead, func(i int) { heading(cols[i].Title) }).Style(s.Background(s.Palette.Surface))
}

// heading is a small muted title.
func heading(title string) ui.Element { return kit.Muted(title).Style(bold, single, rem(0.8)) }

// gap is an empty lead, size wide.
func gap(size float32) func() {
	return func() { ui.Box().BaseStyle(s.Width(size)).Style(kept) }
}

// body builds f's rows, scrolling within h if set.
func body[T any, K comparable](root ui.Element, label string, f feed[T, K], h float32, row func(it T) ui.Element) {
	checkHeight(h)
	if h == 0 {
		ui.Column().Style(filled).Children(func() { f.rows(func(it T) { row(it) }) })
		return
	}
	root.Style(s.Height(h))
	// The list's own rows are the table's.
	l := ui.List(f.all, f.key, func(it T, _ ui.ListRow) { row(it).Role(ui.RoleNone) }).Role(ui.RoleTable)
	l.Element.Role(ui.RoleGroup).Label(label).Focusable().FocusRingOffset(-2).Style(filled, s.Grow(1), rounded(1))
}

// headed is a grid's head over even columns.
func headed(cols []string) {
	ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Padding(8, 12)).Style(filled, s.Background(s.Palette.Surface)).
		Role(ui.RoleRow).Children(func() {
		ui.Box().BaseStyle(s.Width(112)).Style(kept)
		for _, col := range cols {
			heading(col).Style(rest, s.TextAlign(s.Center)).Role(ui.RoleColumnHeader)
		}
	})
}

// pager is the two buttons turning pages.
func pager(prev, next string, page *ui.Signal[int], pages func() int, cue sound.Cue, turned func(to int)) {
	var ends [2]ui.Element
	for i, step := range []struct {
		name, icon string
		by         int
	}{{prev, "chevron-left", -1}, {next, "chevron-right", 1}} {
		off := func() bool { return !valid(page.Get()+step.by, pages()) }
		ends[i] = kit.OnClick(square(step.name, 32, func() { glyph(step.icon) }).Tooltip(step.name).Style(lights).Disabled(off), cue, func() {
			to := page.Peek() + step.by
			// The last step turns the button off under the focus.
			if !valid(to+step.by, ui.Untrack(pages)) {
				ends[1-i].Focus()
			}
			page.Set(to)
			turned(to)
		})
	}
}
