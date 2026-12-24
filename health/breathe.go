package health

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BreatheOptions set the phase lengths and their words.
type BreatheOptions struct {
	Inhale, Hold, Exhale              time.Duration
	In, Held, Out, Ready, Start, Stop string
}

// breath is the phase shown and its seconds left.
type breath struct {
	word string
	secs int64
}

// Breathe grows and shrinks a circle with breath; cue Tap.
func Breathe(running *ui.Signal[bool], o BreatheOptions) ui.Element {
	if o.Inhale == 0 {
		o.Inhale = 4 * time.Second
	}
	if o.Hold == 0 {
		o.Hold = 4 * time.Second
	}
	if o.Exhale == 0 {
		o.Exhale = 6 * time.Second
	}
	for _, d := range []time.Duration{o.Inhale, o.Hold, o.Exhale} {
		if d < time.Second || d > time.Minute {
			panic(fmt.Sprintf("health: Breathe phases need 1 to 60 s, got %v", d))
		}
	}
	if running == nil {
		panic("health: Breathe needs a running state")
	}
	def(&o.In, "Breathe in")
	def(&o.Held, "Hold")
	def(&o.Out, "Breathe out")
	def(&o.Ready, "Ready when you are")
	def(&o.Start, "Start")
	def(&o.Stop, "Stop")
	now, size := breathing(running, o)
	root := card(s.Gap(16), s.Padding(20, 16), s.Align(s.Center)).Role(ui.RoleGroup)
	return root.Children(func() {
		orb := ui.Box().BaseStyle(centered, s.Size(176)).Style(kept)
		ui.Effect(func() {
			size.Get()
			orb.Repaint()
		})
		orb.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2*size.Peek()
			p.FillPath(ring(cx, cy, rr), s.Palette.Accent.Alpha(0.1))
			p.FillPath(ring(cx, cy, rr*0.78), s.Palette.Accent.Alpha(0.16))
			p.FillPath(ring(cx, cy, rr*0.56), s.Palette.Accent.Alpha(0.85))
		}))
		orb.Children(func() {
			ui.Show(running, func() {
				kit.Numeric(func() string { return fmt.Sprint(now.Get().secs) }).
					Style(rem(1.3), bold, s.TextColor(s.Palette.AccentText), kept)
			})
		})
		ui.DynamicOn(func() string { return now.Get().word }, func(word string) {
			kit.Arrive(ui.Text(word).Style(rem(0.95), bold, filled, s.TextAlign(s.Center)), kit.From{Y: 4, Fade: 1}, 0)
		})
		label := either(running.Get, o.Stop, o.Start)
		b := kit.Press(ui.ButtonBase().BaseStyle(pillBase, s.Padding(8, 20)).Style(quietLook)).Label(label)
		b.Children(func() {
			glyph(either(running.Get, "square", "play"), 14)
			ui.Text(label).Style(rem(0.82), bold, kept)
		})
		b.OnClick(func() {
			on := !running.Peek()
			running.Set(on)
			root.SetChanged()
			sound.Play(sound.Tap)
			kit.Log("Breathe", "running", "on", on)
		})
	})
}

// either follows on, giving yes or no.
func either(on func() bool, yes, no string) func() string {
	return func() string {
		if on() {
			return yes
		}
		return no
	}
}

// breathing follows running: the phase and the circle's size.
func breathing(running *ui.Signal[bool], o BreatheOptions) (*ui.Signal[breath], *ui.Animated) {
	c, size := ui.Current(), ui.NewAnimated(0.55, ui.Smooth)
	total, rest := o.Inhale+o.Hold+o.Exhale, breath{word: o.Ready}
	home := []ui.Keyframe{{Value: 0.55}, {At: 600 * time.Millisecond, Value: 0.55, Ease: ui.EaseOut}}
	cycle := []ui.Keyframe{{Value: 0.55}, {At: o.Inhale, Value: 1, Ease: ui.EaseInOut},
		{At: o.Inhale + o.Hold, Value: 1}, {At: total, Value: 0.55, Ease: ui.EaseInOut}}
	var since time.Time
	var now *ui.Signal[breath]
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	var tick func()
	// step is the breath now, ticking as its second ends.
	step := func() breath {
		in := c.Now().Sub(since) % total
		word, left := o.Out, total-in
		switch {
		case in < o.Inhale:
			word, left = o.In, o.Inhale-in
		case in < o.Inhale+o.Hold:
			word, left = o.Held, o.Inhale+o.Hold-in
		}
		secs := ceilSeconds(left)
		stop = c.After(left-time.Duration(secs-1)*time.Second+time.Millisecond, tick)
		return breath{word, secs}
	}
	tick = func() { now.Set(step()) }
	start := func() breath {
		since = c.Now()
		size.Play(cycle, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		return step()
	}
	first := rest
	if running.Peek() {
		first = start()
	}
	now = ui.NewSignal(first)
	ui.Watch(running.Get, func(on, _ bool) {
		stop()
		if on {
			now.Set(start())
			return
		}
		now.Set(rest)
		size.Play(home)
	})
	return now, size
}
