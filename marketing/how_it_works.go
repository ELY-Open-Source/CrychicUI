package marketing

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HowStep is one numbered step.
type HowStep struct{ ID, Title, Text, Icon string }

// HowItWorksOptions word the section.
type HowItWorksOptions struct{ Title, Text string }

// HowItWorks shows two to six numbered steps.
func HowItWorks(steps []HowStep, o HowItWorksOptions) ui.Element {
	if len(steps) < 2 || len(steps) > 6 {
		panic(fmt.Sprintf("marketing: HowItWorks %q needs 2 to 6 steps, got %d", o.Title, len(steps)))
	}
	for _, st := range steps {
		if blank(st.Icon) {
			panic(fmt.Sprintf("marketing: HowItWorks step %q needs an icon", st.Title))
		}
	}
	distinct("HowItWorks", o.Title, steps, func(st HowStep) string { return st.Title }, func(st HowStep) string { return st.ID })
	return section(16).Children(func() {
		heading(always(o.Title), o.Text)
		ui.Box().BaseStyle(wrapping, s.Gap(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			for i, st := range steps {
				cell := surface(s.Gap(10), s.Padding(16)).Style(s.Width(s.Auto), flexible, s.Basis(kit.Space(40)))
				arrive(cell).Children(func() {
					ui.Box().BaseStyle(apart).Style(filled).Children(func() {
						n := ui.Box().BaseStyle(centered, s.Size(32, 32)).
							Style(kept, pill, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
						kit.Arrive(n, kit.From{Scale: 0.4, Fade: 1}, time.Duration(i)*90*time.Millisecond+150*time.Millisecond).
							Children(func() { say(strconv.Itoa(i+1), 0.86, bold) })
						glyph(st.Icon, 18).Style(muted)
					})
					say(st.Title, 0.92, bold, filled)
					if st.Text != "" {
						mute(st.Text, 0.8, filled)
					}
				})
			}
		})
	})
}
