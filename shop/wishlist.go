package shop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WishlistOptions name the heart's two states.
type WishlistOptions struct{ Save, Saved string }

var heartLook = s.Of(kept, pill, muted, plain, s.Checked(s.Background(s.Palette.Danger.Alpha(0.12)), s.TextColor(s.Palette.Danger)))

// Wishlist is a product row with a heart; cue Toggle.
func Wishlist(p func() Product, currency string, saved *ui.Signal[bool], o WishlistOptions) ui.Element {
	now := product("Wishlist", p, func(p Product) {
		if saved == nil || currency == "" {
			panic(fmt.Sprintf("shop: Wishlist %q needs a currency and bound state", p.Name))
		}
	})
	ui.Untrack(now) // a nil saved panics before its use
	def(&o.Save, "Save")
	def(&o.Saved, "Saved")
	name := func() string { return now().Name }
	root := card(4, row, s.Gap(12), s.Padding(8)).Role(ui.RoleGroup).Label(name)
	return root.Children(func() {
		img := func() *ui.Bitmap { return now().Image }
		ui.Show(func() bool { return img() != nil }, func() { square(img, 12) })
		ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
			ui.Text(name).Style(bold, line)
			money(func() float64 { return now().Price }, currency).Style(size(0.8), muted)
		})
		words := pick(saved.Get, o.Saved, o.Save)
		b := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Size(40, 40)).Label(words).Tooltip(words).Checked(saved).Style(heartLook))
		kit.OnClick(b, sound.Toggle, func() {
			saved.Set(!saved.Peek())
			root.SetChanged()
			kit.Log("Wishlist", "saved", "value", saved.Peek())
		}).Children(func() { glyph("heart", 18).Style(hop(saved.Get, 1.2, 0)) })
	})
}
