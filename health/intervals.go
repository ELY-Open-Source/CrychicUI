package health

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IntervalsOptions word the timer; Round takes round and rounds.
type IntervalsOptions struct {
	Work, Rest, Round, Start, Pause, Reset, Done string
	// OnRun runs as the user starts or pauses.
	OnRun func()
	// OnReset runs as the user resets.
	OnReset func()
}

type intervalState struct {
	round         int
	resting, done bool
	running       bool
	ends          time.Time
	left          time.Duration
	// secs are the whole seconds shown.
	secs int64
}

// next is the state once its phase ended.
func (v intervalState) next(work, rest time.Duration, rounds int) intervalState {
	switch {
	case v.resting:
		v.round, v.resting, v.ends, v.left = v.round+1, false, v.ends.Add(work), work
	case v.round == rounds:
		v.running, v.done, v.left = false, true, 0
	default:
		v.resting, v.ends, v.left = true, v.ends.Add(rest), rest
	}
	return v
}

// Intervals alternates work and rest for rounds; cue Notify.
func Intervals(work, rest time.Duration, rounds int, o IntervalsOptions) ui.Element {
	if work < time.Second || rest < time.Second || work > time.Hour || rest > time.Hour || rounds < 1 || rounds > 50 {
		panic(fmt.Sprintf("health: Intervals needs work and rest of 1 s to 1 h and 1 to 50 rounds, got %v, %v, %d", work, rest, rounds))
	}
	def(&o.Work, "Work")
	def(&o.Rest, "Rest")
	def(&o.Round, "Round %d of %d")
	def(&o.Start, "Start")
	def(&o.Pause, "Pause")
	def(&o.Reset, "Reset")
	def(&o.Done, "Done")
	c := ui.Current()
	fresh := intervalState{round: 1, left: work, secs: ceilSeconds(work)}
	st := ui.NewSignal(fresh)
	var run, reset ui.Element
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	// show ends the phases due and ticks each second.
	var show func(v intervalState)
	show = func(v intervalState) {
		stop()
		now := c.Now()
		for v.running && !now.Before(v.ends) {
			v = v.next(work, rest, rounds)
			sound.Play(sound.Notify)
			kit.Log("Intervals", "phase", "round", v.round, "resting", v.resting, "done", v.done)
		}
		v.secs = ceilSeconds(v.left)
		if v.running {
			var wake time.Duration
			v.secs, wake = countdown(now, v.ends)
			stop = c.After(wake, func() { show(st.Peek()) })
		}
		if v.done && run.Focused() {
			reset.Focus() // Start turns off under the focus
		}
		st.Set(v)
	}
	ink := func() s.Color {
		if v := st.Get(); v.done || v.resting {
			return s.Palette.Success
		}
		return s.Palette.Danger
	}
	phase := func() string {
		switch v := st.Get(); {
		case v.done:
			return o.Done
		case v.resting:
			return o.Rest
		}
		return o.Work
	}
	root := card(s.Gap(16), s.Padding(20, 16), s.Align(s.Center)).Role(ui.RoleGroup)
	return root.Children(func() {
		shown := func() string { return clock(st.Get().secs) }
		dial(40, func() float64 {
			span := work
			if st.Get().resting {
				span = rest
			}
			return float64(st.Get().secs) / span.Seconds()
		}, ink, func() {
			ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.DynamicOn(phase, func(word string) {
					kit.Arrive(ui.Text(word).BaseStyle(s.MaxWidth(112)).
						Style(rem(0.8), bold, s.TextColor(ink), s.SingleLine(true)), popping, 0)
				})
				kit.Numeric(shown).Style(s.Font("monospace"), rem(1.7), bold, kept)
			})
		}).Label(phase).Value(shown)
		ui.Column().BaseStyle(s.Gap(6), s.Align(s.Center)).Style(filled).Children(func() {
			round := func() string { return fmt.Sprintf(o.Round, st.Get().round, rounds) }
			kit.Muted(round).Style(rem(0.78), kept)
			meter(round, func() float64 {
				if st.Get().done {
					return 1
				}
				return float64(st.Get().round-1) / float64(rounds)
			}, ui.NewAnimatedColor(s.Palette.Success, ui.Snappy))
		})
		ui.Box().BaseStyle(across, s.Gap(8)).Children(func() {
			running := func() bool { return st.Get().running }
			word := either(running, o.Pause, o.Start)
			run = kit.Press(ui.ButtonBase().BaseStyle(pillBase, s.Padding(8, 20)).
				Style(kept, s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
					s.Hover(s.Background(s.Palette.AccentHover)))).
				Label(word).Disabled(func() bool { return st.Get().done })
			run.Children(func() {
				glyph(either(running, "pause", "play"), 16)
				ui.Text(word).Style(rem(0.85), bold, kept)
			})
			run.OnClick(func() {
				v, now := st.Peek(), c.Now()
				if v.running {
					v.left, v.running = v.ends.Sub(now), false
				} else {
					v.ends, v.running = now.Add(v.left), true
				}
				show(v)
				sound.Play(sound.Tap)
				kit.Log("Intervals", "toggled", "running", v.running)
				if o.OnRun != nil {
					o.OnRun()
				}
			})
			reset = kit.Press(ui.ButtonBase().BaseStyle(pillBase, s.Padding(8, 16)).Style(quietLook)).Label(o.Reset)
			reset.Children(func() {
				glyph("rotate-ccw", 14)
				ui.Text(o.Reset).Style(rem(0.8), bold, kept)
			})
			reset.OnClick(func() {
				show(fresh)
				sound.Play(sound.Tick)
				kit.Log("Intervals", "reset")
				if o.OnReset != nil {
					o.OnReset()
				}
			})
		})
	})
}

// ceilSeconds rounds d up to whole seconds.
func ceilSeconds(d time.Duration) int64 { return int64((d + time.Second - 1) / time.Second) }
