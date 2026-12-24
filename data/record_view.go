package data

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Section is a titled set of key and value pairs.
type Section struct {
	ID, Title string
	Fields    []Pair
}

// RecordView shows one record's fields in sections; it fades in.
func RecordView[V ui.ListValue[Section]](label string, sections V) ui.Element {
	name := who("RecordView", label)
	bad := name + " needs sections"
	if label == "" {
		panic(bad)
	}
	f := some(name, bad, sections, func(sec Section) string { return sec.ID }, func(all []Section) {
		unique("RecordView", label, all, func(sec Section) string { return sec.Title })
	})
	return ui.Column().BaseStyle(s.Gap(20)).Style(filled).Role(ui.RoleGroup).Label(label).Children(func() {
		f.rows(func(sec Section) {
			box := ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleGroup).Label(sec.Title)
			kit.Arrive(box, kit.From{Y: 8, Fade: 1}, f.after(sec.ID, 60*time.Millisecond)).Children(func() {
				kit.Muted(sec.Title).Style(bold, rem(0.8))
				ui.Column().Style(filled, s.Gap(1)).Dividers(ruled).Children(func() {
					for _, p := range sec.Fields {
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(12), s.Padding(6, 0)).Style(filled).Children(func() {
							kit.Muted(p.Key).Style(s.Width(kit.Space(36)), kept)
							ui.Text(p.Value).Style(rest)
						})
					}
				})
			})
		})
	})
}
