package desktop

import (
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Controls are the quick settings ControlCenter edits.
type Controls struct {
	Wifi, Bluetooth, Focus, Dark bool
	Volume, Brightness           float64
}

// ControlCenterOptions name the four toggles, the sliders and states.
type ControlCenterOptions struct {
	Toggles                     [4]string
	Volume, Brightness, On, Off string
}

var (
	controlBase = s.Of(s.Gap(10), s.Padding(12))
	slideBase   = s.Of(s.Gap(6), s.Padding(10, 12))
	dotLook     = s.Of(kept, pill, eased, bar, muted)
	dotOn       = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
)

// ControlCenter has quick toggles and sliders; cue Toggle.
func ControlCenter(controls *ui.Signal[Controls], o ControlCenterOptions) ui.Element {
	for i, d := range [4]string{"Wi-Fi", "Bluetooth", "Focus", "Dark mode"} {
		def(&o.Toggles[i], d)
	}
	def(&o.Volume, "Sound")
	def(&o.Brightness, "Display")
	def(&o.On, "On")
	def(&o.Off, "Off")
	if controls == nil {
		panic("desktop: ControlCenter needs controls")
	}
	ui.Effect(func() {
		v := controls.Get()
		share("ControlCenter", o.Volume, float32(v.Volume))
		share("ControlCenter", o.Brightness, float32(v.Brightness))
	})
	root := ui.Column().BaseStyle(controlBase).Style(filled, raised, rounded(2)).Role(ui.RoleGroup)
	kit.Arrive(root, kit.From{Scale: 0.96, Fade: 1}, 0)
	return root.Children(func() {
		ui.Box().BaseStyle(s.Gap(8)).Style(filled, halves).Children(func() {
			stagger := kit.Stagger()
			for i, of := range [4]func(*Controls) *bool{
				func(v *Controls) *bool { return &v.Wifi }, func(v *Controls) *bool { return &v.Bluetooth },
				func(v *Controls) *bool { return &v.Focus }, func(v *Controls) *bool { return &v.Dark },
			} {
				stagger(controlToggle(root, controls, of, i, o))
			}
		})
		controlSlide(root, controls, func(v *Controls) *float64 { return &v.Volume }, 0, o.Volume, "volume-x", "volume-2")
		controlSlide(root, controls, func(v *Controls) *float64 { return &v.Brightness }, 1, o.Brightness, "sun", "sun-medium")
	})
}

func controlToggle(root ui.Element, controls *ui.Signal[Controls], of func(*Controls) *bool, i int, o ControlCenterOptions) ui.Element {
	on := func() bool {
		v := controls.Get()
		return *of(&v)
	}
	b := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Padding(8)).Label(o.Toggles[i]).Role(ui.RoleSwitch).Checked(on).
		Style(rounded(1.5), s.MinWidth(0), paper, hoverBlend(s.Palette.Background, s.Palette.Border, 0.4)))
	return b.OnClick(func() {
		v := controls.Peek()
		*of(&v) = !*of(&v)
		controls.Set(v)
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("ControlCenter", "toggled", "index", i, "on", *of(&v))
	}).Children(func() {
		ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			ui.Box().BaseStyle(middle, size(8, 8)).Style(dotLook, s.When(on, dotOn)).Children(func() {
				glyph([4]string{"wifi", "bluetooth", "moon", "sun-medium"}[i], 16)
			})
			ui.Column().Style(rest).Children(func() {
				ui.Text(o.Toggles[i]).Style(rem(0.78), bold, fullLine)
				kit.Muted(pick(on, o.On, o.Off)).ContentTransition(fades).Style(rem(0.7), fullLine)
			})
		})
	})
}

func controlSlide(root ui.Element, controls *ui.Signal[Controls], of func(*Controls) *float64, i int, label, low, high string) {
	read := func() float64 {
		v := controls.Get()
		return *of(&v)
	}
	at := ui.NewSignal(ui.Untrack(read))
	ui.Watch(read, func(v, _ float64) { at.Set(v) })
	ui.Column().BaseStyle(slideBase).Style(filled, rounded(1.5), paper).Children(func() {
		kit.Muted(label).Style(rem(0.72), bold, fullLine)
		ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			glyph(low, 14).Style(muted)
			ui.StepSlider(at, 0, 1, 0.01).Label(label).Style(rest).OnChange(func() {
				v := controls.Peek()
				*of(&v) = at.Peek()
				controls.Set(v)
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("ControlCenter", "slid", "index", i, "percent", int(math.Round(at.Peek()*100)))
			})
			glyph(high, 14).Style(muted)
		})
	})
}
