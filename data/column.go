package data

import (
	"slices"
)

// Column is a table column; zero Width shares.
type Column struct {
	Title string
	Width float32
	// End aligns cells to the end.
	End bool
}

// Line is a row of text cells with an ID.
type Line struct {
	ID    string
	Cells []string
}

func lineID(l Line) string { return l.ID }

// Cell is a column of the row of an ID.
type Cell struct {
	Row string
	Col int
}

// written returns rows with one cell's text changed.
func written(rows []Line, at Cell, text string) []Line {
	next := slices.Clone(rows)
	i := slices.IndexFunc(next, func(l Line) bool { return l.ID == at.Row })
	if i >= 0 {
		next[i].Cells = slices.Clone(next[i].Cells)
		next[i].Cells[at.Col] = text
	}
	return next
}
