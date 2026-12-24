package data

import (
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LoadingTable is a table head over sheen rows.
func LoadingTable(label string, cols []Column, rows int) ui.Element {
	columns("LoadingTable", label, cols)
	if rows <= 0 {
		panic(who("LoadingTable", label) + " needs rows")
	}
	return frame(label).Role(ui.RoleProgress).Range(0, 1, -1).Children(func() {
		head(slots(cols), nil)
		for range rows {
			line(slots(cols), nil, func(int) { feedback.Skeleton().Style(s.Height(kit.Space(3))) })
		}
	})
}
