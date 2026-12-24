package project

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimeTrackerOptions are the tracker labels; Task names the work.
type TimeTrackerOptions struct{ Start, Stop, Task, Running, Paused string }

// TimeTracker starts and stops with total; cue Toggle.
func TimeTracker(running *ui.Signal[bool], total *ui.Signal[time.Duration], o TimeTrackerOptions) ui.Element {
	const bad = "project: TimeTracker needs state"
	if running == nil || total == nil {
		panic(bad)
	}
	def(&o.Start, "Start")
	def(&o.Stop, "Stop")
	def(&o.Task, "Time tracked")
	def(&o.Running, "Running")
	def(&o.Paused, "Paused")
	saved := ui.NewMemo(func() time.Duration {
		d := total.Get()
		if d < 0 {
			panic(bad)
		}
		return d
	})
	c := ui.Current()
	since := ui.NewMemo(func() time.Time {
		if running.Get() {
			return c.Now()
		}
		return time.Time{}
	})
	run := func(from time.Time) time.Duration {
		if from.IsZero() {
			return 0
		}
		return c.Now().Sub(from)
	}
	beat, stop := ui.NewSignal(0), func() {}
	// wait beats at the next whole second while running.
	var wait func()
	wait = func() {
		stop()
		stop = func() {}
		if running.Peek() {
			frac := total.Peek()%time.Second + run(since.Peek())%time.Second
			stop = c.After(time.Second-frac%time.Second, func() {
				beat.Set(beat.Peek() + 1)
				wait()
			})
		}
	}
	wait()
	ui.OnCleanup(func() { stop() })
	ui.Watch(running.Get, func(bool, bool) { wait() })
	ui.Watch(total.Get, func(time.Duration, time.Duration) { wait() })
	// Seconds add without overflow; Durations near the limit would not.
	secs := func() int64 {
		beat.Get()
		sum, more := saved.Get(), run(since.Get())
		return int64(sum/time.Second) + int64(more/time.Second) + int64((sum%time.Second+more%time.Second)/time.Second)
	}
	root := card(across, s.Gap(12), s.Padding(12))
	toggle := func() {
		if running.Peek() {
			more := run(since.Peek())
			if more > time.Duration(math.MaxInt64)-total.Peek() {
				panic("project: TimeTracker total overflow")
			}
			total.Set(total.Peek() + more)
			running.Set(false)
		} else {
			running.Set(true)
		}
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("TimeTracker", "toggled", "running", running.Peek())
	}
	return root.Children(func() {
		ui.Box().BaseStyle(centered, s.Size(40)).Style(kept, s.Radius(999), eased, muted, s.Background(s.Palette.TextMuted.Alpha(0.14)),
			s.When(running, s.TextColor(s.Palette.Success), s.Background(s.Palette.Success.Alpha(0.14)))).Children(func() { glyph("timer", 18) })
		ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
			ui.Box().BaseStyle(across, s.Gap(6)).Style(filled).Children(func() {
				ui.Text(o.Task).Style(rem(0.8), bold, restLine)
				ui.DynamicOn(running.Get, func(on bool) {
					text, ink := o.Paused, s.Palette.TextMuted
					if on {
						text, ink = o.Running, s.Palette.Success
					}
					kit.Arrive(tag(func() string { return text }, always(ink)), kit.From{Scale: 0.8, Fade: 1}, 0)
				})
			})
			ui.Text(func() string {
				n := secs()
				return fmt.Sprintf("%d:%02d:%02d", n/3600, n/60%60, n%60)
			}).Style(s.Font("monospace"), rem(1.4), bold)
		})
		fill := func() s.Color {
			if running.Get() {
				return s.Palette.Danger
			}
			return s.Palette.Accent
		}
		kit.Press(ui.ButtonBase().BaseStyle(centered, s.Size(40)).Style(kept, s.Radius(999), s.TextColor(s.Palette.AccentText), s.Background(fill),
			s.Dynamic(func() s.Attr {
				t := c.Theme()
				return s.Hover(s.Background(t.Resolve(fill()).Mix(t.Resolve(s.Palette.Text), 0.12)))
			}))).Label(func() string {
			if running.Get() {
				return o.Stop
			}
			return o.Start
		}).OnClick(toggle).Children(func() {
			ui.DynamicOn(running.Get, func(on bool) {
				mark := "play"
				if on {
					mark = "square"
				}
				turnIn(glyph(mark, 16), 0.5, -45)
			})
		})
	})
}
