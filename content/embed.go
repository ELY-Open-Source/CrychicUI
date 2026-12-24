package content

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EmbedOptions dress the frame's bar.
type EmbedOptions struct{ Icon, Host string }

// Embed frames embedded content under a titled bar.
func Embed(title string, o EmbedOptions, body func()) ui.Element {
	def(&o.Icon, "app-window")
	if blank(title) || body == nil {
		panic(fmt.Sprintf("content: Embed %q needs a title and a body", title))
	}
	return card().Style(clipped).Role(ui.RoleGroup).Label(title).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8), s.Padding(8, 12)).Style(barLook).Children(func() {
			glyph(o.Icon, 14).Style(accented)
			say(title, 0.8, bold, restLine)
			if o.Host != "" {
				say(o.Host, 0.66, mono, muted, pill, kept, line, s.Background(s.Palette.Background)).
					BaseStyle(s.Padding(1, 6), s.MaxWidth(144))
			}
		})
		ui.Column().BaseStyle(s.Padding(16)).Style(filled).Children(body)
	})
}
