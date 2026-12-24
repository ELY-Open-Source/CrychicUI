package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var pullBase = s.Of(s.Align(s.Center), s.Gap(12))

// PullQuote is large centered quoted text fading up.
func PullQuote[Q, A ui.StringValue](quote Q, attribution A) ui.Element {
	need("PullQuote", "", "quote", quote)
	need("PullQuote", quote, "attribution", attribution)
	root := ui.Column().BaseStyle(pullBase).Style(filled).Children(func() {
		ui.Text(quote).Style(s.FontSize(kit.Rem(1.5)), s.TextAlign(s.Center))
		kit.Muted(attribution)
	})
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0)
}
