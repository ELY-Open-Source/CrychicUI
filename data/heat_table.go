package data

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HeatTableOptions tune a HeatTable.
type HeatTableOptions struct {
	// Format prints a value; "%g" when empty.
	Format string
}

var warming = ui.Animate(&ui.Transition{Animation: ui.Smooth})

// HeatTable tints cells by value; tints animate.
func HeatTable(label string, rows, cols []string, values func() [][]float64, o HeatTableOptions) ui.Element {
	name := who("HeatTable", label)
	bad := name + " needs rows, columns and a value row each"
	if label == "" || len(rows) == 0 || len(cols) == 0 || values == nil {
		panic(bad)
	}
	unique("HeatTable", label, rows, same)
	unique("HeatTable", label, cols, same)
	type heat struct {
		values [][]float64
		lo, hi float64
	}
	now := ui.NewMemoFunc(func() heat {
		all := values()
		if len(all) != len(rows) {
			panic(bad)
		}
		h := heat{all, math.Inf(1), math.Inf(-1)}
		for _, vs := range all {
			if len(vs) != len(cols) {
				panic(name + " rows need a value per column")
			}
			for _, v := range vs {
				if !finite64(v) {
					panic(name + " values must be finite")
				}
				h.lo, h.hi = min(h.lo, v), max(h.hi, v)
			}
		}
		return h
	}, nil)
	ui.Untrack(now.Get)
	def(&o.Format, "%g")
	return table(label).Children(func() {
		headed(cols)
		for r, title := range rows {
			ui.Box().BaseStyle(across, s.Gap(4), s.Padding(2, 12)).Style(filled).Role(ui.RoleRow).Children(func() {
				ui.Text(title).Style(s.Width(kit.Space(28)), kept, single)
				for i, col := range cols {
					hot := func() float32 {
						h := now.Get()
						if h.hi == h.lo {
							return 0.5
						}
						return float32((h.values[r][i] - h.lo) / (h.hi - h.lo))
					}
					ui.Box().BaseStyle(across, s.Justify(s.Center), s.Padding(8, 4)).
						Style(rest, warming, rounded(0.5), s.Background(func() s.Color { return s.Palette.Accent.Alpha(0.06 + 0.7*hot()) }),
							s.When(func() bool { return hot() > 0.5 }, s.TextColor(s.Palette.AccentText))).
						Role(ui.RoleCell).Label(title + ", " + col).Children(func() {
						kit.Numeric(func() string { return fmt.Sprintf(o.Format, now.Get().values[r][i]) })
					})
				}
			})
		}
	})
}
