package project

import (
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TaskCard shows title, labels, assignee, and due; it lifts.
func TaskCard(task func() Task) ui.Element {
	now := checkedTask("TaskCard", task)
	root := kit.Lift(kit.Card().BaseStyle(s.Gap(8), s.Padding(12)).Style(filled, halfHover())).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0).Children(func() { taskFace(now) })
}

// halfHover is a hovered card, halfway to the hover surface.
func halfHover() s.Attr {
	over := blend(s.Palette.Background, s.Palette.SurfaceHover, 0.5)
	return s.Dynamic(func() s.Attr { return s.Hover(s.Background(over())) })
}

// taskFace is a task's labels, title, avatar and due line.
func taskFace(task func() Task) {
	assignee, date := func() string { return task().Assignee }, func() string { return task().Due }
	ui.Show(func() bool { return len(task().Labels) > 0 }, func() {
		row := ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(4)).Style(filled)
		room := func() float32 {
			if w := row.Size().Get().Width; w > 0 {
				return w
			}
			return math.MaxFloat32
		}
		row.Children(func() {
			places(func() int { return len(task().Labels) }, func(i int) {
				var last string
				name := func() string {
					if all := task().Labels; i < len(all) {
						last = all[i]
					}
					return last
				}
				fitTag(name, func() s.Color { return labelInk(name()) }, room)
			})
		})
	})
	ui.Text(func() string { return task().Title }).Style(rem(0.85), bold, filled, s.When(func() bool { return task().Done }, struck))
	ui.Show(func() bool { return assignee() != "" || date() != "" }, func() {
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			ui.Show(func() bool { return assignee() != "" }, func() {
				face(assignee, 6, 0.6)
				kit.Muted(assignee).Style(rem(0.7), restLine)
			}, func() { ui.Box().Style(s.Grow(1)) })
			due(date)
		})
	})
}
