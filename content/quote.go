package content

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuoteOptions add the speaker's role and the work cited.
type QuoteOptions struct{ Role, Cite string }

// Quote is a pull quote with its source.
func Quote(text, source string, o QuoteOptions) ui.Element {
	if blank(text) || blank(source) {
		panic(fmt.Sprintf("content: Quote by %q needs text and a source", source))
	}
	root := ui.Column().BaseStyle(s.Gap(12), s.Padding(8, 8, 8, 20)).Style(filled, leftEdge(s.Palette.Accent.Alpha(0.5))).Role(ui.RoleGroup)
	return kit.Arrive(root, sliding, 0).Children(func() {
		kit.Arrive(glyph("quote", 24).Style(accented, s.AlignSelf(s.Start)), kit.From{Scale: 0.5, Fade: 1}, 100*time.Millisecond)
		say(text, 1.1, filled, s.LineHeight(1.5))
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			ui.Box().BaseStyle(s.Width(20)).Style(kept, s.Height(1), s.Background(s.Palette.TextMuted))
			ui.Column().BaseStyle(s.Gap(1)).Style(flexible).Children(func() {
				say(source, 0.84, bold, fullLine)
				meta(o.Role, o.Cite)
			})
		})
	})
}
