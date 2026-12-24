package media

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var paperShadow = s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: kit.Shade(0.12)})

// ImageStackOptions tune an ImageStack.
type ImageStackOptions struct {
	// Size is a card's width; zero gives the default.
	Size float32
}

// ImageStack fans images; a click brings the next forward.
func ImageStack[V ui.ListValue[Photo]](label string, images V, top *ui.Signal[string], o ImageStackOptions) ui.Element {
	all := pictures("ImageStack", label, images)
	shown := chosen("ImageStack", label, all, photoID, top, false)
	side, reach := size("ImageStack", label, o.Size, 40), kit.Space(5)
	root := kit.Press(ui.ButtonBase().BaseStyle(center, s.Padding(32, 56)).Label(label))
	root.OnClick(func() {
		list := all()
		if len(list) < 2 {
			return
		}
		to := (place(list, photoID, top.Peek()) + 1) % len(list)
		top.Set(list[to].ID)
		root.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("ImageStack", "cycled", "index", to)
	})
	return root.Children(func() {
		ui.Box().Style(s.Columns(s.Tracks(s.Fr(1)))).Children(func() {
			ui.For(all, photoID, func(p Photo) {
				depth := func() int {
					n := max(1, len(all()))
					return (place(all(), photoID, p.ID) - shown() + n) % n
				}
				ui.Box().Style(cell, s.Width(side), s.Height(times(side, 0.75)), s.Radius(kit.Radius(1)), clip, edged, sunk, paperShadow, snappy,
					s.ZIndex(func() int { return -depth() }),
					s.Pose(func() s.Transform {
						k := depth()
						fan := float32((k + 1) / 2)
						if k%2 == 1 {
							fan = -fan
						}
						return s.Transform{Rotate: fan * 6, X: fan * reach(), Scale: 1 - float32(k)*0.04}
					})).Children(func() { shot(p.Image) })
			})
		})
	})
}
