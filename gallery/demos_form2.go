package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/form"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var formEntries2 = []Entry{
	{471, "BugReport", "form", "Title, steps, severity and a file.", demoBugReport},
	{472, "InviteForm", "form", "Emails as chips and a role.", demoInviteForm},
	{473, "TypeToConfirm", "form", "Type a name to enable a destructive action.", demoTypeToConfirm},
	{474, "DynamicFields", "form", "Add and remove fields of chosen kinds.", demoDynamicFields},
	{475, "ConditionalField", "form", "A field that springs open under a switch.", demoConditionalField},
	{476, "ActionBar", "form", "Save and Cancel slide up when dirty.", demoActionBar},
	{477, "DirtyBar", "form", "Unsaved changes, with Discard and Save.", demoDirtyBar},
	{478, "ErrorSummary", "form", "Errors that focus their fields.", demoErrorSummary},
	{479, "HelpPopover", "form", "A ? that opens field help.", demoHelpPopover},
	{480, "RequiredLegend", "form", "The * Required note.", demoRequiredLegend},
	{481, "AutosaveForm", "form", "Saves after a pause; status cross-fades.", demoAutosaveForm},
	{482, "ReviewStep", "form", "A read-only summary with Edit links.", demoReviewStep},
	{483, "FileField", "form", "A dropped file with remove and browse.", demoFileField},
	{484, "ImageField", "form", "An image preview with replace and remove.", demoImageField},
	{485, "Consent", "form", "A terms check that enables submit.", demoConsent},
	{486, "ScheduleField", "form", "A date and time pair.", demoScheduleField},
	{487, "NumberRange", "form", "Min and max kept in order.", demoNumberRange},
	{488, "Repeater", "form", "Groups of fields added and removed.", demoRepeater},
	{489, "QuestionBlock", "form", "Prompt, hint and a counted answer.", demoQuestionBlock},
	{490, "FormResult", "form", "A success or error panel replacing the form.", demoFormResult},
}

func init() { register(formEntries2...) }

func demoBugReport(log func(string)) {
	v := ui.NewSignal(form.Bug{Severity: "Medium"})
	formWide(440, func() {
		form.BugReport(v, []string{"Low", "Medium", "High"}, func() { log("send") }, func() {
			now := v.Peek()
			now.Attachment = "/tmp/crash.log"
			v.Set(now)
			log("attach")
		}, form.BugReportOptions{}).
			OnChange(func() { log(fmt.Sprintf("edit: title %d chars, %s", len(v.Peek().Title), v.Peek().Severity)) })
	})
}

func demoInviteForm(log func(string)) {
	emails, role := ui.NewSignalFunc([]string(nil), nil), ui.NewSignal("Member")
	formWide(440, func() {
		form.InviteForm(emails, role, []string{"Member", "Admin", "Viewer"},
			func() { log(fmt.Sprintf("invite %d", len(emails.Peek()))) }, form.InviteFormOptions{}).
			OnChange(func() { log(fmt.Sprintf("%d emails, %s", len(emails.Peek()), role.Peek())) })
	})
}

func demoTypeToConfirm(log func(string)) {
	typed := ui.NewSignal("")
	formWide(380, func() {
		form.TypeToConfirm("acme-prod", typed, func() { log("deleted") }, form.TypeToConfirmOptions{}).
			OnChange(func() { log(fmt.Sprintf("typed %d chars", len(typed.Peek()))) })
	})
}

func demoDynamicFields(log func(string)) {
	fields := ui.NewSignalFunc([]form.DynamicField{{Kind: "Phone"}}, nil)
	formWide(460, func() {
		form.DynamicFields(fields, []string{"Phone", "Website", "Note"}, form.DynamicFieldsOptions{}).
			OnChange(func() { log(fmt.Sprintf("fields: %d", len(fields.Peek()))) })
	})
}

func demoConditionalField(log func(string)) {
	on, city := ui.NewSignal(false), ui.NewSignal("")
	formWide(380, func() {
		form.ConditionalField("Ship to another address", on, func() { formText(log, "City", "city", city) }).
			OnChange(func() { log(fmt.Sprintf("other address: %v", on.Peek())) })
	})
}

