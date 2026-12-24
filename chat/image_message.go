package chat

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/overlay"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageMessageOptions tune an ImageMessage.
type ImageMessageOptions struct {
	// Width of the thumbnail, read once; zero gives the default.
	Width              float32
	Back, Forth, Close string
}

var (
	thumbBase = s.Of(kept, s.Width(240))
	thumbLook = s.Of(hugged, bordered, s.Overflow(s.Clip))
)

// ImageMessage is an image bubble that opens large.
func ImageMessage(label string, image *ui.Bitmap, open *ui.Signal[bool], o ImageMessageOptions) ui.Element {
	if label == "" || image == nil || open == nil {
		panic(fmt.Sprintf("chat: ImageMessage %q needs a label, an image and open", label))
	}
	size("ImageMessage", o.Width)
	w, h := image.Size()
	root := pressable(thumbBase, label, thumbLook, s.Radius(kit.Radius(2))).Group()
	if o.Width > 0 {
		root.Style(s.Width(o.Width))
	}
	moved := func(on bool, cue sound.Cue) {
		root.SetChanged()
		sound.Play(cue)
		kit.Log("ImageMessage", "open", "on", on)
	}
	root.OnClick(func() {
		if !open.Peek() {
			open.Set(true)
			moved(true, sound.Open)
		}
	})
	return kit.Arrive(root, rising, 0).Children(func() {
		// Images keep their natural height; the box holds the ratio.
		ui.Box().Style(filled, s.AspectRatio(float32(w)/float32(h))).Children(func() {
			ui.Image(image).Fit(ui.Cover).Style(filled, s.Height(s.Fill), snappy, s.GroupHover(s.Scale(1.04)))
		})
		overlay.Lightbox(label, []overlay.Photo{{ID: label, Image: image}}, ui.NewSignal(label), open, overlay.LightboxOptions{
			Back: o.Back, Forth: o.Forth, Close: o.Close, OnClose: func() { moved(false, sound.Close) }})
	})
}
