package media

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MetronomeOptions tune a Metronome.
type MetronomeOptions struct {
	// Min and Max bound tempo; defaults 40, 220.
	Min, Max float64
	// Tempo names the stepper, Play the button.
	Tempo, Play string
	// Format writes the tempo; "%.0f BPM" when empty.
	Format string
}

// beats counts a metronome's beats since start.
type beats struct {
	start time.Time
	bpm   float64
}

func (b beats) period() float64 { return float64(time.Minute) / b.bpm }

// phase is how many beats passed until now.
func (b beats) phase(now time.Time) float64 { return float64(now.Sub(b.start)) / b.period() }

// Metronome swings an arm at bpm and ticks each beat.
func Metronome(label string, bpm *ui.Signal[float64], playing *ui.Signal[bool], o MetronomeOptions) ui.Element {
	if o.Min == 0 {
		o.Min = 40
	}
	if o.Max == 0 {
		o.Max = 220
	}
	bad := fmt.Sprintf("media: Metronome %q needs a label, state and a tempo within 0 < Min < Max", label)
	if label == "" || playing == nil || bpm == nil || !(o.Min > 0 && o.Min < o.Max) || math.IsInf(o.Max, 0) {
		panic(bad)
	}
	needs(func() bool { return bpm.Get() >= o.Min && bpm.Get() <= o.Max }, bad)
	def(&o.Tempo, "Tempo")
	def(&o.Play, "Play")
	def(&o.Format, "%.0f BPM")
	run := beats{}
	root := group(ui.Row(), label).Style(s.Gap(kit.Space(4)))
	return root.Children(func() {
		body := ui.Box().BaseStyle(s.Size(96, 128)).Style(s.NoShrink(true))
		body.Draw(rounded(func(p *ui.Painter, r ui.Rect) {
			var turn float64
			if playing.Peek() {
				turn = swing(run.phase(p.Now()), p.ReduceMotion())
				if !p.ReduceMotion() {
					p.RepaintNext()
				}
			}
			drawArm(p, r, turn)
		}))
		ticking(body, bpm, playing, &run)
		ui.Column().BaseStyle(s.Gap(8)).Children(func() {
			button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play}).OnChange(func() {
				root.SetChanged()
				kit.Log("Metronome", "toggled", "playing", playing.Peek())
			})
			choice.NumberStepper(o.Tempo, bpm, o.Min, o.Max, 1, choice.NumberStepperOptions{Format: o.Format}).
				OnChange(func() { root.SetChanged() })
		})
	})
}

// ticking plays each beat; a new tempo keeps the phase.
func ticking(body ui.Element, bpm *ui.Signal[float64], playing *ui.Signal[bool], run *beats) {
	type state struct {
		on, still bool
		bpm       float64
	}
	c, beat, stop := ui.Current(), 0, func() {}
	ui.OnCleanup(func() { stop() })
	var tick func()
	tick = func() {
		ph := run.phase(c.Now())
		for ; beat < int(ph); beat++ {
			sound.Play(sound.Tick)
		}
		body.Repaint()
		left := time.Duration((1 - (ph - math.Floor(ph))) * run.period())
		stop = c.After(max(time.Millisecond, left), tick)
	}
	ui.Watch(func() state { return state{playing.Get(), c.Preferences().ReduceMotion, bpm.Get()} }, func(now, was state) {
		stop()
		stop = func() {}
		if !now.on {
			body.Repaint()
			return
		}
		if !was.on {
			beat, *run = 0, beats{c.Now(), now.bpm}
		} else {
			ph := run.phase(c.Now())
			run.bpm = now.bpm
			run.start = c.Now().Add(-time.Duration(ph * run.period()))
		}
		tick()
	})
}

// swing is the arm's angle; under reduced motion it flips.
func swing(phase float64, still bool) float64 {
	const most = 25
	switch {
	case !still:
		return most * math.Cos(math.Pi*phase)
	case int(phase)%2 == 1:
		return -most
	}
	return most
}

// drawArm draws the shell, the arm and its weight.
func drawArm(p *ui.Painter, r ui.Rect, turn float64) {
	t := p.Theme()
	var shell ui.Path
	shell.MoveTo(r.X+r.W*0.12, r.Y+r.H).LineTo(r.X+r.W*0.88, r.Y+r.H).LineTo(r.X+r.W*0.66, r.Y+r.H*0.04).
		LineTo(r.X+r.W*0.34, r.Y+r.H*0.04).Close()
	p.FillPath(&shell, t.Surface)
	p.StrokePath(&shell, 1, t.Border)
	px, py := r.X+r.W/2, r.Y+r.H*0.86
	a := turn * math.Pi / 180
	dx, dy := float32(math.Sin(a)), -float32(math.Cos(a))
	l := r.H * 0.78
	var arm ui.Path
	arm.MoveTo(px, py).LineTo(px+dx*l, py+dy*l)
	p.StrokePath(&arm, t.Space(0.5), t.Text)
	wx, wy, ws := px+dx*l*0.62, py+dy*l*0.62, t.Space(3)
	p.Fill(ui.Rect{X: wx - ws/2, Y: wy - ws/2, W: ws, H: ws}, t.Accent, ws*0.3)
	p.Fill(ui.Rect{X: px - t.Space(1), Y: py - t.Space(1), W: t.Space(2), H: t.Space(2)}, t.Text, t.Space(1))
}
