package data

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	sheetHead = s.Of(centered, s.Height(32))
	sheetCell = s.Of(across, s.NoShrink(true), s.Size(96, 32), s.Padding(0, 8))
)

// Spreadsheet is a grid of cells; Enter edits.
func Spreadsheet(label string, cells *ui.Signal[[]Line], at *ui.Signal[Cell]) ui.Element {
	name := who("Spreadsheet", label)
	bad := name + " needs cells and a chosen cell in them"
	if label == "" || cells == nil || at == nil || len(cells.Peek()) == 0 || len(cells.Peek()[0].Cells) == 0 {
		panic(bad)
	}
	wide := len(cells.Peek()[0].Cells)
	f := owned(name, bad, cells, lineID, func(all []Line) {
		for _, r := range all {
			if len(r.Cells) != wide {
				panic(name + " rows need the same length")
			}
		}
	})
	needs(bad, func() bool {
		_, ok := f.places()[at.Get().Row]
		return ok && valid(at.Get().Col, wide)
	})
	editing := ui.NewSignal(false)
	root := ui.Column().Style(s.AlignSelf(s.Start), edge, rounded(1), s.Overflow(s.Clip)).Focusable().Role(ui.RoleGrid).Label(label)
	pick := func(to Cell) {
		if to == at.Peek() {
			return
		}
		at.Set(to)
		editing.Set(false)
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Spreadsheet", "chose", "row", f.index(to.Row), "column", to.Col)
	}
	edit := func() {
		editing.Set(true)
		root.SetChanged()
		kit.Log("Spreadsheet", "editing")
	}
	// step picks the cell some rows and columns away.
	step := func(rows, cols int) {
		all, now := cells.Peek(), at.Peek()
		r, c := f.index(now.Row)+rows, now.Col+cols
		if valid(r, len(all)) && valid(c, wide) {
			pick(Cell{all[r].ID, c})
		}
	}
	root.OnKey(func(k ui.KeyEvent) bool {
		if editing.Peek() || k.Mods != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyUp:
			step(-1, 0)
		case ui.KeyDown:
			step(1, 0)
		case ui.KeyLeft:
			step(0, -1)
		case ui.KeyRight:
			step(0, 1)
		case ui.KeyEnter:
			edit()
		default:
			return false
		}
		return true
	})
	headCell := func(text string, width float32) {
		ui.Box().BaseStyle(sheetHead, s.Width(width)).Style(edge, s.Background(s.Palette.Surface)).Role(ui.RoleColumnHeader).Children(func() {
			kit.Muted(text).Style(rem(0.75))
		})
	}
	return root.Children(func() {
		ui.Box().Style(s.Direction(s.Horizontal)).Role(ui.RoleRow).Children(func() {
			headCell("", 40)
			for col := range wide {
				headCell(letters(col), 96)
			}
		})
		f.each(func(id string, now func() Line) {
			ui.Box().Style(s.Direction(s.Horizontal)).Role(ui.RoleRow).Children(func() {
				place := f.place(id)
				ui.Box().BaseStyle(sheetHead, s.Width(40)).Style(edge, s.Background(s.Palette.Surface)).Role(ui.RoleRowHeader).Children(func() {
					kit.Muted(func() string { return strconv.Itoa(place() + 1) }).Style(rem(0.75))
				})
				for col := range wide {
					here := Cell{id, col}
					on := func() bool { return at.Get() == here }
					ui.Box().BaseStyle(sheetCell).Style(snappy, edge, s.Background(s.Palette.Background)).Role(ui.RoleCell).
						Style(s.When(on, s.Background(s.Palette.Accent.Alpha(0.14)))).
						OnClick(func() {
							if at.Peek() == here {
								if !editing.Peek() {
									edit()
								}
								return
							}
							root.Focus()
							pick(here)
						}).Children(func() {
						ui.Show(func() bool { return on() && editing.Get() }, func() {
							draft := ui.NewSignal(ui.Untrack(now).Cells[col])
							in := ui.TextInputBase(draft)
							in.OnSubmit(func() {
								root.Focus()
								cells.Set(written(cells.Peek(), here, draft.Peek()))
								editing.Set(false)
								root.SetChanged()
								sound.Play(sound.Tick)
								kit.Log("Spreadsheet", "saved", "row", f.index(id), "column", col)
							})
							in.Label(func() string { return fmt.Sprintf("%s%d", letters(col), place()+1) }).Style(filled).AutoFocus().
								OnShortcut(0, ui.KeyEscape, func() {
									root.Focus()
									editing.Set(false)
									root.SetChanged()
								})
						}, func() { ui.Text(func() string { return now().Cells[col] }).Style(single) })
					})
				}
			})
		})
	})
}
