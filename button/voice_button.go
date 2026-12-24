package button

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VoiceButtonOptions tune a VoiceButton.
type VoiceButtonOptions struct {
	// Label names the action.
	Label string
}

// VoiceButton toggles recording and pulses rings while on.
func VoiceButton(recording *ui.Signal[bool], o VoiceButtonOptions) ui.Element {
	if recording == nil {
		panic("button: VoiceButton needs state")
	}
	if o.Label == "" {
		o.Label = "Voice"
	}
	b := square(o.Label).Checked(recording).Style(start, surface, s.Radius(999))
	phase := looping(recording.Get, 1600*time.Millisecond, 1, drawn)
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !recording.Peek() {
			return
		}
		for i := range 2 {
			k := phase.Peek() + float32(i)*0.5
			if k >= 1 {
				k--
			}
			ring(p, r, 10*k, 0.35*(1-k), 999)
		}
	})
	ui.Effect(func() {
		recording.Get()
		phase.Get()
		b.Repaint()
	})
	return toggles(b, recording, "VoiceButton", "recording").Children(func() {
		swapping(pick(recording, "mic-off", "mic"))
	})
}
