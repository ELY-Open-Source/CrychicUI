package health

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Range is where a vital reading sits.
type Range int

const (
	InRange Range = iota
	High
	Low
)

// Vital is one reading; Value is shown as given.
type Vital struct {
	ID, Name, Value, Unit, Icon string
	Range                       Range
}

// VitalsOptions word the grid; Ranges are normal, high and low.
type VitalsOptions struct {
	Title  string
	Ranges [3]string
}

// Vitals lays readings out as tiles marked by range.
func Vitals[V ui.ListValue[Vital]](vitals V, o VitalsOptions) ui.Element {
	def(&o.Title, "Vitals")
	read, id := kit.List[Vital](vitals), func(v Vital) string { return v.ID }
	now := ui.NewMemoFunc(func() (all []Vital) {
		if read != nil {
			all = read()
		}
		if len(all) == 0 {
			panic(fmt.Sprintf("health: Vitals %q needs readings", o.Title))
		}
		names := make([]string, len(all))
		for i, v := range all {
			if strings.TrimSpace(v.Value) == "" || v.Icon == "" || v.Range < InRange || v.Range > Low {
				panic(fmt.Sprintf("health: Vitals reading %q needs a value, an icon and a range", v.Name))
			}
			names[i] = v.Name
		}
		unique("Vitals", names)
		kit.Unique(all, id, fmt.Sprintf("health: Vitals %q", o.Title))
		return all
	}, nil)
	for i, r := range [...]string{"Normal", "High", "Low"} {
		def(&o.Ranges[i], r)
	}
	return card().Role(ui.RoleList).Label(o.Title).Children(func() {
		kit.CardHead("activity", o.Title, nil)
		ui.Box().BaseStyle(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(8), s.Padding(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, id, func(_ string, vital func() Vital) { arrive(vitalCell(vital, o.Ranges)) })
		})
	})
}

// vitalCell is one reading, tinted by its range.
func vitalCell(vital func() Vital, ranges [3]string) ui.Element {
	inks := [3]s.Color{s.Palette.Success, s.Palette.Danger, s.Palette.Warning}
	ink := func() s.Color { return inks[vital().Range] }
	cell := ui.Column().BaseStyle(s.Gap(6), s.Padding(12)).Style(s.MinWidth(0), s.Radius(kit.Radius(1)), s.BorderWidth(1),
		s.BorderColor(s.Palette.Border), s.Background(func() s.Color { return ink().Alpha(0.04) }))
	return cell.Children(func() {
		ui.Box().BaseStyle(pillBase).Style(filled).Children(func() {
			glyph(func() string { return vital().Icon }, 16).Style(s.TextColor(ink))
			kit.Muted(func() string { return vital().Name }).Style(rem(0.7), restLine)
		})
		ui.Box().BaseStyle(across, s.Align(s.End), s.Gap(4)).Style(filled).Children(func() {
			kit.Numeric(func() string { return vital().Value }).Style(rem(1.2), bold, s.MinWidth(0), s.SingleLine(true))
			kit.Muted(func() string { return vital().Unit }).BaseStyle(s.MaxWidth(56)).Style(rem(0.66), kept, s.SingleLine(true))
		})
		ui.Row().Children(func() { kit.Chip(func() string { return ranges[vital().Range] }, ink) })
	})
}
