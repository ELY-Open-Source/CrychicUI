package social

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var cellLook = s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(0))

// MediaPost shows an image grid of up to four.
func MediaPost(images []ui.ImageSource) ui.Element {
	if len(images) == 0 || len(images) > 4 {
		panic(fmt.Sprintf("social: MediaPost needs one to four images, got %d", len(images)))
	}
	for i, image := range images {
		if image == nil {
			panic(fmt.Sprintf("social: MediaPost image %d is nil", i))
		}
	}
	lane := func(axis s.Axis) s.Attr { return s.Of(s.Direction(axis), s.Align(s.Stretch), s.Gap(4)) }
	root := ui.Box().BaseStyle(lane(s.Horizontal)).Style(filled, s.AspectRatio(16.0/10), s.Radius(kit.Radius(1)), clipped).Role(ui.RoleGroup)
	return root.Children(func() {
		arrive := kit.Stagger()
		cells := func(from, to int) {
			for _, image := range images[from:to] {
				arrive(ui.Box().Style(cellLook, clipped, s.Background(s.Palette.SurfaceHover))).Children(func() { cover(always(image)) })
			}
		}
		group := func(axis s.Axis, content func()) { ui.Box().BaseStyle(lane(axis)).Style(cellLook).Children(content) }
		switch len(images) {
		case 1, 2:
			cells(0, len(images))
		case 3:
			cells(0, 1)
			group(s.Vertical, func() { cells(1, 3) })
		case 4:
			group(s.Vertical, func() {
				group(s.Horizontal, func() { cells(0, 2) })
				group(s.Horizontal, func() { cells(2, 4) })
			})
		}
	})
}
