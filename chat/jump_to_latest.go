package chat

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// JumpToLatestOptions word the count, "%d" taking it.
type JumpToLatestOptions struct {
	One, Many string
}

var jumpBase = s.Of(across, kept, s.Gap(6), s.Padding(6, 12))

// JumpToLatest is a pill with a count after scrolling up.
func JumpToLatest(count func() int, onJump func(), o JumpToLatestOptions) ui.Element {
	const bad = "chat: JumpToLatest needs a count from zero"
	if count == nil {
		panic(bad)
	}
	need("JumpToLatest", "onJump", onJump)
	fresh := valid(count, func(n int) {
		if n < 0 {
			panic(bad)
		}
	})
	def(&o.One, "%d new message")
	def(&o.Many, "%d new messages")
	word := pick(func() bool { return fresh.Get() == 1 }, o.One, o.Many)
	label := func() string { return sprintf(word(), fresh.Get()) }
	root := ui.Box().Style(hugged)
	return root.Children(func() {
		ui.Show(func() bool { return fresh.Get() > 0 }, func() {
			b := kit.Arrive(pressable(jumpBase, label, pill, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)), kit.From{Scale: 0.8, Fade: 1}, 0)
			kit.OnClick(b, sound.Tap, func() {
				root.SetChanged()
				kit.Log("JumpToLatest", "jumped", "count", fresh.Peek())
				onJump()
			}).Children(func() {
				glyph("arrow-down")
				kit.Numeric(label).Style(bold, oneLine, rem(0.9))
			})
		})
	})
}
