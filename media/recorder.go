package media

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	recordBase = s.Of(center, s.Size(44, 44))
	recordLook = s.Of(pill, s.TextColor(s.Palette.Danger), s.Background(s.Palette.Danger.Alpha(0.12)))
	recordOn   = s.Of(s.TextColor(s.Palette.Text), s.Background(s.Palette.SurfaceHover))
)

// Take is a Recorder's state.
type Take uint8

const (
	Idle Take = iota
	Recording
	Paused
	takeCount
)

// RecorderOptions tune a Recorder.
type RecorderOptions struct {
	Record, Pause, Resume, Stop string
}

// Recorder records, pauses and stops with level and time.
func Recorder[L ui.FloatValue](label string, state *ui.Signal[Take], level L, o RecorderOptions) ui.Element {
	bad := fmt.Sprintf("media: Recorder %q needs a label, a known state and a level from 0 to 1", label)
	if label == "" || state == nil {
		panic(bad)
	}
	needs(func() bool { return state.Get() < takeCount }, bad)
	loud := checked(number("Recorder", label, "level", level), func(v float64) bool { return v >= 0 && v <= 1 }, bad)
	def(&o.Record, "Record")
	def(&o.Pause, "Pause")
	def(&o.Resume, "Resume")
	def(&o.Stop, "Stop")
	root := group(ui.Column(), label).BaseStyle(s.Gap(12), s.Padding(16)).Style(wide, s.Radius(kit.Radius(1)), edged)
	on := func() bool { return state.Get() == Recording }
	took := stopwatch(state)
	act := func(to Take, event string) {
		state.Set(to)
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Recorder", event)
	}
	name := func() string {
		switch state.Get() {
		case Recording:
			return o.Pause
		case Paused:
			return o.Resume
		}
		return o.Record
	}
	idle := func() bool { return state.Get() == Idle }
	return root.Children(func() {
		ui.Box().BaseStyle(line, s.Gap(12)).Style(wide).Children(func() {
			ui.Box().BaseStyle(s.Size(12, 12)).Style(s.NoShrink(true), pill, s.Background(s.Palette.Danger), ui.LiveOpacity(pulsing(on)))
			kit.Numeric(func() string { return clock(took.Get()) }).Style(bold, s.FontSize(kit.Rem(1.4)))
			feedback.LevelMeter(label, func() float64 { return loud.Get() * float64(unit(on())) }).Style(s.Grow(1))
		})
		ui.Row().Style(s.Gap(kit.Space(2))).Children(func() {
			kit.Press(ui.ButtonBase().BaseStyle(recordBase).Label(name).Tooltip(name)).Style(recordLook, s.When(on, recordOn)).OnClick(func() {
				if state.Peek() == Recording {
					act(Paused, "paused")
				} else {
					act(Recording, "recording")
				}
			}).Children(func() {
				swapping(func() string {
					if on() {
						return "pause"
					}
					return "circle"
				})
			})
			unless(kit.Press(ui.ButtonBase().BaseStyle(recordBase).Label(o.Stop).Tooltip(o.Stop)).Style(pill, edged), idle).OnClick(func() {
				if state.Peek() != Idle {
					act(Idle, "stopped")
				}
			}).Children(func() { glyph("square") })
		})
	})
}

// stopwatch counts the recorded time, a second at a time.
func stopwatch(state *ui.Signal[Take]) *ui.Signal[time.Duration] {
	c, took := ui.Current(), ui.NewSignal(time.Duration(0))
	var banked time.Duration
	var since time.Time
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	var tick func()
	tick = func() {
		took.Set(banked + c.Now().Sub(since))
		stop = c.After(time.Second-took.Peek()%time.Second, tick)
	}
	ui.Watch(state.Get, func(now, was Take) {
		stop()
		stop = func() {}
		if was == Recording {
			banked += c.Now().Sub(since)
		}
		if now == Recording {
			since = c.Now()
			tick()
			return
		}
		if now == Idle {
			if was != Idle {
				kit.Log("Recorder", "length", "seconds", banked.Seconds())
			}
			banked = 0
		}
		took.Set(banked)
	})
	return took
}

// pulsing glows while on, else stays dim.
func pulsing(on func() bool) *ui.Animated {
	ph := ui.NewAnimated(0, ui.Animation{})
	ui.Watch(on, func(on, _ bool) {
		ph.Jump(0)
		if on {
			ph.Play([]ui.Keyframe{{}, {At: 1200 * time.Millisecond, Value: 1, Ease: ui.Linear}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		}
	})
	return ui.AnimateTo(func() float32 {
		if !on() {
			return 0.3
		}
		return 0.4 + 0.6*float32(math.Abs(math.Sin(math.Pi*float64(ph.Get()))))
	}, ui.Snappy)
}
