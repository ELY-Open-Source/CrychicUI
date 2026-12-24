package button

import (
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LoadingButton shows a spinner and takes no clicks while busy.
func LoadingButton[L ui.StringValue, B ui.BoolValue](label L, busy B, onClick func()) ui.Element {
	b := textBase("LoadingButton", label).Style(surface, resizing)
	needs("LoadingButton", label, "busy", busy)
	needs("LoadingButton", label, "onClick", onClick)
	loading := ui.NewMemo(flag(busy))
	return b.Style(s.When(loading, faded)).Busy(loading).OnClick(func() {
		if loading.Peek() {
			return
		}
		sound.Play(sound.Tap)
		onClick()
	}).Children(func() {
		ui.Show(loading, func() { glyph("loader-circle").Style(spinning(loading.Get)) })
		words(label)
	})
}
