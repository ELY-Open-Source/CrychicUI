package marketing

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Milestone is one dated step; Icon defaults to a flag.
type Milestone struct{ ID, Year, Title, Text, Icon string }

// HistoryOptions word the timeline.
type HistoryOptions struct{ Title, Text string }

// History is a company timeline.
func History(steps []Milestone, o HistoryOptions) ui.Element {
	if len(steps) == 0 {
		panic(fmt.Sprintf("marketing: History %q needs milestones", o.Title))
	}
	for _, m := range steps {
		if blank(m.Year) || blank(m.Title) {
			panic(fmt.Sprintf("marketing: History %q milestone %q needs a year and a title", o.Title, m.Title))
		}
	}
	kit.Unique(steps, func(m Milestone) string { return m.ID }, fmt.Sprintf("marketing: History %q", o.Title))
	return section(16).Children(func() {
		heading(always(o.Title), o.Text)
		ui.Column().Style(filled).Children(func() {
			arrive := kit.Stagger()
			for i, m := range steps {
				def(&m.Icon, "flag")
				arrive(ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(12)).Style(filled)).Children(func() {
					say(m.Year, 0.82, bold, accented, kept, line, s.TextAlign(s.End)).BaseStyle(s.Width(56), s.Padding(8, 0, 0, 0))
					ui.Column().BaseStyle(s.Width(36), s.Align(s.Center)).Style(kept).Children(func() {
						tile(m.Icon, s.Palette.Accent, 9).Style(pill, s.BorderWidth(1), s.BorderColor(s.Palette.Accent.Alpha(0.3)))
						if i < len(steps)-1 {
							ui.Box().Style(s.Width(1), s.Grow(1), s.Background(s.Palette.Border))
						}
					})
					ui.Column().BaseStyle(s.Gap(4), s.Padding(6, 0, 20, 0)).Style(flexible).Children(func() {
						say(m.Title, 0.92, bold, filled)
						if m.Text != "" {
							mute(m.Text, 0.8, filled)
						}
					})
				})
			}
		})
	})
}
