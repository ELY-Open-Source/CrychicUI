package datetime

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PomodoroOptions tune a Pomodoro.
type PomodoroOptions struct {
	// Work and Break default to 25 and 5 minutes.
	Work, Break time.Duration
	// Phase names and button copy.
	Focus, Rest, Start, Pause string
}

// Pomodoro alternates work and break; each switch cues Notify.
func Pomodoro(o PomodoroOptions) ui.Element {
	if o.Work == 0 {
		o.Work = 25 * time.Minute
	}
	if o.Break == 0 {
		o.Break = 5 * time.Minute
	}
	if o.Work < 0 || o.Break < 0 {
		panic(fmt.Sprintf("datetime: Pomodoro phases %v and %v must be positive", o.Work, o.Break))
	}
	def(&o.Focus, "Focus")
	def(&o.Rest, "Break")
	def(&o.Start, "Start")
	def(&o.Pause, "Pause")
	root, resting := ui.Column().BaseStyle(timerBase).Style(start), ui.NewSignal(false)
	span := func(rest bool) time.Duration {
		if rest {
			return o.Break
		}
		return o.Work
	}
	run := newRun(o.Work, root, "Pomodoro", func(r *run) {
		resting.Set(!resting.Peek())
		r.fill(span(resting.Peek()))
		sound.Play(sound.Notify)
		root.SetChanged()
		kit.Log("Pomodoro", "switched", "resting", resting.Peek())
	})
	return root.Children(func() {
		ring(func() float32 { return float32(run.left.Get()) / float32(span(resting.Get())) }, func() s.Color {
			if resting.Get() {
				return s.Palette.Success
			}
			return s.Palette.Accent
		}, func() {
			ui.Column().BaseStyle(s.Align(s.Center)).Children(func() {
				kit.Numeric(func() string { return clock(run.left.Get()) }).Style(s.FontSize(kit.Rem(1.75)), s.FontWeight(600))
				fades(kit.Muted(func() string {
					if resting.Get() {
						return o.Rest
					}
					return o.Focus
				}))
			})
		})
		run.toggle(o.Start, o.Pause)
	})
}
