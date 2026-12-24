package media

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var thumbLook = s.Of(clip, s.BorderWidth(2), s.BorderColor(s.Transparent), s.Opacity(0.55), s.Hover(s.Opacity(0.85)),
	s.Checked(s.BorderColor(s.Palette.Accent), s.Opacity(1)))

// ThumbStripOptions tune a ThumbStrip.
type ThumbStripOptions struct {
	// Height of the main image; zero gives the default.
	Height float32
	// Item names a thumbnail by number; "Photo %d" by default.
	Item string
}

// ThumbStrip shows the image at picked by its thumbnail.
func ThumbStrip[V ui.ListValue[Photo]](label string, images V, at *ui.Signal[string], o ThumbStripOptions) ui.Element {
	all := pictures("ThumbStrip", label, images)
	shown := chosen("ThumbStrip", label, all, photoID, at, false)
	height, rtl := size("ThumbStrip", label, o.Height, 56), mirrored()
	def(&o.Item, "Photo %d")
	root := group(ui.Column(), label).BaseStyle(s.Gap(8)).Style(wide)
	pick := func(i int) {
		list := all()
		if i < 0 || i >= len(list) || list[i].ID == at.Peek() {
			return
		}
		at.Set(list[i].ID)
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("ThumbStrip", "picked", "index", i)
	}
	now := func() int { return place(all(), photoID, at.Peek()) }
	return root.Children(func() {
		ui.Box().Style(layers, wide, s.Height(height), s.Radius(kit.Radius(1)), clip, sunk).Children(func() {
			ui.DynamicOn(func() Photo {
				if i := shown(); i >= 0 {
					return all()[i]
				}
				return Photo{}
			}, func(p Photo) {
				if p.Image != nil {
					i := place(ui.Untrack(all), photoID, p.ID)
					ui.Image(p.Image).Label(fmt.Sprintf(o.Item, i+1)).Style(cell, fill, fading)
				}
			})
		})
		strip := ui.Row().Style(wide, s.Gap(kit.Space(2))).FocusGroup(ui.Horizontal)
		sideways(strip, rtl, func() { pick(now() - 1) }, func() { pick(now() + 1) })
		strip.Children(func() {
			ui.For(all, photoID, func(p Photo) {
				index := func() int { return place(all(), photoID, p.ID) }
				name := func() string { return fmt.Sprintf(o.Item, index()+1) }
				kit.Press(ui.ButtonBase().BaseStyle(center, s.Size(64, 48)).Label(name).Tooltip(name)).OnClick(func() { pick(index()) }).
					Checked(func() bool { return at.Get() == p.ID }).Style(thumbLook, s.Radius(kit.Radius(1))).
					Children(func() { shot(p.Image) })
			})
		})
	})
}
