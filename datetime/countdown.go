package datetime

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CountdownOptions tune a Countdown.
type CountdownOptions struct {
	// Start, Pause and Reset are button copy.
	Start, Pause, Reset string
}

var timerBase = s.Of(s.Align(s.Center), s.Gap(12))

// Countdown runs a ring down to zero, then cues Warning.
func Countdown(total time.Duration, o CountdownOptions) ui.Element {
	if total <= 0 {
		panic(fmt.Sprintf("datetime: Countdown total %v must be positive", total))
	}
	def(&o.Start, "Start")
	def(&o.Pause, "Pause")
	def(&o.Reset, "Reset")
	root := ui.Column().BaseStyle(timerBase).Style(start)
	run := newRun(total, root, "Countdown", func(r *run) {
		r.running.Set(false)
		sound.Play(sound.Warning)
		root.SetChanged()
		kit.Log("Countdown", "done")
	})
	return root.Children(func() {
		ring(func() float32 { return float32(run.left.Get()) / float32(total) }, func() s.Color { return s.Palette.Accent }, func() {
			kit.Numeric(func() string { return clock(run.left.Get()) }).Style(s.FontSize(kit.Rem(1.75)), s.FontWeight(600))
		})
		ui.Row().BaseStyle(side, s.Gap(8)).Children(func() {
			run.toggle(o.Start, o.Pause)
			var reset ui.Element
			reset = button.Ghost(o.Reset, func() {
				run.keep.take(reset)
				was := run.running.Peek()
				run.halt()
				run.left.Set(total)
				if !was {
					run.keep.made(run.keep.now)
				}
				root.SetChanged()
				kit.Log("Countdown", "reset")
			}).Disabled(func() bool { return run.left.Get() == total })
		})
	})
}
