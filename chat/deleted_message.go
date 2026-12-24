package chat

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeletedMessageOptions tune a DeletedMessage.
type DeletedMessageOptions struct {
	Text string
}

var deletedBase = s.Of(across, s.Gap(6), s.Padding(8, 12))

// DeletedMessage is a "Message deleted" placeholder; fades in.
func DeletedMessage(o DeletedMessageOptions) ui.Element {
	def(&o.Text, "Message deleted")
	root := ui.Box().BaseStyle(deletedBase).Style(hugged, muted, s.Radius(kit.Radius(2))).Role(ui.RoleStatus).Label(o.Text)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		radius := p.Theme().Radius * 2
		kit.Inside(radius, func(p *ui.Painter, r ui.Rect) { p.StrokeDashed(r, s.Palette.Border, radius, 1) })(p, r)
	})
	return kit.Arrive(root, fadingIn, 0).Children(func() {
		glyph("ban")
		ui.Text(o.Text).Style(italic, rem(0.9))
	})
}
