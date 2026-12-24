package choice

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	stepperBase = s.Of(line, s.Gap(4), s.Padding(2))
	stepperLook = s.Of(s.AlignSelf(s.Start), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	stepBase    = s.Of(center, s.Size(28, 28))
	stepOff     = s.Of(s.Opacity(0.5), s.Hover(s.Background(s.Transparent)), s.Pressed(s.Scale(1)))
)

// NumberStepperOptions tune a NumberStepper.
type NumberStepperOptions struct {
	// Format writes the value; "%.0f" when empty.
	Format string
	// Decrease and Increase format the button names; "Decrease %s".
	Decrease, Increase string
}

// NumberStepper is minus and plus around a rolling value.
func NumberStepper(label string, value *ui.Signal[float64], lo, hi, step float64, o NumberStepperOptions) ui.Element {
	sliderArgs("NumberStepper", label, value, lo, hi, step)
	if step == 0 {
		panic("choice: NumberStepper needs a step")
	}
	if o.Format == "" {
		o.Format = "%.0f"
	}
	if o.Decrease == "" {
		o.Decrease = "Decrease %s"
	}
	if o.Increase == "" {
		o.Increase = "Increase %s"
	}
	root := ui.Row().Label(label).FocusGroup(ui.Horizontal).BaseStyle(stepperBase).Style(stepperLook, s.Radius(kit.Radius(1)))
	move := func(by float64) func() {
		return func() {
			v := stepped(value.Peek()+by, lo, hi, step)
			if v == value.Peek() {
				return
			}
			value.Set(v)
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("NumberStepper", "changed", "value", v)
		}
	}
	root.OnShortcut(0, ui.KeyDown, move(-step)).OnShortcut(0, ui.KeyUp, move(step))
	button := func(name, glyph string, off func() bool, click func()) {
		// Disabled would drop the focus, and the keys with it.
		b := ui.ButtonBase().Label(fmt.Sprintf(name, label)).AccessDisabled(off).OnClick(click).BaseStyle(stepBase)
		kit.Press(b).Style(s.Radius(corner(-0.5, 0)), s.Hover(s.Background(s.Palette.SurfaceHover)), s.When(off, stepOff)).
			Children(func() { ui.Icon(icon.Must(glyph)).Style(small) })
	}
	return root.Children(func() {
		button(o.Decrease, "minus", func() bool { return value.Get() <= lo }, move(-step))
		kit.Numeric(func() string { return fmt.Sprintf(o.Format, value.Get()) }).BaseStyle(s.MinWidth(40)).
			Style(bold, s.TextAlign(s.Center))
		button(o.Increase, "plus", func() bool { return value.Get() >= hi }, move(step))
	})
}