func demoActionBar(log func(string)) {
	name, saved := ui.NewSignal("Ada"), ui.NewSignal("Ada")
	ui.Column().Style(s.Size(420, 260)).Children(func() {
		form.ActionBar(func() bool { return name.Get() != saved.Get() }, func() {
			saved.Set(name.Peek())
			log("save")
		}, func() {
			name.Set(saved.Peek())
			log("cancel")
		}, form.ActionBarOptions{}, func() {
			ui.Column().Style(s.Padding(12)).Children(func() { formText(log, "Display name", "name", name) })
		})
	})
}

func demoDirtyBar(log func(string)) {
	dirty := ui.NewSignal(true)
	set := func(on bool, what string) func() {
		return func() {
			dirty.Set(on)
			log(what)
		}
	}
	ui.Column().Style(s.Gap(12), s.Width(420)).Children(func() {
		ui.Button("Make a change").Style(s.AlignSelf(s.Start)).OnClick(set(true, "changed"))
		form.DirtyBar(dirty, set(false, "discard"), set(false, "save"), form.DirtyBarOptions{})
	})
}

func demoErrorSummary(log func(string)) {
	name, email := ui.NewSignal(""), ui.NewSignal("ada@")
	var nameField, emailField ui.Element
	errs := func() []feedback.FormError {
		var out []feedback.FormError
		if name.Get() == "" {
			out = append(out, feedback.FormError{ID: "name", Message: "Enter your name.", Field: nameField})
		}
		if !emailOK(email.Get()) {
			out = append(out, feedback.FormError{ID: "email", Message: "Finish the email address.", Field: emailField})
		}
		return out
	}
	field := func(v *ui.Signal[string], label, key string) ui.Element {
		return ui.TextInput(v).Label(label).OnChange(func() {
			log(fmt.Sprintf("%s: %d chars, %d errors", key, len(v.Peek()), len(ui.Untrack(errs))))
		})
	}
	ui.Column().Style(s.Gap(10), s.Width(400)).Children(func() {
		// The summary stands above the fields it needs.
		top := ui.Column().Style(s.Width(s.Fill))
		nameField, emailField = field(name, "Name", "name"), field(email, "Email", "email")
		top.Children(func() { form.ErrorSummary(errs, form.ErrorSummaryOptions{}) })
	})
}

// emailOK is the demo's own rough check.
func emailOK(s string) bool {
	for i := 1; i < len(s)-1; i++ {
		if s[i] == '@' {
			return true
		}
	}
	return false
}

func demoHelpPopover(log func(string)) {
	ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
		ui.Text("Slug")
		form.HelpPopover("About the slug", "The slug is the last part of the page's link.",
			form.HelpPopoverOptions{OnClick: func() { log("help") }})
	})
}

func demoRequiredLegend(log func(string)) {
	form.RequiredLegend(form.RequiredLegendOptions{})
}

func demoAutosaveForm(log func(string)) {
	note, edits := ui.NewSignal(""), ui.NewSignal(uint64(0))
	formWide(400, func() {
		form.AutosaveForm(edits, form.AutosaveFormOptions{}, func() {
			form.FieldGroup("Note", form.FieldGroupOptions{}, func() {
				ui.TextArea(note).Lines(3, 6).OnChange(func() { edits.Set(edits.Peek() + 1) })
			})
		}).OnChange(func() { log(fmt.Sprintf("saved %d chars", len(note.Peek()))) })
	})
}

func demoReviewStep(log func(string)) {
	sections := []form.ReviewSection{
		{ID: "contact", Title: "Contact", Items: []display.KeyValuePair{{ID: "name", Key: "Name", Value: "Ada Lovelace"},
			{ID: "email", Key: "Email", Value: "ada@example.com"}}},
		{ID: "shipping", Title: "Shipping", Items: []display.KeyValuePair{{ID: "city", Key: "City", Value: "London"},
			{ID: "speed", Key: "Speed", Value: "Express"}}},
	}
	formWide(420, func() {
		form.ReviewStep(sections, func(id string) {
			i := slices.IndexFunc(sections, func(p form.ReviewSection) bool { return p.ID == id })
			log(fmt.Sprintf("edit section %d", i+1))
		}, form.ReviewStepOptions{})
	})
}

