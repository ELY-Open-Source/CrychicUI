package gallery

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/form"
	"github.com/ELY-Open-Source/CrychicUI/input"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var formEntries = []Entry{
	{451, "FormCard", "form", "Fields on a card with title and actions.", demoFormCard},
	{452, "FormSection", "form", "A titled group of fields with a description.", demoFormSection},
	{453, "FormRow", "form", "Fields side by side, stacking when narrow.", demoFormRow},
	{454, "FieldGroup", "form", "Label, control, help and a shaking error.", demoFieldGroup},
	{455, "FieldBox", "form", "A fieldset with a legend, disabled as a group.", demoFieldBox},
	{456, "InlineForm", "form", "An input and a submit in one row.", demoInlineForm},
	{457, "Wizard", "form", "Steps with Back and Next; pages slide.", demoWizard},
	{458, "StepHeader", "form", "Numbered steps with a filling connector.", demoStepHeader},
	{459, "Survey", "form", "One question at a time.", demoSurvey},
	{460, "ContactForm", "form", "Name, email and message, validated.", demoContactForm},
	{461, "LoginBox", "form", "Email, password and remember me.", demoLoginBox},
	{462, "FeedbackForm", "form", "Stars and a comment.", demoFeedbackForm},
	{463, "NewsletterForm", "form", "Email and subscribe; thanks swaps in.", demoNewsletterForm},
	{464, "AdvancedSearch", "form", "Field, operator and value rules.", demoAdvancedSearch},
	{465, "FilterPanel", "form", "Faceted checks with counts.", demoFilterPanel},
	{466, "SettingsForm", "form", "Grouped switch and select rows.", demoSettingsForm},
	{467, "ProfileForm", "form", "Avatar, name, bio and links.", demoProfileForm},
	{468, "AddressForm", "form", "An address with a country select.", demoAddressForm},
	{469, "PaymentForm", "form", "Card, expiry, CVC and name.", demoPaymentForm},
	{470, "ShippingForm", "form", "Address and delivery speed cards.", demoShippingForm},
}

func init() { register(formEntries...) }

// formWide is a column of width w.
func formWide(w float32, content func()) { ui.Column().Style(s.Width(w)).Children(content) }

// formText is a labeled input that logs its length.
func formText(log func(string), label, key string, v *ui.Signal[string]) {
	form.FieldGroup(label, form.FieldGroupOptions{}, func() { formInput(log, key, v) })
}

func formInput(log func(string), key string, v *ui.Signal[string]) {
	ui.TextInput(v).OnChange(func() { log(fmt.Sprintf("%s: %d chars", key, len(v.Peek()))) })
}

func demoFormCard(log func(string)) {
	name := ui.NewSignal("")
	formWide(380, func() {
		form.FormCard("Workspace", func() { log(fmt.Sprintf("save: %d chars", len(name.Peek()))) }, func() { log("cancel") },
			form.FormCardOptions{Description: "Shown to your team."}, func() { formText(log, "Name", "name", name) })
	})
}

func demoFormSection(log func(string)) {
	city := ui.NewSignal("")
	formWide(380, func() {
		form.FormSection("Billing", form.FormSectionOptions{Description: "Where we send invoices."},
			func() { formText(log, "City", "city", city) })
	})
}

func demoFormRow(log func(string)) {
	first, last := ui.NewSignal(""), ui.NewSignal("")
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		form.FormRow([]func(){
			func() { formText(log, "First name", "First name", first) },
			func() { formText(log, "Last name", "Last name", last) },
		})
	})
}

func demoFieldGroup(log func(string)) {
	handle := ui.NewSignal("ada")
	problem := func() string {
		if len(handle.Get()) < 3 {
			return "Use three letters or more."
		}
		return ""
	}
	formWide(320, func() {
		form.FieldGroup("Handle", form.FieldGroupOptions{Help: "Your public name.", Error: problem},
			func() { formInput(log, "handle", handle) })
	})
}

func demoFieldBox(log func(string)) {
	off, mail := ui.NewSignal(false), ui.NewSignal(true)
	ui.Column().Style(s.Gap(12), s.Width(360)).Children(func() {
		choice.Toggle("Lock notifications", off).OnChange(func() { log(fmt.Sprintf("locked: %v", off.Peek())) })
		form.FieldBox("Notifications", func() {
			ui.Checkbox(mail, "Weekly summary").OnChange(func() { log(fmt.Sprintf("summary: %v", mail.Peek())) })
		}).Disabled(off)
	})
}

