package form

import (
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// Bug is what a BugReport edits; Severity is a choice.
type Bug struct{ Title, Steps, Severity, Attachment string }

// BugReportOptions tune a BugReport.
type BugReportOptions struct {
	// Labels and button copy; Attach tunes the file field.
	Title, Steps, Severity, Attachment, Send string
	Attach                                   FileFieldOptions
}

// BugReport takes title, steps, severity and an attached file.
func BugReport(value *ui.Signal[Bug], severities []string, onSend, onAttach func(), o BugReportOptions) ui.Element {
	if value == nil || len(severities) == 0 {
		panic("form: BugReport needs a value and severities")
	}
	needs("BugReport", "onSend", onSend)
	needs("BugReport", "onAttach", onAttach)
	def(&o.Title, "Title")
	def(&o.Steps, "Steps to reproduce")
	def(&o.Severity, "Severity")
	def(&o.Attachment, "Attachment")
	def(&o.Send, "Send report")
	root, bug := stack(formBase), whole(value)
	return root.Children(func() {
		var title ui.Element
		FieldGroup(o.Title, FieldGroupOptions{}, func() {
			title = piece(root, bug, func(b *Bug) *string { return &b.Title }, textField)
		})
		FieldGroup(o.Steps, FieldGroupOptions{}, func() {
			piece(root, bug, func(b *Bug) *string { return &b.Steps }, area(4, 8))
		})
		FieldGroup(o.Severity, FieldGroupOptions{}, func() {
			piece(root, bug, func(b *Bug) *string { return &b.Severity }, func(v *ui.Signal[string]) ui.Element {
				return choice.Dropdown(o.Severity, severities, v)
			})
		})
		piece(root, bug, func(b *Bug) *string { return &b.Attachment }, func(v *ui.Signal[string]) ui.Element {
			return FileField(o.Attachment, v, onAttach, o.Attach)
		})
		submits(o.Send, sound.Send, title, func() bool {
			b := value.Get()
			return !blank(b.Title) && !blank(b.Steps)
		}, func() {
			b := value.Peek()
			kit.Log("BugReport", "send", "steps", len(b.Steps), "attached", b.Attachment != "")
			onSend()
		})
	})
}
