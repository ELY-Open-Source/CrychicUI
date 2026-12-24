package shop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Category is one storefront category tile.
type Category struct {
	ID, Name string
	Image    *ui.Bitmap
	Count    int
}

// CategoriesOptions word the count, "%d" taking it.
type CategoriesOptions struct{ Item, Items string }

var (
	tilesBase = s.Of(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(10))
	tileLook  = s.Of(s.MinWidth(0), clipped, option,
		s.Checked(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.1))))
	zooms = s.Of(ui.Animate(&ui.Transition{Animation: ui.Smooth, Pose: true}), s.GroupHover(s.Scale(1.06)))
)

// Categories shows image tiles that zoom on hover; cue Tap.
func Categories[V ui.ListValue[Category]](categories V, selected *ui.Signal[string], o CategoriesOptions) ui.Element {
	const text = "shop: Categories needs categories and a selection or -1"
	read := kit.List[Category](categories)
	if read == nil || selected == nil {
		panic(text)
	}
	def(&o.Item, "%d item")
	def(&o.Items, "%d items")
	id := func(cat Category) string { return cat.ID }
	list := listed(read, id, "shop: Categories", func(all []Category) {
		if len(all) == 0 || selected.Get() != "" && !subset([]string{selected.Get()}, column(all, id)) {
			panic(text)
		}
		for i, cat := range all {
			if cat.Name == "" || cat.Image == nil || cat.Count < 0 || repeats(all, i, func(cat Category) string { return cat.Name }) {
				panic(fmt.Sprintf("shop: Categories tile %q needs a unique name, an image and a count", cat.Name))
			}
		}
	})
	root := ui.Box().BaseStyle(tilesBase).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		stagger := kit.Stagger()
		list.each(func(id string, cat func() Category) {
			on := func() bool { return selected.Get() == id }
			name := func() string { return cat().Name }
			b := kit.Press(ui.ButtonBase().BaseStyle(s.Align(s.Stretch)).Label(name).Checked(on).Group().Style(tileLook, round()))
			b.OnClick(func() {
				if selected.Peek() == id {
					return
				}
				selected.Set(id)
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("Categories", "selected", "index", list.at(id))
			})
			stagger(b).Children(func() {
				ui.Box().Style(filled, s.AspectRatio(1.4), clipped).Children(func() {
					picture(func() *ui.Bitmap { return cat().Image }).Style(whole, zooms)
					tile(6, s.Position(s.Absolute), s.Top(kit.Space(1.5)), s.Right(kit.Space(1.5)), pill, pops(on),
						s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)).Children(func() { glyph("check", 14) })
				})
				ui.Column().BaseStyle(s.Gap(1), s.Padding(8, 10)).Style(filled).Children(func() {
					ui.Text(name).Style(bold, size(0.9), line)
					kit.Muted(func() string {
						if cat().Count == 1 {
							return fmt.Sprintf(o.Item, 1)
						}
						return fmt.Sprintf(o.Items, cat().Count)
					}).Style(size(0.75), line)
				})
			})
		})
	})
}
