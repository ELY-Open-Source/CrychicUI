package display

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepListItem is one step of a StepList.
type StepListItem struct{ ID, Label string }

// StepList shows done, current and next steps read-only.
func StepList[V ui.ListValue[StepListItem], C ui.StringValue](steps V, current C) ui.Element {
	const bad = "display: StepList needs steps and a valid current index"
	if empty[StepListItem](steps) {
		panic(bad)
	}
	all := follow("StepList", steps, func(it StepListItem) string { return it.ID })
	chosen := text(current, "StepList", "current")
	now := ui.NewMemo(func() int {
		l := all.Get()
		at, ok := l.at[chosen()]
		if !ok && len(l.ids) > 0 {
			panic(bad)
		}
		return at.index
	})
	return ui.Column().BaseStyle(listBase).Children(func() {
		rows(all, func(_ int, at func() spot[StepListItem]) {
			active := func() bool { return at().index == now.Get() }
			ui.Box().BaseStyle(stepBase).Children(func() {
				ui.Column().BaseStyle(markBase, s.Radius(999), s.Background(s.Palette.Background), recolor).
					Style(s.When(active, s.Background(s.Palette.Accent))).Children(func() {
					ui.Show(func() bool { return at().index < now.Get() }, func() { ui.Icon(icon.Must("check")).Style(tickLook) })
					ui.Show(active, func() { ui.Box().BaseStyle(smallDot, s.Background(s.Palette.Accent)) })
				})
				ui.Text(func() string { return at().item.Label })
			})
		})
	})
}
