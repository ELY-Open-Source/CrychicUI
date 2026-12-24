package project

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EpicOptions word the epic; Key is an optional issue key.
type EpicOptions struct{ Done, Key string }

// Epic shows an epic with child progress.
func Epic[V ui.ListValue[Task]](title string, children V, o EpicOptions) ui.Element {
	bad := fmt.Sprintf("project: Epic %q needs a title and children", title)
	read := kit.List[Task](children)
	if title == "" || read == nil {
		panic(bad)
	}
	now := ui.NewMemoFunc(func() []Task {
		all := read()
		if len(all) == 0 {
			panic(bad)
		}
		ids := make([]string, len(all))
		for i, child := range all {
			validTask("Epic", child)
			ids[i] = child.ID
		}
		unique("Epic", ids)
		return all
	}, nil)
	def(&o.Done, "%d of %d done")
	done := func() (n int) {
		for _, child := range now.Get() {
			if child.Done {
				n++
			}
		}
		return n
	}
	total := func() int { return len(now.Get()) }
	ink := reachedInk(func() bool { return done() == total() })
	return card().Children(func() {
		ui.Column().BaseStyle(s.Gap(10), s.Padding(12)).Style(filled).Children(func() {
			ui.Box().BaseStyle(across, s.Gap(10)).Style(filled).Children(func() {
				tile("zap", always(s.Palette.Warning))
				ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
					if o.Key != "" {
						kit.Muted(o.Key).Style(rem(0.7), bold, s.SingleLine(true))
					}
					ui.Text(title).Style(rem(0.9), bold, filled)
				})
				kit.Chip(func() string { return fmt.Sprintf("%d%%", done()*100/total()) }, ink)
			})
			progress(title, func() float64 { return float64(done()) / float64(total()) }, ink)
			kit.Numeric(func() string { return fmt.Sprintf(o.Done, done(), total()) }).Style(rem(0.7), muted)
		})
		ui.Column().BaseStyle(s.Padding(4, 6, 8, 6)).Style(filled, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, taskID, func(_ string, child func() Task) {
				on, assignee := func() bool { return child().Done }, func() string { return child().Assignee }
				look := func() (string, s.Color) {
					if on() {
						return statusLook(Done)
					}
					return statusLook(Todo)
				}
				arrive(ui.Box().BaseStyle(across, s.Gap(8), s.Padding(6)).Style(filled)).Children(func() {
					glyph(func() string { mark, _ := look(); return mark }, 16).
						Style(s.TextColor(func() s.Color { _, ink := look(); return ink }))
					ui.Text(func() string { return child().Title }).Style(rem(0.8), restLine, s.When(on, struck))
					ui.Show(func() bool { return assignee() != "" }, func() { face(assignee, 6, 0.55) })
				})
			})
		})
	})
}
