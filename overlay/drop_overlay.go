package overlay

import (
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DropOverlayOptions tune a DropOverlay.
type DropOverlayOptions struct {
	// Text shows on the veil.
	Text string
}

// bob lifts the arrow and lets it down again.
var bob = []ui.Keyframe{{}, {At: 600 * time.Millisecond, Value: -4, Ease: ui.EaseInOut}, {At: 1200 * time.Millisecond, Ease: ui.EaseInOut}}

// DropOverlay veils content while files drag over it.
func DropOverlay(files *ui.Signal[[]string], o DropOverlayOptions, content func()) ui.Element {
	if files == nil || content == nil {
		panic("overlay: DropOverlay needs files and content")
	}
	def(&o.Text, "Drop files here")
	c, dragged := ui.Current(), ui.NewSignal(false)
	root := ui.Box()
	root.OnFileDragOver(dragged.Set).OnFileDrop(func(got []string) {
		if len(got) == 0 {
			return
		}
		files.Set(slices.Clone(got))
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("DropOverlay", "dropped", "count", len(got))
	})
	moved(dragged.Get, "DropOverlay")
	faint := func() s.Color {
		t := c.Theme()
		return t.Resolve(t.Background).Mix(t.Resolve(t.Accent), 0.1)
	}
	return root.Children(func() {
		cover(dragged.Get, sharp, content, func() {
			ui.Column().BaseStyle(veilBase).Style(filled, s.Height(s.Fill), s.Radius(kit.Radius(1)), s.Background(faint), s.BorderWidth(1),
				s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Accent)).Children(func() {
				glyph("upload").Style(ui.LivePose(ui.AnimatedPose{Y: ui.Keyframes(bob, ui.KeyframeOptions{Repeat: ui.RepeatForever})}))
				ui.Text(o.Text).Style(bold)
			})
		})
	})
}
