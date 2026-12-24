package agent

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TemperatureOptions name the slider, its ends and its middle.
type TemperatureOptions struct {
	Label, Precise, Balanced, Creative string
}

// Temperature is a slider from Precise to Creative.
func Temperature(value *ui.Signal[float64], o TemperatureOptions) ui.Element {
	const bad = "agent: Temperature needs a value from 0 to 1"
	if value == nil {
		panic(bad)
	}
	now := valid(value.Get, func(v float64) bool { return v >= 0 && v <= 1 }, func(float64) string { return bad })
	def(&o.Label, "Temperature")
	def(&o.Precise, "Precise")
	def(&o.Balanced, "Balanced")
	def(&o.Creative, "Creative")
	mood := func() string {
		switch v := now.Get(); {
		case v < 0.34:
			return o.Precise
		case v > 0.66:
			return o.Creative
		}
		return o.Balanced
	}
	root := ui.Column().BaseStyle(stackBase).Style(panel, rounded()).Role(ui.RoleGroup).Label(o.Label)
	return root.Children(func() {
		ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			ui.Text(o.Label).Style(bold, restLine)
			note(mood, 0.8).ContentTransition(ui.ContentTransition{})
			kit.Numeric(func() string { return fmt.Sprintf("%.2f", now.Get()) }).BaseStyle(s.Padding(2, 8)).
				Style(bold, accent, tinted, rounded())
		})
		slider := ui.StepSlider(value, 0, 1, 0.01).Label(o.Label).Style(filled)
		released(slider, "Temperature", value)
		slider.OnChange(func() { root.SetChanged() })
		ui.Row().Style(filled).Children(func() {
			note(o.Precise, 0.75).Style(s.Grow(1))
			note(o.Creative, 0.75)
		})
	})
}

// released plays Tick after a drag or key move.
func released(slider ui.Element, component string, value *ui.Signal[float64]) {
	c, moved, held := ui.Current(), false, false
	settle := func() {
		if moved && !held {
			moved = false
			sound.Play(sound.Tick)
			kit.Log(component, "changed", "value", value.Peek())
		}
	}
	slider.OnChange(func() {
		moved = true
		// A press moves the value before it is known held.
		c.Post(settle)
	})
	slider.OnPointer(func(ev ui.PointerEvent) {
		switch {
		case ev.Kind == ui.PointerPress && ev.Button == 0:
			held = true
		case ev.Kind == ui.PointerRelease, ev.Kind == ui.PointerCancel:
			held = false
			settle()
		}
	})
}