func demoFileField(log func(string)) {
	path := ui.NewSignal("")
	formWide(420, func() {
		form.FileField("Attachment", path, func() {
			path.Set("/Users/ada/report.pdf")
			log("browse")
		}, form.FileFieldOptions{}).OnChange(func() { log(fmt.Sprintf("file set: %v", path.Peek() != "")) })
	})
}

func demoImageField(log func(string)) {
	path, n := ui.NewSignal("photo-1.png"), ui.NewSignal(0)
	preview := func() *ui.Bitmap {
		if path.Get() == "" {
			return nil
		}
		return photos()[n.Get()%len(photos())]
	}
	formWide(420, func() {
		form.ImageField("Cover photo", path, preview, func() {
			n.Set(n.Peek() + 1)
			path.Set(fmt.Sprintf("photo-%d.png", n.Peek()+1))
			log("pick")
		}, form.ImageFieldOptions{}).OnChange(func() { log(fmt.Sprintf("image set: %v", path.Peek() != "")) })
	})
}

func demoConsent(log func(string)) {
	agreed := ui.NewSignal(false)
	formWide(380, func() {
		form.Consent("I accept the terms of service", agreed, func() { log("continue") }, form.ConsentOptions{}).
			OnChange(func() { log(fmt.Sprintf("agreed: %v", agreed.Peek())) })
	})
}

func demoScheduleField(log func(string)) {
	at := ui.NewSignal(time.Date(2026, 11, 2, 9, 30, 0, 0, time.Local))
	formWide(420, func() {
		form.ScheduleField("Starts", at, form.ScheduleFieldOptions{}).OnChange(func() { log(at.Peek().Format("Jan 2 15:04")) })
	})
}

func demoNumberRange(log func(string)) {
	low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
	formWide(400, func() {
		form.NumberRange("Price", low, high, 0, 500, 5, form.NumberRangeOptions{}).
			OnChange(func() { log(fmt.Sprintf("%g to %g", low.Peek(), high.Peek())) })
	})
}

// guest is one group the Repeater demo edits.
type guest struct{ Name, Email string }

func demoRepeater(log func(string)) {
	guests := ui.NewSignalFunc([]guest{{}}, nil)
	formWide(440, func() {
		form.Repeater(guests, func(i func() int, g *ui.Signal[guest]) {
			name := ui.NewSignal(g.Peek().Name)
			ui.Watch(g.Get, func(now, _ guest) { name.Set(now.Name) })
			ui.DynamicOn(i, func(at int) {
				form.FieldGroup(fmt.Sprintf("Guest %d name", at+1), form.FieldGroupOptions{}, func() {
					ui.TextInput(name).OnChange(func() {
						now := g.Peek()
						now.Name = name.Peek()
						g.Set(now)
						log(fmt.Sprintf("guest %d name: %d chars", at+1, len(now.Name)))
					})
				})
			})
		}, form.RepeaterOptions{}).OnChange(func() { log(fmt.Sprintf("guests: %d", len(guests.Peek()))) })
	})
}

func demoQuestionBlock(log func(string)) {
	answer := ui.NewSignal("")
	formWide(420, func() {
		form.QuestionBlock("What should we build next?", answer, form.QuestionBlockOptions{Hint: "A sentence or two is plenty."}).
			OnChange(func() { log(fmt.Sprintf("answer: %d chars", len(answer.Peek()))) })
	})
}

func demoFormResult(log func(string)) {
	outcome, tries := ui.NewSignal(form.Pending), 0
	formWide(400, func() {
		form.FormResult(outcome.Get, func() {
			outcome.Set(form.Pending)
			log("back to the form")
		}, form.FormResultOptions{}, func() {
			ui.Button("Send").Style(s.AlignSelf(s.Start)).OnClick(func() {
				tries++
				if tries > 1 {
					outcome.Set(form.Succeeded)
				} else {
					outcome.Set(form.Failed)
				}
				log(fmt.Sprintf("send, try %d", tries))
			})
		})
	})
}
