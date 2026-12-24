package data

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Change is how a DiffRow changed.
type Change uint8

// The four changes.
const (
	ChangeSame Change = iota
	ChangeAdded
	ChangeRemoved
	ChangeEdited
)

// DiffRow is cells now, and Before when edited.
type DiffRow struct {
	ID            string
	Change        Change
	Cells, Before []string
}

// DiffTableOptions tune a DiffTable.
type DiffTableOptions struct {
	// Added, Removed and Edited name the marks.
	Added, Removed, Edited string
}

// DiffTable tints rows by change, striking old values.
func DiffTable[V ui.ListValue[DiffRow]](label string, cols []Column, rows V, o DiffTableOptions) ui.Element {
	columns("DiffTable", label, cols)
	name := who("DiffTable", label)
	bad := name + " rows need a known change and a cell per column, before only when edited"
	f := owned(name, bad, rows, func(r DiffRow) string { return r.ID }, func(all []DiffRow) {
		for _, r := range all {
			if r.Change > ChangeEdited || len(r.Cells) != len(cols) || (r.Change == ChangeEdited) != (len(r.Before) == len(cols)) {
				panic(bad)
			}
		}
	})
	names := changeNames(o.Added, o.Removed, o.Edited)
	return table(label).Children(func() {
		head(slots(cols), gap(16))
		f.rows(func(r DiffRow) {
			row := line(slots(cols), func() { changeMark(r.Change, names) }, func(col int) {
				if r.Change == ChangeEdited && r.Before[col] != r.Cells[col] {
					ui.Row().BaseStyle(across, s.Gap(6)).Children(func() {
						kit.Muted(r.Before[col]).Style(s.Strikethrough(true), single)
						ui.Text(r.Cells[col]).Style(bold, single)
					})
					return
				}
				cell := ui.Text(r.Cells[col]).Style(single)
				if r.Change == ChangeRemoved {
					cell.Style(struck)
				}
			}).Style(changeTint(r.Change))
			kit.Arrive(row, kit.From{Y: 8, Fade: 1}, f.after(r.ID, 30*time.Millisecond))
		})
	})
}

// changeNames names the marks, in English where empty.
func changeNames(added, removed, edited string) [4]string {
	def(&added, "Added")
	def(&removed, "Removed")
	def(&edited, "Changed")
	return [4]string{"", added, removed, edited}
}

var (
	changeInk = [4]s.Color{s.Palette.TextMuted, s.Palette.Success, s.Palette.Danger, s.Palette.Warning}
	changeRow = [4]string{"", "+", "−", "~"}
)

// changeMark is a change's sign, named for screen readers.
func changeMark(c Change, names [4]string) {
	ui.Text(changeRow[c]).Style(bold, s.TextColor(changeInk[c]), s.Width(kit.Space(4)), kept).Label(names[c])
}

// changeTint is a changed row's background.
func changeTint(c Change) s.Attr {
	if c == ChangeSame {
		return s.Attr{}
	}
	return s.Background(changeInk[c].Alpha(0.1))
}
