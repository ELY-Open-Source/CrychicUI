package chat

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThreadOptions tune a Thread.
type ThreadOptions struct {
	// One and Many word the count, "%d" taking it.
	One, Many string
}

var (
	threadBase = s.Of(across, kept, s.Gap(6), s.Padding(4, 8))
	threadLook = s.Of(hugged, blushing, s.Checked(s.Background(s.Palette.Accent.Alpha(0.12))))
)

// Thread shows a reply count that opens a side thread.
func Thread(replies func() int, open *ui.Signal[bool], o ThreadOptions) ui.Element {
	const bad = "chat: Thread needs a reply count and open"
	if replies == nil || open == nil {
		panic(bad)
	}
	count := valid(replies, func(n int) {
		if n < 0 {
			panic(bad)
		}
	})
	def(&o.One, "%d reply")
	def(&o.Many, "%d replies")
	word := pick(func() bool { return count.Get() == 1 }, o.One, o.Many)
	label := func() string { return sprintf(word(), count.Get()) }
	root := pressable(threadBase, label, threadLook, rounded()).Checked(open)
	return root.OnClick(func() {
		open.Set(!open.Peek())
		root.SetChanged()
		sound.Play(pick(open.Peek, sound.Open, sound.Close)())
		kit.Log("Thread", "open", "on", open.Peek())
	}).Children(func() {
		glyph("message-circle")
		kit.Numeric(label).Style(bold, oneLine, rem(0.9))
		glyph("chevron-right").Style(snappy, s.When(open, s.Rotate(90)))
	})
}
