package chat

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	fileBase = s.Of(across, kept, s.Gap(8), s.Padding(8, 12))
	fileLook = s.Of(hugged, bordered, surface, hovering)
	tileBase = s.Of(centered, s.Size(32))
	tileLook = s.Of(kept, accent, s.Background(s.Palette.Accent.Alpha(0.12)))
)

// Attachment is a file chip showing its size.
func Attachment(name string, bytes func() int64, onOpen func()) ui.Element {
	bad := fmt.Sprintf("chat: Attachment %q needs a name and a size", name)
	if name == "" || bytes == nil {
		panic(bad)
	}
	need(fmt.Sprintf("Attachment %q", name), "onOpen", onOpen)
	weight := valid(bytes, func(n int64) {
		if n < 0 {
			panic(bad)
		}
	})
	root := kit.Arrive(pressable(fileBase, name, fileLook, rounded()), rising, 0)
	return kit.OnClick(root, sound.Tap, func() {
		kit.Log("Attachment", "opened", "bytes", weight.Peek())
		onOpen()
	}).Children(func() {
		ui.Box().BaseStyle(tileBase).Style(tileLook, rounded()).Children(func() { glyph("file") })
		ui.Column().Children(func() {
			ui.Text(name).Style(bold, oneLine)
			typography.Bytes(weight.Get).Style(muted, rem(0.8))
		})
	})
}
