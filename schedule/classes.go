package schedule

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ClassSession is one weekly class.
type ClassSession struct {
	ID, Name, Day, Start, End, Room string
}

// ClassesOptions name the timetable's days.
type ClassesOptions struct{ Days []string }

var (
	weekBase  = s.Of(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(6))
	classBase = s.Of(s.Gap(2), s.Padding(6))
)

// Classes shows a weekly class timetable, one column per day.
func Classes[V ui.ListValue[ClassSession]](classes V, o ClassesOptions) ui.Element {
	read := kit.List[ClassSession](classes)
	if read == nil {
		panic("schedule: Classes needs classes")
	}
	if len(o.Days) == 0 {
		o.Days = []string{"Mon", "Tue", "Wed", "Thu", "Fri"}
	}
	id := func(v ClassSession) string { return v.ID }
	all := ui.NewMemoFunc(func() []ClassSession {
		list := read()
		if len(list) == 0 {
			panic("schedule: Classes needs classes")
		}
		for _, class := range list {
			if class.Name == "" || class.Day == "" || class.Start == "" || class.End == "" || class.Room == "" {
				panic(fmt.Sprintf("schedule: Classes has an invalid class %q", class.Name))
			}
			if !slices.Contains(o.Days, class.Day) {
				panic(fmt.Sprintf("schedule: Classes class %q is on unknown day %q", class.Name, class.Day))
			}
		}
		kit.Unique(list, id, "schedule: Classes")
		return list
	}, nil)
	tints := ui.NewMemoFunc(func() map[string]int {
		tint := map[string]int{}
		for _, class := range all.Get() {
			if _, ok := tint[class.Name]; !ok {
				tint[class.Name] = len(tint) % len(inks)
			}
		}
		return tint
	}, nil)
	return ui.Box().BaseStyle(weekBase).Style(filled).Role(ui.RoleGroup).Children(func() {
		arrive := kit.Stagger()
		for _, day := range o.Days {
			ui.Column().BaseStyle(s.Gap(6)).Style(share).Children(func() {
				ui.Text(day).BaseStyle(s.Padding(0, 0, 4, 0)).Style(rem(0.75), bold, filled, s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
				rows(func() []ClassSession {
					var list []ClassSession
					for _, class := range all.Get() {
						if class.Day == day {
							list = append(list, class)
						}
					}
					return list
				}, id, func(_ string, class func() ClassSession) {
					arrive(classCell(class, func() s.Color { return inks[tints.Get()[class().Name]] }))
				})
			})
		}
	})
}

func classCell(class func() ClassSession, ink func() s.Color) ui.Element {
	cell := ui.Column().BaseStyle(classBase).Style(filled, eased, s.Radius(kit.Space(1.5)), s.Overflow(s.Clip),
		s.TextColor(blend(ink, 0.4)), washed(ink, 0.12, 0.22))
	return barred(cell, 0.75, ink).Children(func() {
		kit.Numeric(func() string { return class().Start + "–" + class().End }).Style(rem(0.6))
		ui.Text(func() string { return class().Name }).Style(rem(0.75), bold)
		ui.Row().Style(s.Gap(kit.Space(1))).Children(func() {
			glyph("map-pin", 10)
			ui.Text(func() string { return class().Room }).Style(rem(0.6), oneLine)
		})
	})
}
