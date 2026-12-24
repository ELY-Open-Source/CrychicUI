package button

import (
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShortcutButton shows keys and fires on click or shortcut.
func ShortcutButton[L ui.StringValue](label L, mods ui.Modifiers, key ui.Key, keys []string, onClick func()) ui.Element {
	if blank(label) || len(keys) == 0 {
		panic("button: ShortcutButton needs a label and keys")
	}
	needs("ShortcutButton", label, "onClick", onClick)
	fire := func() {
		sound.Play(sound.Tap)
		kit.Log("ShortcutButton", "activated")
		onClick()
	}
	b := textBase("ShortcutButton", label).Style(surface).OnClick(fire)
	// Only a Painter tells what an ancestor turned off.
	off := false
	b.Draw(func(p *ui.Painter, _ ui.Rect) { off = p.Disabled() })
	ui.Shortcut(mods, key, func() {
		if !off {
			fire()
		}
	})
	return b.Children(func() {
		words(label)
		kit.Muted(strings.Join(keys, "+")).BaseStyle(badgeBase).Style(badgeLook, s.TextColor(s.Palette.Accent))
	})
}
