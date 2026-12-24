package content

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DocStep is a numbered step's title and text.
type DocStep struct{ ID, Title, Text string }

var (
	stepBadge = s.Of(centered, s.Size(28))
	stepLook  = s.Of(pill, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
)

// DocSteps are numbered steps joined by a line.
func DocSteps(steps []DocStep) ui.Element {
	if len(steps) == 0 || len(steps) > 20 {
		panic(fmt.Sprintf("content: DocSteps needs 1 to 20 steps, got %d", len(steps)))
	}
	for _, st := range steps {
		if blank(st.Title) {
			panic("content: DocSteps step needs a title")
		}
	}
	unique("DocSteps", column(steps, func(st DocStep) string { return st.ID }))
	return ui.Column().Style(filled).Role(ui.RoleList).Children(func() {
		arrive := kit.Stagger()
		for i, st := range steps {
			arrive(ui.Box().BaseStyle(evenly, s.Gap(12)).Style(filled)).Children(func() {
				ui.Column().Style(kept, s.Align(s.Center)).Children(func() {
					kit.Arrive(ui.Box().BaseStyle(stepBadge).Style(stepLook), kit.From{Scale: 0.6, Fade: 1}, 0).
						Children(func() { say(strconv.Itoa(i+1), 0.78, bold) })
					if i < len(steps)-1 {
						rail()
					}
				})
				ui.Column().BaseStyle(s.Gap(4), s.Padding(4, 0, 20, 0)).Style(flexible).Children(func() {
					say(st.Title, 0.9, bold, filled)
					if st.Text != "" {
						mute(st.Text, 0.82, filled, s.LineHeight(1.55))
					}
				})
			})
		}
	})
}

// rail is the line down to the next step.
func rail() {
	ui.Box().BaseStyle(s.MinHeight(16)).Style(s.Width(1), s.Grow(1), s.Background(s.Palette.Border))
}
