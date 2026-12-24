package typography

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var dotsBase = s.Of(row, s.Gap(2))

// LoadingDots cycles three dots beside a label.
func LoadingDots[V ui.StringValue](label V) ui.Element {
	need("LoadingDots", "", "label", label)
	phase := ui.Keyframes([]ui.Keyframe{{}, {At: 900 * time.Millisecond, Value: 3, Ease: ui.Linear}},
		ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true})
	active := ui.NewMemo(func() int { return int(phase.Get()) % 3 })
	fade := ui.Snappy
	fade.NonMotion = true
	return ui.Row().BaseStyle(dotsBase).Style(hugged).Children(func() {
		ui.Text(label)
		for i := range 3 {
			ui.Text(".").Style(ui.LiveOpacity(ui.AnimateTo(func() float32 {
				if active.Get() == i {
					return 1
				}
				return 0.25
			}, fade)))
		}
	})
}
