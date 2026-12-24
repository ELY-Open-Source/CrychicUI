package choice

import (
	"math"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	filled    = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	railBase  = s.Of(s.Height(20), s.MinWidth(80), s.Padding(0, 10))
	riseBase  = s.Of(s.Width(20), s.Padding(10, 0))
	railTrack = s.Of(round, s.Position(s.Absolute), s.Background(s.Palette.Border))
	railFill  = s.Of(round, s.Position(s.Absolute), s.Background(s.Palette.Accent))
	railKnob  = s.Of(round, snappy, s.Position(s.Absolute), s.Background(s.Palette.AccentText), s.BorderWidth(1),
		s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{Y: 1.5, Blur: 7, Color: kit.Shade(0.1)}))
)

// rail draws a slider's track, fill and knob at frac.
func rail(slider ui.Element, frac func() float32, held *ui.Signal[bool], vertical bool, extra func()) {
	share := func() s.Length { return s.Percent(frac() * 100) }
	grown := s.When(held, s.Scale(1.2))
	slider.Children(func() {
		ui.Box().Style(filled).Children(func() {
			if vertical {
				x := s.Left(kit.Space(1.75))
				ui.Box().BaseStyle(s.Width(6)).Style(railTrack, s.Top(0), s.Bottom(0), x)
				ui.Box().BaseStyle(s.Width(6)).Style(railFill, s.Bottom(0), x, s.Height(share))
				ui.Box().BaseStyle(s.Size(16, 20)).Style(railKnob, grown, s.Bottom(share), s.Left(kit.Space(0.5)), s.Y(kit.Space(2.5)))
				return
			}
			y := s.Top(kit.Space(1.75))
			ui.Box().BaseStyle(s.Height(6)).Style(railTrack, s.InsetStart(0), s.InsetEnd(0), y)
			ui.Box().BaseStyle(s.Height(6)).Style(railFill, s.InsetStart(0), y, s.Width(share))
			spot := ui.Box().Style(s.Position(s.Absolute), s.InsetStart(share), s.Top(kit.Space(2.5)), s.Size(0, 0))
			spot.Children(func() {
				knob := ui.Box().BaseStyle(s.Size(20, 16)).Style(railKnob, grown, s.Attach(s.AnchorCenter, s.AnchorCenter))
				if extra != nil {
					knob.Children(extra)
				}
			})
		})
	})
}

// ticked ticks as a drag ends or a key moves.
func ticked(slider ui.Element, component string, value *ui.Signal[float64]) *ui.Signal[bool] {
	held, moved := ui.NewSignal(false), false
	end := func() {
		if moved {
			moved = false
			sound.Play(sound.Tick)
			kit.Log(component, "changed", "value", value.Peek())
		}
	}
	slider.OnPointer(func(ev ui.PointerEvent) {
		switch {
		case ev.Button != 0:
		case ev.Kind == ui.PointerPress:
			held.Set(true)
		case ev.Kind == ui.PointerRelease, ev.Kind == ui.PointerCancel:
			held.Set(false)
			end()
		}
	}).OnChange(func() {
		moved = true
		if !held.Peek() {
			end()
		}
	})
	return held
}

// fraction follows where value sits from lo to hi.
func fraction(value *ui.Signal[float64], lo, hi float64) func() float32 {
	return func() float32 { return float32(max(0, min(1, (value.Get()-lo)/(hi-lo)))) }
}

// sliderArgs panics on a bad slider range or step.
func sliderArgs(component, label string, value *ui.Signal[float64], lo, hi, step float64) {
	text := who(component, label) + " needs a label, finite lo < hi, a value within and a finite step"
	if label == "" || value == nil || !(lo < hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) || !(step >= 0) || math.IsInf(step, 0) {
		panic("choice: " + text)
	}
	needs(func() bool { v := value.Get(); return v >= lo && v <= hi }, text)
}

// onStep reports whether MyGo's slider snap keeps v.
func onStep(v, lo, step float64) bool { return snap(v, lo, step) == v }

// stepped is v on the grid from lo to hi.
func stepped(v, lo, hi, step float64) float64 {
	v = snap(min(hi, max(lo, v)), lo, step)
	if v > hi {
		v -= step
	}
	return v
}

// snap rounds v to whole steps, as MyGo does.
func snap(v, lo, step float64) float64 {
	at := lo + math.Round((v-lo)/step)*step
	if d := max(decimals(step), decimals(lo)); d < 15 {
		r, err := strconv.ParseFloat(strconv.FormatFloat(at, 'f', d, 64), 64)
		if err != nil {
			panic(err)
		}
		at = r
	}
	return at
}

// decimals counts the digits after the point, as MyGo does.
func decimals(v float64) int {
	mant, exp, _ := strings.Cut(strconv.FormatFloat(math.Abs(v), 'e', -1, 64), "e")
	e, err := strconv.Atoi(exp)
	if err != nil {
		panic(err)
	}
	digits := 0
	if _, frac, ok := strings.Cut(mant, "."); ok {
		digits = len(frac)
	}
	return max(digits-e, 0)
}
