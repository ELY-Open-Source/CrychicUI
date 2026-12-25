package data

import (
	"github.com/ELY-Open-Source/CrychicUI/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TotalsRowOptions tune a TotalsRow.
type TotalsRowOptions struct {
	// Total heads the first column.
	Total string
}

// TotalsRow is a footer of column sums; digits roll.
func TotalsRow(label string, cols []Column, sums func() []int64, o TotalsRowOptions) ui.Element {
	columns("TotalsRow", label, cols)
	bad := who("TotalsRow", label) + " needs a sum per column after the first"
	if sums == nil {
		panic(bad)
	}
	needs(bad, func() bool { return len(sums()) == len(cols)-1 })
	def(&o.Total, "Total")
	return table(label).Style(s.Radius(0), s.BorderWidth(1, 0, 0, 0), s.Background(s.Palette.Surface)).Children(func() {
		line(slots(cols), nil, func(col int) {
			if col == 0 {
				ui.Text(o.Total).Style(bold)
				return
			}
			motion.RollingDigits(func() int64 {
				if now := sums(); valid(col-1, len(now)) {
					return now[col-1]
				}
				panic(bad)
			}).Style(rem(1))
		})
	})
}
