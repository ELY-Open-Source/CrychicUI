package files

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageFile pairs a file with its thumbnail.
type ImageFile struct {
	Item  FileItem
	Image *ui.Bitmap
}

var badgeLook = s.Of(round, s.Position(s.Absolute), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))

// ImageFiles shows selectable thumbnails with names; cue Select.
func ImageFiles[V ui.ListValue[ImageFile]](label string, images V, selected *ui.Signal[string]) ui.Element {
	bad := fmt.Sprintf("files: ImageFiles %q needs images and a selection or -1", label)
	all := follow("ImageFiles", label, bad, images, func(it ImageFile) string { return it.Item.ID }, func(now []ImageFile) {
		list := make([]FileItem, len(now))
		for i, img := range now {
			validFile("ImageFiles", img.Item)
			if img.Image == nil {
				panic(fmt.Sprintf("files: ImageFiles %q needs bitmap data for %q", label, img.Item.Name))
			}
			list[i] = img.Item
		}
		unique("ImageFiles", label, list)
	})
	oneOf(all, selected, bad)
	root, stagger := ui.Box().BaseStyle(gridBase).Style(gridLook).FocusGroup(ui.Horizontal).Role(ui.RoleList).Label(label), kit.Stagger()
	return root.Children(func() {
		rows(all, func(id string, now *ui.Memo[ImageFile]) {
			on, name := is(selected, id), func() string { return now.Get().Item.Name }
			tile := ui.ButtonBase().Label(name).Checked(on).BaseStyle(s.Direction(s.Vertical), whole, s.Gap(6), s.Padding(4)).
				Style(boxLook, s.MinWidth(0), s.Radius(kit.Radius(1)))
			pick(root, tile, selected, id, sound.Select, func() { kit.Log("ImageFiles", "selected", "index", all.Peek().place(id)) })
			stagger(kit.Lift(kit.Press(tile))).Children(func() {
				ui.Box().Style(filled, s.AspectRatio(4.0/3)).Children(func() {
					ui.Image(func() ui.ImageSource { return now.Get().Image }).Fit(ui.Cover).
						Style(filled, s.Height(s.Fill), s.Radius(kit.Radius(1)))
					k := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
					ui.Box().BaseStyle(center, s.Size(20, 20)).Style(badgeLook, s.Top(kit.Space(1.5)), s.Right(kit.Space(1.5)),
						s.Scale(k.Get), s.Opacity(func() float32 { return min(1, k.Get()) })).Children(func() { mark("check", 12) })
				})
				ui.Column().BaseStyle(s.Padding(0, 4, 4, 4)).Style(filled).Children(func() {
					text(name, 0.8, bold, filled, single)
					sizeText(func() int64 { return now.Get().Item.Size }, 0.7)
				})
			})
		})
	})
}
