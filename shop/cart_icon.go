package shop

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CartIconOptions name the cart; Items words the count aloud.
type CartIconOptions struct{ Label, Items string }

// bumpTime is how long a new count enlarges the badge.
const bumpTime = 120 * time.Millisecond

var (
	badgeBase = s.Of(middle, s.MinWidth(20), s.Height(20), s.Padding(0, 5))
	badgeLook = s.Of(cell, hug, s.JustifySelf(s.End), pill, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
		s.BorderColor(s.Palette.Background), s.Exit(s.Scale(0.9), s.Opacity(0)), ui.Animate(&ui.Transition{Animation: ui.Bouncy}))
)

// CartIcon is a bag whose count badge rolls and bumps.
func CartIcon(count func() int, o CartIconOptions) ui.Element {
	if count == nil {
		panic("shop: CartIcon requires non-nil count")
	}
	def(&o.Label, "Cart")
	def(&o.Items, "%s, %d items")
	n := valid(count, func(v int) {
		if v < 0 {
			panic(fmt.Sprintf("shop: CartIcon count %d must not be negative", v))
		}
	})
	last := ui.Untrack(n)
	big, bump := pulse(bumpTime)
	ui.Watch(n, func(v, _ int) {
		if v != last {
			last = v
			bump()
		}
	})
	root := ui.Box().BaseStyle(single, s.Size(44, 44)).Style(hug).Role(ui.RoleGroup)
	return root.Label(func() string { return fmt.Sprintf(o.Items, o.Label, n()) }).Children(func() {
		tile(10, cell, s.AlignSelf(s.End), pill, s.Background(s.Palette.Surface)).Children(func() { glyph("shopping-bag", 20) })
		ui.Show(func() bool { return n() > 0 }, func() {
			badge := ui.Box().BaseStyle(badgeBase).Style(badgeLook, s.BorderWidth(kit.Space(0.5)), s.When(big, s.Scale(1.35)))
			kit.Arrive(badge, kit.From{Scale: 0.6, Fade: 1}, 0).Children(func() {
				shown := ""
				kit.Numeric(func() string {
					// An emptied badge leaves with its last count.
					switch v := n(); {
					case v > 99:
						shown = "99+"
					case v > 0:
						shown = strconv.Itoa(v)
					}
					return shown
				}).Style(size(0.65), bold, kept)
			})
		})
	})
}
