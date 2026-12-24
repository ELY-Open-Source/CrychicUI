package home

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SensorKind is what a contact sensor guards.
type SensorKind int

const (
	DoorSensor SensorKind = iota
	WindowSensor
)

// Sensor is one contact sensor; Since is shown as given.
type Sensor struct {
	ID, Name, Room, Since string
	Kind                  SensorKind
	Open                  bool
}

// SensorsOptions word the list; Count takes the open count.
type SensorsOptions struct{ Title, Open, Closed, AllClosed, Count, Empty string }

var sensorBase = s.Of(row, s.Gap(12), s.Padding(8, 12))

// Sensors lists door and window sensors with their state.
func Sensors[V ui.ListValue[Sensor]](sensors V, o SensorsOptions) ui.Element {
	def(&o.Title, "Sensors")
	def(&o.Open, "Open")
	def(&o.Closed, "Closed")
	def(&o.AllClosed, "All closed")
	def(&o.Count, "%d open")
	def(&o.Empty, "No sensors yet")
	read := kit.List[Sensor](sensors)
	if read == nil {
		panic(fmt.Sprintf("home: Sensors %q requires non-nil sensors", o.Title))
	}
	list := listed(read, func(it Sensor) string { return it.ID }, fmt.Sprintf("home: Sensors %q", o.Title), func(all []Sensor) {
		for _, it := range all {
			if it.Kind < DoorSensor || it.Kind > WindowSensor {
				panic(fmt.Sprintf("home: Sensors sensor %q has an unknown kind", it.Name))
			}
		}
		unique("Sensors", column(all, func(it Sensor) string { return it.Name }))
	})
	empty := func() bool { return len(list.all.Get()) == 0 }
	open := ui.NewMemo(func() int {
		n := 0
		for _, it := range list.all.Get() {
			if it.Open {
				n++
			}
		}
		return n
	})
	return card().Role(ui.RoleList).Children(func() {
		kit.CardHead("shield-check", o.Title, func() {
			ui.Show(empty, nil, func() {
				any := func() bool { return open.Get() > 0 }
				kit.Chip(func() string {
					if any() {
						return fmt.Sprintf(o.Count, open.Get())
					}
					return o.AllClosed
				}, pick(any, s.Palette.Warning, s.Palette.Success))
			})
		})
		ui.Column().BaseStyle(s.Padding(6, 0)).Style(filled).Children(func() {
			ui.Show(empty, func() {
				kit.Muted(o.Empty).BaseStyle(s.Padding(20, 12)).Style(s.FontSize(kit.Rem(0.8)), filled, s.TextAlign(s.Center))
			})
			stagger := kit.Stagger()
			list.each(func(_ string, item func() Sensor) {
				line := ui.Row().BaseStyle(sensorBase).Style(filled).Role(ui.RoleListItem)
				stagger(line).Children(func() { sensorRow(item, o) })
			})
		})
	})
}

// sensorRow is a sensor's icon, name, place and state.
func sensorRow(item func() Sensor, o SensorsOptions) {
	open := func() bool { return item().Open }
	tile(func() string {
		switch it := item(); {
		case it.Kind == WindowSensor:
			return "app-window"
		case it.Open:
			return "door-open"
		}
		return "door-closed"
	}, always(s.Palette.Warning), 9, open)
	heading(func() string { return item().Name }, 0.84, 1, func() {
		ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
			line(func() string { return item().Room }, 0.7).BaseStyle(s.MaxWidth(112)).Style(muted, kept).
				Hidden(func() bool { return item().Room == "" })
			line(func() string { return item().Since }, 0.7).Style(muted, s.Grow(1)).
				Hidden(func() bool { return item().Since == "" })
		})
	})
	ui.DynamicOn(open, func(open bool) {
		state, ink := o.Closed, s.Palette.Success
		if open {
			state, ink = o.Open, s.Palette.Warning
		}
		kit.Arrive(kit.Chip(state, ink), kit.From{Scale: 0.8, Fade: 1}, 0)
	})
}
