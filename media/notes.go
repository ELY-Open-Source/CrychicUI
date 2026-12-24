package media

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// white reports whether MIDI note m is a white key.
func white(m int) bool {
	switch m % 12 {
	case 1, 3, 6, 8, 10:
		return false
	}
	return true
}

// pitch is MIDI note m in Hz.
func pitch(m int) float64 { return 440 * math.Pow(2, float64(m-69)/12) }

// named writes MIDI note m as C4 or F#5.
func named(m int) string {
	names := [12]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}
	return fmt.Sprintf("%s%d", names[m%12], m/12-1)
}

// strike runs hit per press, Enter or Space; it flashes.
func strike(e ui.Element, hit func()) *ui.Animated {
	lit := ui.NewAnimated(0, ui.Animation{})
	run := func() {
		hit()
		// Play starts from the value shown.
		lit.Jump(1)
		lit.Play([]ui.Keyframe{{Value: 1}, {At: 180 * time.Millisecond, Value: 0, Ease: ui.EaseOut}})
	}
	e.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 0 {
			run()
		}
	})
	e.OnShortcut(0, ui.KeyEnter, run).OnShortcut(0, ui.KeySpace, run)
	return lit
}
