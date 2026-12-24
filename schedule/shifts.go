package schedule

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Shift is one staff shift; Role is optional.
type Shift struct {
	ID, Name, Role, Day, Start, End string
}

// ShiftsOptions word the roster.
type ShiftsOptions struct{ Title string }

// shiftKey is a shift's ID or a day's name.
type shiftKey struct {
	head bool
	id   string
}

type shiftLine struct {
	key   shiftKey
	shift Shift
}

// Shifts shows staff shifts grouped by day.
func Shifts[V ui.ListValue[Shift]](shifts V, o ShiftsOptions) ui.Element {
	read := kit.List[Shift](shifts)
	if read == nil {
		panic("schedule: Shifts needs shifts")
	}
	def(&o.Title, "Shifts")
	all := ui.NewMemoFunc(func() []Shift {
		list := read()
		if len(list) == 0 {
			panic("schedule: Shifts needs shifts")
		}
		for _, shift := range list {
			if shift.Name == "" || shift.Day == "" || shift.Start == "" || shift.End == "" {
				panic(fmt.Sprintf("schedule: Shifts has an invalid shift for %q", shift.Name))
			}
		}
		kit.Unique(list, func(v Shift) string { return v.ID }, fmt.Sprintf("schedule: Shifts %q", o.Title))
		return list
	}, nil)
	return card().Children(func() {
		kit.CardHead("briefcase", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(len(all.Get())) }, s.Palette.Accent)
		})
		ui.Column().BaseStyle(s.Padding(4, 0, 8, 0)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(func() []shiftLine { return byDay(all.Get()) }, func(l shiftLine) shiftKey { return l.key }, func(k shiftKey, line func() shiftLine) {
				if k.head {
					kit.Muted(k.id).BaseStyle(s.Padding(8, 12, 4, 12)).Style(rem(0.7), bold)
					return
				}
				arrive(shiftRow(func() Shift { return line().shift }))
			})
		})
	})
}

// byDay puts each day's name before its shifts.
func byDay(all []Shift) []shiftLine {
	var days []string
	by := map[string][]shiftLine{}
	for _, shift := range all {
		if by[shift.Day] == nil {
			days = append(days, shift.Day)
		}
		by[shift.Day] = append(by[shift.Day], shiftLine{shiftKey{id: shift.ID}, shift})
	}
	var out []shiftLine
	for _, day := range days {
		out = append(append(out, shiftLine{key: shiftKey{true, day}}), by[day]...)
	}
	return out
}

func shiftRow(shift func() Shift) ui.Element {
	name := func() string { return shift().Name }
	return ui.Box().BaseStyle(rowBase).Style(filled, hovering).Children(func() {
		face(name)
		ui.Column().Style(flexible).Children(func() {
			ui.Text(name).Style(rem(0.85), bold, oneLine)
			ui.Show(func() bool { return shift().Role != "" }, func() {
				kit.Muted(func() string { return shift().Role }).Style(rem(0.7), oneLine)
			})
		})
		ui.Box().BaseStyle(badgeBase).Style(kept, round, s.Background(s.Palette.Accent.Alpha(0.1)), s.TextColor(s.Palette.Accent)).Children(func() {
			glyph("clock", 12)
			kit.Numeric(func() string { return shift().Start + "–" + shift().End }).Style(rem(0.7), bold)
		})
	})
}