func demoInlineForm(log func(string)) {
	email := ui.NewSignal("")
	formWide(380, func() {
		form.InlineForm("Invite by email", email, func() { log(fmt.Sprintf("invite: %d chars", len(email.Peek()))) },
			form.InlineFormOptions{Placeholder: "name@team.com", Submit: "Invite"}).
			OnChange(func() { log(fmt.Sprintf("email: %d chars", len(email.Peek()))) })
	})
}

func demoWizard(log func(string)) {
	at := ui.NewSignal("account")
	steps := []form.Step{{ID: "account", Title: "Account"}, {ID: "team", Title: "Team"}, {ID: "done", Title: "Done"}}
	pages := map[string]string{"account": "Create your account.", "team": "Invite your team.", "done": "All set."}
	formWide(440, func() {
		form.Wizard(steps, at, func(id string) { ui.Text(pages[id]) }, func() { log("finish") }, form.WizardOptions{}).
			OnChange(func() {
				i := slices.IndexFunc(steps, func(p form.Step) bool { return p.ID == at.Peek() })
				log(fmt.Sprintf("step %d", i+1))
			})
	})
}

func demoStepHeader(log func(string)) {
	steps := []form.Step{{ID: "cart", Title: "Cart"}, {ID: "address", Title: "Address"}, {ID: "pay", Title: "Pay"}}
	at := ui.NewSignal(1)
	ui.Column().Style(s.Gap(12), s.Width(440)).Children(func() {
		form.StepHeader(steps, func() string { return steps[at.Get()].ID })
		ui.Button("Next step").Style(s.AlignSelf(s.Start)).OnClick(func() {
			at.Set((at.Peek() + 1) % len(steps))
			log(fmt.Sprintf("step %d", at.Peek()+1))
		})
	})
}

func demoSurvey(log func(string)) {
	answers := ui.NewSignalFunc(map[string]string{}, nil)
	qs := []form.Question{
		{ID: "pace", Text: "How often do you ship?", Options: []form.Answer{{ID: "daily", Text: "Daily"},
			{ID: "weekly", Text: "Weekly"}, {ID: "monthly", Text: "Monthly"}}},
		{ID: "size", Text: "Team size?", Options: []form.Answer{{ID: "one", Text: "Just me"},
			{ID: "few", Text: "2 to 10"}, {ID: "many", Text: "More"}}},
	}
	formWide(380, func() {
		form.Survey(qs, answers, form.SurveyOptions{OnBack: func() { log("back") }}).
			OnChange(func() { log(fmt.Sprintf("answers: %v", answers.Peek())) })
	})
}

func demoContactForm(log func(string)) {
	v := ui.NewSignal(form.Contact{})
	formWide(380, func() {
		form.ContactForm(v, func() { log(fmt.Sprintf("send: %d chars", len(v.Peek().Message))) }, form.ContactFormOptions{}).
			OnChange(func() {
				now := v.Peek()
				log(fmt.Sprintf("edit: %d, %d, %d chars", len(now.Name), len(now.Email), len(now.Message)))
			})
	})
}

func demoLoginBox(log func(string)) {
	v, failed := ui.NewSignal(form.Login{}), ui.NewSignal(false)
	problem := func() string {
		if failed.Get() {
			return "That password is wrong."
		}
		return ""
	}
	formWide(360, func() {
		form.LoginBox(v, func() {
			failed.Set(!failed.Peek())
			log(fmt.Sprintf("sign in, remember %v", v.Peek().Remember))
		}, form.LoginBoxOptions{Error: problem}).OnChange(func() {
			log(fmt.Sprintf("edit: email %d chars, remember %v", len(v.Peek().Email), v.Peek().Remember))
		})
	})
}

func demoFeedbackForm(log func(string)) {
	v := ui.NewSignal(form.Feedback{})
	formWide(380, func() {
		form.FeedbackForm(v, func() { log(fmt.Sprintf("send: %d stars", v.Peek().Rating)) }, form.FeedbackFormOptions{}).
			OnChange(func() { log(fmt.Sprintf("rating %d", v.Peek().Rating)) })
	})
}

