package display

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChecklistItem is one read-only checked row.
type ChecklistItem struct {
	ID, Label string
	Done      bool
}

var (
	listBase = s.Of(s.Width(s.Fill), s.Gap(8))
	stepBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8))
	markBase = s.Of(s.Size(20, 20), s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	tickLook = s.Of(s.Size(16, 16), s.TextColor(s.Palette.Success))
	undone   = s.Of(s.Scale(0), s.Opacity(0))
	drawing  = ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true, Opacity: true})
)

// Checklist fades rows in and grows their checks.
func Checklist[V ui.ListValue[ChecklistItem]](items V) ui.Element {
	all := follow("Checklist", items, func(it ChecklistItem) string { return it.ID })
	return ui.Column().BaseStyle(listBase).Children(func() {
		rows(all, func(i int, at func() spot[ChecklistItem]) {
			row := ui.Box().BaseStyle(stepBase)
			kit.Arrive(row, kit.From{Fade: 1}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Column().BaseStyle(markBase).Style(s.Radius(kit.Space(1))).Children(func() {
					ui.Icon(icon.Must("check")).Style(tickLook, drawing, s.When(func() bool { return !at().item.Done }, undone))
				})
				ui.Text(func() string { return at().item.Label })
			})
		})
	})
}
