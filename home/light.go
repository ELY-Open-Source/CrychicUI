package home

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LightOptions word the light; Tones are warm, daylight and cool.
type LightOptions struct {
	Room, Off, Level, Brightness, Switch string
	Tones                                [3]string
}

var toneBase = s.Of(row, s.Justify(s.Center), s.Padding(6, 8))

// Light switches a lamp, dims and tints it; cue Toggle.
func Light(name string, on *ui.Signal[bool], level *ui.Signal[float64], tone *ui.Signal[int], o LightOptions) ui.Element {
	if strings.TrimSpace(name) == "" || on == nil || level == nil || tone == nil {
		panic(fmt.Sprintf("home: Light %q needs a name, an on state, a level and a tone", name))
	}
	def(&o.Off, "Off")
	def(&o.Level, "%d%%")
	def(&o.Brightness, "Brightness")
	def(&o.Switch, "Switch %s")
	for i, s := range [...]string{"Warm", "Daylight", "Cool"} {
		def(&o.Tones[i], s)
	}
	text := fmt.Sprintf("home: Light %q needs a level of 0.01 to 1 and a tone of 0 to 2", name)
	shine := valid(level.Get, func(v float64) bool { return v >= 0.01 && v <= 1 }, text)
	hue := valid(tone.Get, func(v int) bool { return v >= 0 && v <= 2 }, text)
	inks := [3]func() s.Color{always(s.Palette.Warning), mix(s.Palette.Warning, s.Palette.Background, 0.55), always(s.Palette.Accent)}
	off := func() bool { return !on.Get() }
	root := card(cardBase).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Row().BaseStyle(lineBase).Style(filled).Children(func() {
			tile(pick(on.Get, "lightbulb", "lightbulb-off"), func() s.Color { return inks[hue.Get()]() }, 11, on.Get)
			heading(name, 0.92, 2, func() { place(o.Room) })
			kit.Numeric(func() string {
				if at := shine.Get(); on.Get() {
					return fmt.Sprintf(o.Level, percent(at))
				}
				return o.Off
			}).Style(s.FontSize(kit.Rem(0.85)), bold, kept, s.TextColor(pick(on.Get, s.Palette.Text, s.Palette.TextMuted)))
			toggle(root, "Light", fmt.Sprintf(o.Switch, name), on)
		})
		ui.StepSlider(level, 0.01, 1, 0.01).Label(o.Brightness).Style(filled).Disabled(off).OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("Light", "dimmed", "percent", percent(level.Peek()))
		})
		ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
			for i, word := range o.Tones {
				chosen := func() bool { return hue.Get() == i }
				b := kit.Press(ui.ButtonBase().BaseStyle(toneBase).Label(word).Checked(chosen).Disabled(off).
					Style(share, pill, s.BorderWidth(1), s.BorderColor(s.Palette.Border), picked,
						fill(s.Palette.Background, s.Palette.SurfaceHover, 1, chosen, 0.08)))
				b.OnClick(func() {
					if tone.Peek() == i {
						return
					}
					tone.Set(i)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Light", "tone", "index", i)
				}).Children(func() {
					ui.Row().BaseStyle(row, s.Gap(6)).Children(func() {
						ui.Box().BaseStyle(s.Size(10, 10)).Style(kept, pill, s.Background(inks[i]))
						line(word, 0.74)
					})
				})
			}
		})
	})
}
