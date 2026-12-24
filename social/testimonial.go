package social

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Testimonial shows a quote, name, and role.
func Testimonial(quote, name, role string) ui.Element {
	if quote == "" || name == "" || role == "" {
		panic(fmt.Sprintf("social: Testimonial %q needs quote, name and role", name))
	}
	return card(s.Gap(12), s.Padding(16)).Children(func() {
		mark := ui.Box().BaseStyle(centered, s.Size(40)).Style(round, s.Background(s.Palette.Accent.Alpha(0.12)), accented)
		turn(mark, -20, 0.5, 1).Children(func() { glyph("quote", 20) })
		ui.Text(quote).Style(size(1.02), filled)
		ui.Box().BaseStyle(across, s.Gap(10), s.Padding(12, 0, 0, 0)).Style(filled, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).
			Children(func() {
				avatar(always(User{ID: name, Name: name}), 10)
				ui.Column().Style(flexible).Children(func() {
					ui.Text(name).Style(size(0.88), bold, fullLine)
					kit.Muted(role).Style(size(0.75), fullLine)
				})
			})
	})
}
