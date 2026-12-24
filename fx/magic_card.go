package fx

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var magicLook = s.Of(s.Overflow(s.Clip), ui.Animate(&ui.Transition{Animation: ui.Smooth, Colors: true}))

// MagicCard is a card whose glow follows the pointer.
func MagicCard(content func()) ui.Element {
	if content == nil {
		panic("fx: MagicCard needs content")
	}
	c := ui.Current()
	root := kit.Card().BaseStyle(s.Padding(16)).Style(magicLook, s.Dynamic(func() s.Attr {
		t := c.Theme()
		return s.Hover(s.BorderColor(mix(t, t.Border, t.Accent, 0.6)))
	}))
	return follow(root, 24, 0.3).Children(content)
}
