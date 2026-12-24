package media

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var dotLook = s.Of(pill, ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Size: true}),
	s.Background(s.Palette.Border), s.Checked(s.Background(s.Palette.Accent)))

// CarouselOptions tune a Carousel.
type CarouselOptions struct {
	// Height of a slide; zero gives the default.
	Height float32
	// Slide names a dot by number; "Slide %d" by default.
	Slide, Back, Forth string
}

// Carousel springs between slides; arrows, dots, keys, drags.
func Carousel[T any, K comparable](label string, items []T, key func(T) K, at *ui.Signal[K], slide func(item T), o CarouselOptions) ui.Element {
	if label == "" || len(items) == 0 || slide == nil {
		panic(fmt.Sprintf("media: Carousel %q needs a label, slides and a builder", label))
	}
	shown, last := slides("Carousel", label, items, key, at), len(items)-1
	height := size("Carousel", label, o.Height, 48)
	def(&o.Slide, "Slide %d")
	def(&o.Back, "Previous")
	def(&o.Forth, "Next")
	root := ui.Column().BaseStyle(s.Gap(12)).Style(wide)
	now := func() int { return place(items, key, at.Peek()) }
	turn := func(to int) {
		if to < 0 || to > last || to == now() {
			return
		}
		at.Set(key(items[to]))
		root.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("Carousel", "shown", "index", to)
	}
	prev, next := func() { turn(now() - 1) }, func() { turn(now() + 1) }
	rtl := mirrored()
	step := func() int {
		if rtl() {
			return -1
		}
		return 1
	}
	return root.Children(func() {
		view := group(ui.Box(), label).Focusable().Style(layers, wide, s.Height(height), s.Radius(kit.Radius(1)), clip, sunk)
		pulled := ui.NewSignal(float32(0))
		dragged(view, func(dx, _ float32) { pulled.Set(pulled.Peek() + dx) }, func() {
			far, w := pulled.Peek(), view.LayoutBounds().W
			pulled.Set(0)
			switch {
			case far < -w/5:
				turn(now() + step())
			case far > w/5:
				turn(now() - step())
			}
		})
		sideways(view, rtl, prev, next)
		spot := ui.AnimateTo(func() float32 { return -float32(step() * shown()) }, ui.Bouncy)
		drag := ui.AnimateTo(pulled.Get, ui.Bouncy)
		view.Children(func() {
			ui.Row().Style(cell, fill, s.Align(s.Stretch), ui.LivePose(func() s.Transform {
				return s.Transform{X: drag.Get(), XPercent: 100 * spot.Get()}
			})).Children(func() {
				for _, it := range items {
					ui.Box().Style(fill, s.NoShrink(true)).Children(func() { slide(it) })
				}
			})
			back, forth := ends(rtl)
			arrow := func(name string, icon func() string, side s.Attr, off func() bool, fn func()) {
				unless(round(name, kit.Space(9), icon), off).OnClick(fn).
					Style(plate, absolute, s.Top(s.Percent(50)), s.MarginTop(kit.Space(-4.5)), side)
			}
			arrow(o.Back, back, s.InsetStart(kit.Space(2)), func() bool { return shown() == 0 }, prev)
			arrow(o.Forth, forth, s.InsetEnd(kit.Space(2)), func() bool { return shown() == last }, next)
		})
		ui.Row().Style(wide, s.Justify(s.Center), s.Gap(kit.Space(1.5))).Children(func() {
			for i := range items {
				name, on := fmt.Sprintf(o.Slide, i+1), func() bool { return shown() == i }
				long, short := kit.Space(6), kit.Space(2)
				ui.ButtonBase().BaseStyle(center, s.Height(8)).Label(name).Tooltip(name).Checked(on).OnClick(func() { turn(i) }).
					Style(dotLook, s.Width(func() float32 {
						if on() {
							return long()
						}
						return short()
					}))
			}
		})
	})
}