func demoNewsletterForm(log func(string)) {
	email := ui.NewSignal("")
	formWide(400, func() {
		form.NewsletterForm(email, func() { log("subscribed") }, form.NewsletterFormOptions{}).
			OnChange(func() { log(fmt.Sprintf("email: %d chars", len(email.Peek()))) })
	})
}

func demoAdvancedSearch(log func(string)) {
	rules := ui.NewSignalFunc([]form.Rule{{Field: "Title", Op: "contains"}}, nil)
	formWide(560, func() {
		form.AdvancedSearch([]string{"Title", "Author", "Tag"}, rules,
			func() { log(fmt.Sprintf("search with %d rules", len(rules.Peek()))) }, form.AdvancedSearchOptions{}).
			OnChange(func() { log(fmt.Sprintf("rules: %d", len(rules.Peek()))) })
	})
}

func demoFilterPanel(log func(string)) {
	picked := ui.NewSignalFunc([]form.Filter(nil), nil)
	facets := []form.Facet{{ID: "color", Title: "Color", Options: []string{"Red", "Blue", "Green"}, Counts: []int{12, 8, 3}},
		{ID: "size", Title: "Size", Options: []string{"S", "M", "L"}, Counts: []int{4, 9, 6}}}
	formWide(300, func() {
		form.FilterPanel(facets, picked, form.FilterPanelOptions{}).
			OnChange(func() { log(fmt.Sprintf("filters: %d", len(picked.Peek()))) })
	})
}

func demoSettingsForm(log func(string)) {
	sounds, mail, theme := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal("System")
	formWide(440, func() {
		form.SettingsForm([]form.SettingGroup{
			{Title: "General", Settings: []form.Setting{{Title: "Sounds", Description: "Play cues on actions.", On: sounds},
				{Title: "Theme", Choice: theme, Choices: []string{"System", "Light", "Dark"}}}},
			{Title: "Email", Settings: []form.Setting{{Title: "Digest", Description: "A weekly summary.", On: mail}}},
		}).OnChange(func() {
			log(fmt.Sprintf("sounds %v, theme %s, digest %v", sounds.Peek(), theme.Peek(), mail.Peek()))
		})
	})
}

func demoProfileForm(log func(string)) {
	v := ui.NewSignalFunc(form.Profile{Name: "Ada Lovelace"}, nil)
	formWide(420, func() {
		form.ProfileForm(v, func() { log(fmt.Sprintf("saved with %d links", len(v.Peek().Links))) }, form.ProfileFormOptions{}).
			OnChange(func() { log(fmt.Sprintf("edit: name %d chars, %d links", len(v.Peek().Name), len(v.Peek().Links))) })
	})
}

func demoAddressForm(log func(string)) {
	addr, country := ui.NewSignal(input.Address{}), ui.NewSignal("Canada")
	formWide(420, func() {
		form.AddressForm(addr, country, []string{"Canada", "Japan", "Germany"}, form.AddressFormOptions{}).
			OnChange(func() { log(fmt.Sprintf("%s, street %d chars", country.Peek(), len(addr.Peek().Street))) })
	})
}

func demoPaymentForm(log func(string)) {
	v := ui.NewSignal(form.Payment{})
	formWide(420, func() {
		form.PaymentForm(v, func() { log("pay") }, form.PaymentFormOptions{}).
			OnChange(func() { log(fmt.Sprintf("edit: card number %d chars", len(v.Peek().Number))) })
	})
}

func demoShippingForm(log func(string)) {
	v := ui.NewSignal(form.Shipping{Speed: "standard"})
	speeds := []form.Speed{{ID: "standard", Name: "Standard", Detail: "Free, 5 to 7 days"},
		{ID: "express", Name: "Express", Detail: "$12, next day"}}
	formWide(420, func() {
		form.ShippingForm(v, speeds, form.ShippingFormOptions{}).OnChange(func() {
			i := slices.IndexFunc(speeds, func(p form.Speed) bool { return p.ID == v.Peek().Speed })
			log("speed " + speeds[i].Name)
		})
	})
}
