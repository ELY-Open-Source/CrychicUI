package form

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// InviteFormOptions tune an InviteForm.
type InviteFormOptions struct {
	// Labels, placeholder, button copy and the bad-address error.
	Emails, Placeholder, Role, Send, EmailError string
}

// InviteForm collects emails as chips and a role to invite.
func InviteForm(emails *ui.Signal[[]string], role *ui.Signal[string], roles []string, onSend func(), o InviteFormOptions) ui.Element {
	if emails == nil || role == nil || len(roles) == 0 {
		panic("form: InviteForm needs emails, a role and roles")
	}
	needs("InviteForm", "onSend", onSend)
	def(&o.Emails, "Emails")
	def(&o.Placeholder, "name@team.com, then Enter")
	def(&o.Role, "Role")
	def(&o.Send, "Send invites")
	def(&o.EmailError, "Remove the addresses that are not emails.")
	root, draft := stack(formBase), ui.NewSignal("")
	bad := func() bool {
		return slices.ContainsFunc(emails.Get(), func(e string) bool { return !emailPattern.MatchString(e) })
	}
	return root.Children(func() {
		FieldGroup(o.Emails, FieldGroupOptions{Error: when(bad, o.EmailError)}, func() {
			edited(root, input.TagInput(emails, draft, input.TagInputOptions{Placeholder: o.Placeholder}))
		})
		var as ui.Element
		FieldGroup(o.Role, FieldGroupOptions{}, func() { as = edited(root, choice.Dropdown(o.Role, roles, role)) })
		submits(o.Send, sound.Send, as, func() bool { return len(emails.Get()) > 0 && !bad() }, func() {
			kit.Log("InviteForm", "send", "count", len(emails.Peek()))
			onSend()
		})
	})
}
