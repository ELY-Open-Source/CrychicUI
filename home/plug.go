package home

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PlugOptions word the plug; zero Today hides the day's use.
type PlugOptions struct {
	Room, Watts, Used, Switch string
	// Today follows; nil hides the day's use too.
	Today func() float64
}

// Plug switches an outlet, showing its draw; cue Toggle.
func Plug[V ui.FloatValue](name string, on *ui.Signal[bool], watts V, o PlugOptions) ui.Element {
	text := fmt.Sprintf("home: Plug %q needs an on state, 0 to 1e5 watts and 0 to 1e6 kWh today", name)
	read := num(watts)
	if strings.TrimSpace(name) == "" || on == nil || read == nil {
		panic(text)
	}
	def(&o.Watts, "%s W")
	def(&o.Used, "%s kWh today")
	def(&o.Switch, "Switch %s")
	if o.Today == nil {
		o.Today = always(0.0)
	}
	load := valid(read, func(v float64) bool { return v >= 0 && v <= 1e5 }, text)
	today := valid(o.Today, func(v float64) bool { return v >= 0 && v <= 1e6 }, text)
	root := card(s.Padding(16)).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Row().BaseStyle(lineBase).Style(filled).Children(func() {
			tile(pick(on.Get, "plug-zap", "plug"), always(s.Palette.Warning), 11, on.Get)
			heading(name, 0.92, 2, func() {
				ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
					kit.Numeric(func() string {
						draw := load.Get()
						if !on.Get() {
							draw = 0
						}
						return fmt.Sprintf(o.Watts, strconv.FormatFloat(draw, 'f', 1, 64))
					}).Style(s.FontSize(kit.Rem(0.8)), bold, s.MinWidth(0), s.SingleLine(true),
						s.TextColor(pick(on.Get, s.Palette.Warning, s.Palette.TextMuted)))
					line(func() string { return fmt.Sprintf(o.Used, strconv.FormatFloat(today.Get(), 'f', 2, 64)) }, 0.72).
						Style(muted, s.Grow(1)).Hidden(func() bool { return today.Get() == 0 })
				})
				place(o.Room)
			})
			toggle(root, "Plug", fmt.Sprintf(o.Switch, name), on)
		})
	})
}
