package agent

import (
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StopButtonOptions tune a StopButton.
type StopButtonOptions struct {
	Label string
}

// StopButton is a square stop that pulses while running.
func StopButton[R ui.BoolValue](running R, onStop func(), o StopButtonOptions) ui.Element {
	need("StopButton", "running", running)
	need("StopButton", "onStop", onStop)
	def(&o.Label, "Stop")
	on := flag(running)
	off := func() bool { return !on.Get() }
	root := kit.Press(ui.ButtonBase().BaseStyle(across, s.Justify(s.Center), s.Size(40)).Label(o.Label).Tooltip(o.Label).
		Style(kept, pill, s.Dynamic(func() s.Attr {
			if off() {
				return s.Of(s.Background(s.Palette.SurfaceHover), s.Opacity(0.5))
			}
			return s.Of(s.Background(s.Palette.Text), s.Hover(s.Background(s.Palette.Danger)))
		})))
	root.OnClick(func() {
		if off() {
			return
		}
		sound.Play(sound.Close)
		kit.Log("StopButton", "stopped")
		onStop()
	})
	beat := looping(on.Get, 1200*time.Millisecond)
	return root.Children(func() {
		ui.Box().BaseStyle(s.Size(14)).Style(kept, s.Radius(kit.Space(0.75)), s.Background(s.Palette.Background), snappy,
			s.When(off, s.Background(s.Palette.TextMuted)), ui.LivePose(func() s.Transform {
				return s.Transform{Scale: 1 + 0.12*float32(math.Sin(2*math.Pi*float64(beat.Get())))}
			}))
	})
}
