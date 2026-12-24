package data

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Audit is who did what, and when.
type Audit struct{ ID, Who, What, When string }

// AuditTrail lists changes by person; rows stagger in.
func AuditTrail[V ui.ListValue[Audit]](label string, audits V) ui.Element {
	name := who("AuditTrail", label)
	bad := name + " needs audits"
	if label == "" {
		panic(bad)
	}
	f := some(name, bad, audits, func(a Audit) string { return a.ID }, func(all []Audit) {
		for _, a := range all {
			if a.Who == "" || a.What == "" {
				panic(name + " audits need who and what")
			}
		}
	})
	return ui.Column().BaseStyle(s.Gap(12)).Style(filled).Role(ui.RoleList).Label(label).Children(func() {
		f.rows(func(a Audit) {
			row := ui.Row().BaseStyle(rowBase).Style(filled).Role(ui.RoleListItem)
			kit.Arrive(row, kit.From{Y: 8, Fade: 1}, f.after(a.ID, 40*time.Millisecond)).Children(func() {
				display.Avatar(a.Who, nil)
				ui.Column().BaseStyle(stackBase).Style(rest).Children(func() {
					ui.Text(a.Who).Style(bold)
					ui.Text(a.What)
				})
				kit.Muted(a.When).Style(kept)
			})
		})
	})
}
