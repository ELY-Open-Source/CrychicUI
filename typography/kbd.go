package typography

import (
	"reflect"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	// pressFrames are how far down a cap goes, in DIP.
	pressFrames = []ui.Keyframe{
		{},
		{At: 60 * time.Millisecond, Value: 2, Ease: ui.EaseOut},
		{At: 160 * time.Millisecond, Ease: ui.EaseOut},
	}
	capBase = s.Of(row, s.Padding(4, 8))
	capLook = s.Of(hugged, s.Background(s.Palette.Surface), s.BorderWidth(1, 1, 2, 1), s.BorderColor(s.Palette.Border),
		s.Font("monospace"))
)

// Kbd is a key cap pressing on caller matches.
func Kbd[L ui.StringValue, P ui.BoolValue](label L, pressed P) ui.Element {
	need("Kbd", "", "label", label)
	need("Kbd", label, "pressed", pressed)
	return ui.Box().Children(func() {
		press := keyCap(label, 0)
		onRise(pressed, press)
	})
}

// keyCap draws one cap; press plays its press after delay.
func keyCap[L ui.StringValue](label L, delay time.Duration) (press func()) {
	y := ui.NewAnimated(0, ui.Animation{})
	ui.Row().BaseStyle(capBase).Style(capLook, s.Radius(kit.Radius(1)), s.FontSize(kit.Rem(0.85)),
		ui.LivePose(ui.AnimatedPose{Y: y})).Children(func() { ui.Text(label) })
	return func() { y.Play(pressFrames, ui.KeyframeOptions{Delay: delay}) }
}

// onRise runs fn each time v turns true.
func onRise[V ui.BoolValue](v V, fn func()) {
	var read func() bool
	switch x := any(v).(type) {
	case func() bool:
		read = x
	case ui.Reader[bool]:
		read = x.Get
	default:
		if reflect.ValueOf(v).Bool() {
			fn()
		}
		return
	}
	ui.Watch(read, func(on, _ bool) {
		if on {
			fn()
		}
	})
}
