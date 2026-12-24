package shop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SellerOptions word the card; Meta sits under the rating.
type SellerOptions struct {
	Follow, Following, Meta string
	Verified                bool
	// Image follows; nil shows initials.
	Image func() *ui.Bitmap
}

var followLook = s.Of(kept, pill, solid, s.BorderWidth(1), s.BorderColor(s.Palette.Accent), s.Checked(s.Background(s.Palette.Background),
	s.BorderColor(s.Palette.Border), s.TextColor(s.Palette.Text)))

// Seller shows avatar, rating and a follow pill; cue Toggle.
func Seller[V ui.FloatValue](name string, rating V, followed *ui.Signal[bool], o SellerOptions) ui.Element {
	text := fmt.Sprintf("shop: Seller %q needs a rating in [0,5] and bound state", name)
	read := num(rating)
	if name == "" || read == nil || followed == nil {
		panic(text)
	}
	def(&o.Follow, "Follow")
	def(&o.Following, "Following")
	score := valid(read, func(v float64) {
		if !(v >= 0 && v <= 5) {
			panic(text)
		}
	})
	root := card(4, row, s.Gap(12), s.Padding(12)).Role(ui.RoleGroup)
	return root.Children(func() {
		avatar(always(name), o.Image, 12)
		ui.Column().BaseStyle(s.Gap(3)).Style(rest).Children(func() {
			ui.Row().BaseStyle(row, s.Gap(4)).Style(filled).Children(func() {
				ui.Text(name).Style(bold, s.MinWidth(0), s.SingleLine(true))
				if o.Verified {
					glyph("badge-check", 16).Style(s.TextColor(s.Palette.Accent))
				}
			})
			ui.Row().BaseStyle(row, s.Gap(6)).Children(func() {
				stars(score, 3)
				kit.Numeric(func() string { return fmt.Sprintf("%.1f", score()) }).Style(size(0.75), bold, kept)
			})
			if o.Meta != "" {
				kit.Muted(o.Meta).Style(size(0.75), filled)
			}
		})
		words := pick(followed.Get, o.Following, o.Follow)
		over := ui.NewSignal(false)
		b := kit.Press(ui.ButtonBase().BaseStyle(middle).Label(words).Checked(followed).Style(followLook,
			s.When(func() bool { return over.Get() && followed.Get() }, s.Checked(s.Background(s.Palette.SurfaceHover)))).OnHover(over.Set))
		kit.OnClick(b, sound.Toggle, func() {
			followed.Set(!followed.Peek())
			root.SetChanged()
			kit.Log("Seller", "followed", "value", followed.Peek())
		}).Children(func() {
			ui.Row().BaseStyle(row, s.Gap(6), s.Padding(6, 12)).Children(func() {
				swap(pick(followed.Get, "user-check", "user-plus"), 14)
				ui.Text(words).ContentTransition(ui.ContentTransition{}).Style(size(0.85), bold, kept)
			})
		})
	})
}
