package chat

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StickerOptions tune a Sticker.
type StickerOptions struct {
	// Size of the side, read once; zero gives the default.
	Size float32
}

var tilting = s.Of(hugged, ui.Animate(&ui.Transition{Animation: ui.Bouncy}), s.Hover(s.Rotate(4)))

// Sticker is a large image without a bubble; pops in.
func Sticker(label string, image *ui.Bitmap, o StickerOptions) ui.Element {
	if label == "" || image == nil {
		panic(fmt.Sprintf("chat: Sticker %q needs a label and an image", label))
	}
	size("Sticker", o.Size)
	root := ui.Box().BaseStyle(s.Size(128)).Style(tilting).Role(ui.RoleImage).Label(label)
	if o.Size > 0 {
		root.Style(s.Size(o.Size))
	}
	return kit.Arrive(root, kit.From{Scale: 0.5, Fade: 1}, 0).Children(func() {
		ui.Image(image).Style(filled, s.Height(s.Fill))
	})
}
