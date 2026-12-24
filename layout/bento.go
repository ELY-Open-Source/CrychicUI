package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BentoTile spans Cols and Rows; zero spans one.
type BentoTile struct {
	ID         string
	Cols, Rows int
	Content    func()
}

// Bento is a grid of spanning tiles; tiles lift.
func Bento(columns int, tiles []BentoTile) ui.Element {
	if columns < 1 {
		panic("layout: Bento needs a column")
	}
	kit.Unique(tiles, func(t BentoTile) string { return t.ID }, "layout: Bento")
	return ui.Box().BaseStyle(s.Gap(12)).Style(s.Width(s.Fill), s.Columns(s.Repeat(columns, s.Fr(1)))).Children(func() {
		for _, tile := range tiles {
			cols, rows := max(tile.Cols, 1), max(tile.Rows, 1)
			if tile.Cols < 0 || tile.Rows < 0 || cols > columns {
				panic("layout: Bento tile span out of range")
			}
			need("Bento", "tile content", tile.Content)
			kit.Lift(kit.Card().BaseStyle(s.Padding(16), s.Gap(8))).Style(s.ColumnSpan(cols), s.RowSpan(rows)).
				Children(tile.Content)
		}
	})
}
