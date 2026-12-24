package shop

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProductImage is one gallery picture.
type ProductImage struct {
	ID    string
	Image *ui.Bitmap
}

// ProductGalleryOptions word the gallery; Item takes the number.
type ProductGalleryOptions struct {
	Item, Previous, Next string
}

var (
	fades = s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 220 * time.Millisecond}, Opacity: true}),
		s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
	arrowLook = s.Of(kept, pill, s.Background(s.Palette.Background.Alpha(0.75)), s.Hover(s.Background(s.Palette.Background)),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.08)}))
	arrowsBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(0, 8))
	thumbLook  = s.Of(kept, clipped, s.BorderColor(s.Palette.Accent.Alpha(0)), s.Checked(s.BorderColor(s.Palette.Accent)))
	// dims lets a thumb keep its arrival fade.
	dims = s.Of(eased, s.Opacity(0.6), s.GroupHover(s.Opacity(1)))
)

// ProductGallery shows a main image over thumbnails; cue Select.
func ProductGallery[V ui.ListValue[ProductImage]](images V, selected *ui.Signal[string], o ProductGalleryOptions) ui.Element {
	read := kit.List[ProductImage](images)
	refuse := func(at, n int) {
		panic(fmt.Sprintf("shop: ProductGallery needs images and a selection, got %d of %d", at, n))
	}
	if read == nil || selected == nil {
		refuse(-1, 0)
	}
	def(&o.Item, "Image %d")
	def(&o.Previous, "Previous image")
	def(&o.Next, "Next image")
	id := func(it ProductImage) string { return it.ID }
	list := listed(read, id, "shop: ProductGallery", func(all []ProductImage) {
		if !subset([]string{selected.Get()}, column(all, id)) {
			refuse(-1, len(all))
		}
		for _, it := range all {
			if it.Image == nil {
				panic("shop: ProductGallery images must not be nil")
			}
		}
	})
	at := func() int { return list.place(selected.Get())() }
	root := ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleGroup)
	choose := func(id, event string) {
		selected.Set(id)
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("ProductGallery", event, "index", list.at(id))
	}
	return root.Children(func() {
		ui.Box().Style(single, filled, round(), clipped, s.Background(s.Palette.Surface)).Children(func() {
			// Keyed by image: the new one fades over the old.
			ui.DynamicOn(selected.Get, func(id string) {
				var last *ui.Bitmap
				picture(func() *ui.Bitmap {
					if it, ok := list.find(id); ok {
						last = it.Image
					}
					return last
				}).Style(cell, framed(4.0/3), fades)
			})
			ui.Row().BaseStyle(arrowsBase).Style(cell, filled, s.AlignSelf(s.Center)).Children(func() {
				var prev, next ui.Element
				arrow := func(name, mark, event string, by int, off func() bool, other *ui.Element) ui.Element {
					b := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Size(36, 36)).Label(name).Tooltip(name).Disabled(off).Style(arrowLook))
					return b.OnClick(func() {
						choose(list.all.Peek()[list.at(selected.Peek())+by].ID, event)
						// An arrow that turns off hands its focus on.
						if off() && b.Focused() {
							other.Focus()
						}
					}).Children(func() { glyph(mark, 16) })
				}
				prev = arrow(o.Previous, "chevron-left", "previous", -1, func() bool { return at() <= 0 }, &next)
				next = arrow(o.Next, "chevron-right", "next", 1, func() bool { return at() >= list.count()-1 }, &prev)
			})
			kit.Numeric(func() string { return strconv.Itoa(at()+1) + " / " + strconv.Itoa(list.count()) }).
				BaseStyle(s.Margin(8), s.Padding(2, 8)).
				Style(cell, s.AlignSelf(s.End), s.JustifySelf(s.End), size(0.7), bold, pill, s.Background(s.Palette.Background.Alpha(0.85)))
		})
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), filled).Children(func() {
			ui.Row().BaseStyle(row, s.Gap(8), s.Padding(0, 0, 4, 0)).Style(kept).FocusGroup(ui.Horizontal).Children(func() {
				stagger := kit.Stagger()
				list.each(func(id string, it func() ProductImage) {
					on := func() bool { return selected.Get() == id }
					b := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Size(56, 56)).Checked(on).Group().
						Label(func() string { return fmt.Sprintf(o.Item, list.place(id)()+1) }).
						Style(thumbLook, round(), s.BorderWidth(kit.Space(0.5))))
					b.OnClick(func() {
						if selected.Peek() != id {
							choose(id, "selected")
						}
					})
					stagger(b).Children(func() {
						picture(func() *ui.Bitmap { return it().Image }).Style(whole, dims, s.When(on, s.Opacity(1)))
					})
				})
			})
		})
	})
}
