package shop

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AddToCartOptions word the button and its brief confirmation.
type AddToCartOptions struct{ Label, Added string }

// flightTime is how long the dot and check last.
const flightTime = 900 * time.Millisecond

var addBase = s.Of(middle, s.Padding(8, 16))

// AddToCart adds with a flying dot and check; cue Pop.
func AddToCart(label string, onAdd func(), o AddToCartOptions) ui.Element {
	if label == "" || onAdd == nil {
		panic(fmt.Sprintf("shop: AddToCart %q needs a label and state", label))
	}
	def(&o.Label, "Add to cart")
	def(&o.Added, "Added")
	times := ui.NewSignal(0)
	flying, launch := pulse(flightTime)
	return ui.Box().Style(single, hug).Children(func() {
		b := kit.Press(ui.ButtonBase().BaseStyle(addBase).Label(label).Style(cell, round(), solid, s.When(flying, done)))
		b.OnClick(func() {
			times.Set(times.Peek() + 1)
			launch()
			sound.Play(sound.Pop)
			kit.Log("AddToCart", "added", "times", times.Peek())
			onAdd()
		}).Children(func() {
			ui.Row().BaseStyle(row, s.Gap(6)).Children(func() {
				swap(pick(flying.Get, "check", "shopping-bag"), 16)
				ui.Text(pick(flying.Get, o.Added, o.Label)).ContentTransition(ui.ContentTransition{}).Style(bold, kept)
			})
		})
		ui.Show(flying, func() {
			// Keyed by flight: each add launches a new dot.
			ui.DynamicOn(times.Get, func(int) { flyingDot() })
		})
	})
}

// flyingDot leaves the button up and to the right.
func flyingDot() {
	k := ui.Keyframes([]ui.Keyframe{{}, {At: 450 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}})
	far := kit.Space(10)
	ui.Box().BaseStyle(s.Size(10, 10)).Style(cell, s.AlignSelf(s.Center), s.JustifySelf(s.Center), pill, s.Background(s.Palette.Accent),
		s.BorderWidth(kit.Space(0.5)), s.BorderColor(s.Palette.Background),
		ui.LivePose(func() s.Transform {
			v := k.Get()
			return s.Transform{X: 2 * far() * v, Y: -far() * v * (2 - v), Scale: 1 - 0.5*v}
		}), ui.LiveOpacity(func() float32 { return 1 - k.Get()*k.Get() })).IgnoreInput(true)
}
