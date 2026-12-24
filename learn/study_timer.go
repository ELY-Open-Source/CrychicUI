package learn

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StudyTimerOptions set the phases, the goal and the copy.
type StudyTimerOptions struct {
	Focus, Rest                                 time.Duration
	Goal                                        int
	Start, Pause, Skip, Working, Resting, Count string
	// OnRun runs as the user starts or pauses.
	OnRun func()
	// OnSkip runs as the user skips a phase.
	OnSkip func()
}

type timerState struct {
	rest, running bool
	ends          time.Time
	left          time.Duration
	// secs are the whole seconds shown.
	secs int64
}

// next is the phase after v, which ended at at.
func (v timerState) next(at time.Time, o StudyTimerOptions) timerState {
	if v.rest {
		return timerState{left: o.Focus}
	}
	return timerState{rest: true, running: v.running, ends: at.Add(o.Rest), left: o.Rest}
}

// StudyTimer runs focus and break, counting sessions; cue Notify.
func StudyTimer(sessions *ui.Signal[int], o StudyTimerOptions) ui.Element {
	const bad = "learn: StudyTimer needs sessions of at least 0, phases of 1 s to 24 h and a goal of 1 to 12"
	if o.Focus == 0 {
		o.Focus = 25 * time.Minute
	}
	if o.Rest == 0 {
		o.Rest = 5 * time.Minute
	}
	if o.Goal == 0 {
		o.Goal = 4
	}
	if sessions == nil || o.Focus < time.Second || o.Rest < time.Second || o.Focus > 24*time.Hour || o.Rest > 24*time.Hour || o.Goal < 1 || o.Goal > 12 {
		panic(bad)
	}
	def(&o.Start, "Start")
	def(&o.Pause, "Pause")
	def(&o.Skip, "Skip")
	def(&o.Working, "Focus")
	def(&o.Resting, "Break")
	def(&o.Count, "%d of %d sessions")
	count := ui.NewMemo(func() int {
		n := sessions.Get()
		if n < 0 {
			panic(bad)
		}
		return n
	})
	root := card(s.Gap(16), s.Padding(20, 16), s.Align(s.Center)).Role(ui.RoleGroup)
	st, show := studyClock(o, func() {
		if sessions.Peek() < math.MaxInt {
			sessions.Set(sessions.Peek() + 1)
			root.SetChanged()
		}
	})
	resting := func() bool { return st.Get().rest }
	ink := either(resting, s.Palette.Success, s.Palette.Accent)
	return root.Children(func() {
		timerDial(st, ink, o)
		ui.Box().BaseStyle(across, s.Gap(6)).Children(func() {
			for i := range o.Goal {
				on := func() bool { return i < count.Get() }
				dot := ui.Box().BaseStyle(s.Size(10)).Style(kept, round, eased, s.Background(either(on, s.Palette.Accent, s.Palette.SurfaceHover)))
				popped(dot, on, 1.4)
			}
		})
		kit.Muted(func() string { return fmt.Sprintf(o.Count, min(count.Get(), o.Goal), o.Goal) }).Style(rem(0.76), kept)
		ui.Box().BaseStyle(across, s.Gap(8)).Children(func() {
			timerRun(st, ink, o, show)
			timerSkip(st, o, show)
		})
	})
}

// studyClock ticks each second; show puts a state on.
func studyClock(o StudyTimerOptions, finished func()) (st *ui.Signal[timerState], show func(v timerState)) {
	c := ui.Current()
	st = ui.NewSignal(timerState{left: o.Focus, secs: ceilSeconds(o.Focus)})
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	show = func(v timerState) {
		stop()
		now, done := c.Now(), 0
		for v.running && !now.Before(v.ends) {
			if !v.rest {
				done++
			}
			v = v.next(v.ends, o)
			sound.Play(sound.Notify)
			kit.Log("StudyTimer", "phase", "rest", v.rest)
		}
		v.secs = ceilSeconds(v.left)
		if v.running {
			var wake time.Duration
			v.secs, wake = countdown(now, v.ends)
			stop = c.After(wake, func() { show(st.Peek()) })
		}
		st.Set(v)
		for range done {
			finished()
		}
	}
	return st, show
}

// timerDial is the ring around the phase and time left.
func timerDial(st *ui.Signal[timerState], ink func() s.Color, o StudyTimerOptions) {
	resting := func() bool { return st.Get().rest }
	left := func() string { return clock(st.Get().secs) }
	dial(40, func() float64 {
		return float64(st.Get().secs) / either(resting, o.Rest, o.Focus)().Seconds()
	}, ink, func() {
		ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center)).Children(func() {
			ui.DynamicOn(resting, func(rest bool) {
				phase, mark := o.Working, "brain"
				if rest {
					phase, mark = o.Resting, "coffee"
				}
				ui.Box().BaseStyle(across, s.Gap(4)).Style(s.TextColor(ink)).Children(func() {
					kit.Arrive(glyph(mark, 14), kit.From{Scale: 0.5, Fade: 1}, 0)
					ui.Text(phase).BaseStyle(s.MaxWidth(104)).Style(rem(0.74), bold, s.SingleLine(true))
				})
			})
			kit.Numeric(left).Style(s.Font("monospace"), rem(1.7), bold, kept)
		})
	}).Label(either(resting, o.Resting, o.Working)).Value(left)
}

// timerRun starts and pauses the phase; cue Tap.
func timerRun(st *ui.Signal[timerState], ink func() s.Color, o StudyTimerOptions, show func(timerState)) {
	c := ui.Current()
	running := func() bool { return st.Get().running }
	word := either(running, o.Pause, o.Start)
	b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Justify(s.Center), s.Gap(6), s.Padding(8, 20)).
		Style(kept, round, s.TextColor(s.Palette.AccentText), s.Dynamic(func() s.Attr {
			t := c.Theme()
			return s.Of(s.Background(ink()), s.Hover(s.Background(t.Resolve(ink()).Mix(t.Resolve(t.AccentHover), 0.3))))
		}))).Label(word)
	b.Children(func() {
		glyph(either(running, "pause", "play"), 16)
		ui.Text(word).Style(rem(0.85), bold, kept)
	})
	b.OnClick(func() {
		v, now := st.Peek(), c.Now()
		if v.running {
			v.left, v.running = v.ends.Sub(now), false
		} else {
			v.ends, v.running = now.Add(v.left), true
		}
		show(v)
		sound.Play(sound.Tap)
		kit.Log("StudyTimer", "toggled", "running", v.running)
		if o.OnRun != nil {
			o.OnRun()
		}
	})
}

// timerSkip goes to the next phase, uncounted; cue Tick.
func timerSkip(st *ui.Signal[timerState], o StudyTimerOptions, show func(timerState)) {
	c := ui.Current()
	b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Justify(s.Center), s.Gap(6), s.Padding(8, 16)).Style(quietLook)).Label(o.Skip)
	b.Children(func() {
		glyph("skip-forward", 14)
		ui.Text(o.Skip).Style(rem(0.8), bold, kept)
	})
	b.OnClick(func() {
		show(st.Peek().next(c.Now(), o))
		sound.Play(sound.Tick)
		kit.Log("StudyTimer", "skipped", "rest", st.Peek().rest)
		if o.OnSkip != nil {
			o.OnSkip()
		}
	})
}

// ceilSeconds rounds d up to whole seconds.
func ceilSeconds(d time.Duration) int64 { return int64((d + time.Second - 1) / time.Second) }
