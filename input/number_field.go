package input

import (
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberFieldOptions tune a NumberField.
type NumberFieldOptions struct {
	// Min, Max and Step bound keyboard changes.
	Min, Max, Step float64
}

// NumberField has arrows, keys and rolling digits.
func NumberField(label string, value *ui.Signal[float64], o NumberFieldOptions) ui.Element {
	if value == nil {
		panic("input: NumberField needs a finite value")
	}
	if o.Step == 0 {
		o.Step = 1
	}
	if o.Max == 0 {
		o.Max = 100
	}
	if !finite(o.Min) || !finite(o.Max) || !finite(o.Step) || o.Step <= 0 || o.Min > o.Max {
		panic("input: NumberField needs a valid range and step")
	}
	c := ui.Current()
	digits := i18n.NumberOptions{MaxFractionDigits: stepDigits(o.Step)}
	var root ui.Element
	root = stepper(label, func() string {
		v := value.Get()
		if !finite(v) {
			panic("input: NumberField needs a finite value")
		}
		return i18n.FormatNumber(c.Region().Get().FormatLocale(c.Locale()), v, digits)
	}, func(way int) {
		next := min(o.Max, max(o.Min, value.Peek()+float64(way)*o.Step))
		if next == value.Peek() {
			return
		}
		value.Set(next)
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("NumberField", "changed", "value", next)
	})
	return root
}

// stepper is minus, rolling text and plus; arrows step too.
func stepper(label string, text func() string, step func(way int)) ui.Element {
	root := ui.Box().BaseStyle(across).Style(s.AlignSelf(s.Start), frameLook, s.Radius(kit.Radius(1)))
	button := func(name, sign string, way int) {
		b := ui.ButtonBase().Label(name+" "+label).BaseStyle(buttonBase, s.Padding(8)).Style(s.TextColor(s.Palette.TextMuted))
		kit.Press(b).OnClick(func() { step(way) }).Children(func() { ui.Text(sign) })
	}
	return root.OnShortcut(0, ui.KeyDown, func() { step(-1) }).OnShortcut(0, ui.KeyUp, func() { step(1) }).Children(func() {
		button("Decrease", "−", -1)
		kit.Numeric(text).BaseStyle(s.Padding(4, 8))
		button("Increase", "+", 1)
	})
}

// stepDigits returns the decimals needed to show a step.
func stepDigits(step float64) int {
	text := strconv.FormatFloat(step, 'f', -1, 64)
	_, fraction, found := strings.Cut(text, ".")
	if !found {
		return 0
	}
	return len(strings.TrimRight(fraction, "0"))
}
