package content

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AdmonitionKind is the tone of a callout.
type AdmonitionKind int

// Callout tones.
const (
	Note AdmonitionKind = iota
	Tip
	Warning
	Danger
)

// AdmonitionOptions name the kinds; they title untitled blocks.
type AdmonitionOptions struct{ Kinds [4]string }

// Admonition is a note, tip, warning or danger block.
func Admonition(kind AdmonitionKind, title, text string, o AdmonitionOptions) ui.Element {
	for i, d := range [4]string{"Note", "Tip", "Warning", "Danger"} {
		def(&o.Kinds[i], d)
	}
	if kind < Note || kind > Danger || blank(text) {
		panic(fmt.Sprintf("content: Admonition %q needs a known kind and text", title))
	}
	def(&title, o.Kinds[kind])
	ink := [4]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}[kind]
	mark := [4]string{"info", "lightbulb", "triangle-alert", "octagon-alert"}[kind]
	root := ui.Box().BaseStyle(topped, s.Gap(12), s.Padding(14, 16)).
		Style(filled, rounded(1), s.Background(ink.Alpha(0.08)), leftEdge(ink)).Role(ui.RoleGroup).Label(title)
	return kit.Arrive(root, sliding, 0).Children(func() {
		kit.Arrive(glyph(mark, 18).Style(s.TextColor(ink), s.AlignSelf(s.Start)), kit.From{Scale: 0.6, Fade: 1}, 120*time.Millisecond)
		ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
			say(title, 0.86, bold, filled, s.TextColor(ink))
			say(text, 0.84, filled, s.LineHeight(1.55))
		})
	})
}
