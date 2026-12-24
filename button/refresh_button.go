package button

import (
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// RefreshButton spins its icon while refreshing.
func RefreshButton[L ui.StringValue, B ui.BoolValue](label L, refreshing B, onClick func()) ui.Element {
	b := textBase("RefreshButton", label).Style(surface)
	needs("RefreshButton", label, "refreshing", refreshing)
	needs("RefreshButton", label, "onClick", onClick)
	return b.OnClick(func() {
		sound.Play(sound.Tap)
		onClick()
	}).Children(func() {
		glyph("refresh-cw").Style(spinning(flag(refreshing)))
		words(label)
	})
}
