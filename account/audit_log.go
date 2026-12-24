package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AuditKind is what an audit event touched.
type AuditKind int

const (
	AuditSignIn AuditKind = iota
	AuditChange
	AuditSecurity
	AuditBilling
)

// AuditEvent is one account event.
type AuditEvent struct {
	ID, Actor, Action, Time string
	Kind                    AuditKind
}

// AuditLogOptions word the card.
type AuditLogOptions struct{ Title, Empty string }

var auditLooks = []struct {
	mark string
	ink  s.Color
}{{"log-in", s.Palette.Accent}, {"pencil", s.Palette.TextMuted}, {"shield-alert", s.Palette.Warning}, {"credit-card", s.Palette.Success}}

// AuditLog lists account events on a timeline.
func AuditLog[V ui.ListValue[AuditEvent]](events V, o AuditLogOptions) ui.Element {
	needs("AuditLog", "events", events)
	all := listed("AuditLog", kit.List[AuditEvent](events), func(e AuditEvent) string { return e.ID }, func(list []AuditEvent) {
		for _, e := range list {
			if e.Actor == "" || e.Action == "" || e.Time == "" || e.Kind < AuditSignIn || e.Kind > AuditBilling {
				panic(fmt.Sprintf("account: AuditLog %q needs an actor, action, time and kind", e.ID))
			}
		}
	})
	def(&o.Title, "Audit log")
	def(&o.Empty, "No account events yet")
	return card().Role(ui.RoleList).Children(func() {
		kit.CardHead("history", o.Title, nil)
		ui.Column().BaseStyle(s.Padding(12, 16)).Style(filled).Children(func() {
			ui.Show(all.empty, func() { empty("history", o.Empty) })
			stagger := kit.Stagger()
			all.each(func(id string, item func() AuditEvent) {
				line := ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(12)).Style(filled).Role(ui.RoleListItem)
				stagger(line).Children(func() {
					ui.Column().BaseStyle(s.Width(32), s.Align(s.Center)).Style(kept).Children(func() {
						ui.DynamicOn(func() AuditKind { return item().Kind }, func(kind AuditKind) {
							disc(8, 0.14, auditLooks[kind].ink).Children(func() { glyph(auditLooks[kind].mark, 14) })
						})
						last := func() bool { return all.at(id) == len(all.all.Get())-1 }
						ui.Box().BaseStyle(s.MinHeight(12)).Style(s.Width(1), s.Grow(1), s.Background(s.Palette.Border)).Hidden(last)
					})
					ui.Column().BaseStyle(s.Gap(2), s.Padding(4, 0, 12, 0)).Style(rest).Children(func() {
						ui.RichText(func() {
							ui.Text(func() string { return item().Actor }).Style(bold)
							ui.Text(func() string { return " " + item().Action })
						}).Style(size(0.85), filled)
						kit.Muted(func() string { return item().Time }).Style(size(0.75))
					})
				})
			})
		})
	})
}
