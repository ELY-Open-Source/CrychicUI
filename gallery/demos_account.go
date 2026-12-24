package gallery

import (
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/account"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var accountEntries = []Entry{
	{ID: 1226, Name: "SignIn", Category: "account", Summary: "Email, password, providers, forgot; cue Tap, Error.", Demo: demoAccountSignIn},
	{ID: 1227, Name: "SignUp", Category: "account", Summary: "Name, email, password, terms; cue Success.", Demo: demoAccountSignUp},
	{ID: 1228, Name: "ForgotPassword", Category: "account", Summary: "Email and send link; cue Send.", Demo: demoAccountForgotPassword},
	{ID: 1229, Name: "ResetPassword", Category: "account", Summary: "New password twice with strength; cue Success.", Demo: demoAccountResetPassword},
	{ID: 1230, Name: "Providers", Category: "account", Summary: "Provider buttons in a column; cue Tap.", Demo: demoAccountProviders},
	{ID: 1231, Name: "MagicLink", Category: "account", Summary: "Check your email state with resend; cue Send.", Demo: demoAccountMagicLink},
	{ID: 1232, Name: "TwoFactor", Category: "account", Summary: "Six-digit code with resend; cue Success.", Demo: demoAccountTwoFactor},
	{ID: 1233, Name: "BackupCodes", Category: "account", Summary: "Codes grid with copy; cue Pop.", Demo: demoAccountBackupCodes},
	{ID: 1234, Name: "Passkey", Category: "account", Summary: "Add passkey prompt; cue Success.", Demo: demoAccountPasskey},
	{ID: 1235, Name: "Sessions", Category: "account", Summary: "Sessions with sign out; cue Close.", Demo: demoAccountSessions},
	{ID: 1236, Name: "DevicesList", Category: "account", Summary: "Devices with last seen and remove; cue Delete.", Demo: demoAccountDevicesList},
	{ID: 1237, Name: "ProfileSettings", Category: "account", Summary: "Name, handle, bio; cue Success.", Demo: demoAccountProfileSettings},
	{ID: 1238, Name: "AvatarEditor", Category: "account", Summary: "Avatar with change and remove; cue Pop.", Demo: demoAccountAvatarEditor},
	{ID: 1239, Name: "ChangeEmail", Category: "account", Summary: "New email with verify; cue Send.", Demo: demoAccountChangeEmail},
	{ID: 1240, Name: "ChangePassword", Category: "account", Summary: "Current and new; cue Success.", Demo: demoAccountChangePassword},
	{ID: 1241, Name: "SecurityScore", Category: "account", Summary: "Score ring with steps.", Demo: demoAccountSecurityScore},
	{ID: 1242, Name: "APIKeys", Category: "account", Summary: "Keys masked with copy and revoke; cue Pop, Delete.", Demo: demoAccountAPIKeys},
	{ID: 1243, Name: "PlanCard", Category: "account", Summary: "Current plan with change; cue Tap.", Demo: demoAccountPlanCard},
	{ID: 1244, Name: "Usage", Category: "account", Summary: "Usage meters by resource.", Demo: demoAccountUsage},
	{ID: 1245, Name: "InvoiceList", Category: "account", Summary: "Invoices with download; cue Tap.", Demo: demoAccountInvoiceList},
}

func init() { register(accountEntries...) }

func demoAccountSignIn(log func(string)) {
	value := ui.NewSignal(account.Credentials{Email: "maya.chen@kiln.co", Password: "glaze-firing-24"})
	action := ui.NewSignal("")
	ui.Column().Style(s.Width(400)).Children(func() {
		account.SignIn(value, []string{"Google", "Apple"}, action, func(name string) {
			if name == "signin" {
				log("signin")
			} else {
				log("action " + name)
			}
		}, account.SignInOptions{Subtitle: "Sign in to Kiln & Co."}).OnChange(func() {
			if action.Peek() == "" {
				log("edit")
			}
		})
	})
}

func demoAccountSignUp(log func(string)) {
	value := ui.NewSignal(account.SignUpValue{Name: "Maya Chen", Email: "maya.chen@kiln.co", Password: "spring-glaze-24", Terms: true})
	terms := true
	ui.Column().Style(s.Width(400)).Children(func() {
		account.SignUp(value, func(account.SignUpValue) { log("created") }, account.SignUpOptions{}).OnChange(func() {
			v := value.Peek()
			if v.Terms != terms {
				terms = v.Terms
				log("terms " + fmt.Sprint(terms))
				return
			}
			log(fmt.Sprintf("nameRunes %d emailRunes %d passwordRunes %d", utf8.RuneCountInString(v.Name),
				utf8.RuneCountInString(v.Email), utf8.RuneCountInString(v.Password)))
		})
	})
}

func demoAccountForgotPassword(log func(string)) {
	email := ui.NewSignal("maya.chen@kiln.co")
	ui.Column().Style(s.Width(400)).Children(func() {
		account.ForgotPassword(email, func(string) { log("sent") }, account.ForgotPasswordOptions{}).OnChange(func() {
			log("emailRunes " + fmt.Sprint(utf8.RuneCountInString(email.Peek())))
		})
	})
}

func demoAccountResetPassword(log func(string)) {
	value := ui.NewSignal(account.ResetValue{Password: "Cone6&Oxide", Confirm: "Cone6&Oxide"})
	ui.Column().Style(s.Width(400)).Children(func() {
		account.ResetPassword(value, func(string) { log("reset") }, account.ResetPasswordOptions{}).OnChange(func() {
			v := value.Peek()
			log(fmt.Sprintf("passwordRunes %d confirmRunes %d", utf8.RuneCountInString(v.Password), utf8.RuneCountInString(v.Confirm)))
		})
	})
}

func demoAccountProviders(log func(string)) {
	providers := []string{"Google", "GitHub", "Apple", "Microsoft"}
	ui.Column().Style(s.Width(360)).Children(func() {
		account.Providers(providers, ui.NewSignal(""), func(name string) { log("provider " + name) }, account.ProvidersOptions{})
	})
}

func demoAccountMagicLink(log func(string)) {
	resent := ui.NewSignal(0)
	ui.Column().Style(s.Width(380)).Children(func() {
		account.MagicLink("maya.chen@kiln.co", resent, account.MagicLinkOptions{}).OnChange(func() {
			log("resent " + fmt.Sprint(resent.Peek()))
		})
	})
}

func demoAccountTwoFactor(log func(string)) {
	code, resent, verified := ui.NewSignal("482915"), ui.NewSignal(0), ui.NewSignal(false)
	typed, sent := code.Peek(), 0
	ui.Column().Style(s.Width(400)).Children(func() {
		account.TwoFactor(code, resent, verified, func(string) { log("verified") }, account.TwoFactorOptions{}).OnChange(func() {
			switch {
			case sent != resent.Peek():
				sent = resent.Peek()
				log("resent " + fmt.Sprint(sent))
			case typed != code.Peek():
				typed = code.Peek()
				log("codeRunes " + fmt.Sprint(utf8.RuneCountInString(typed)))
			}
		})
	})
}

func demoAccountBackupCodes(log func(string)) {
	copied := ui.NewSignal("")
	codes := []account.BackupCode{{ID: "c1", Code: "7KQ2-M9XD"}, {ID: "c2", Code: "P4WT-8LNC"}, {ID: "c3", Code: "B6HR-2ZQF"},
		{ID: "c4", Code: "XN3V-K7MJ"}, {ID: "c5", Code: "T9FD-4CWE"}, {ID: "c6", Code: "H2LY-6RPA"}}
	ui.Column().Style(s.Width(420)).Children(func() {
		account.BackupCodes(codes, copied, account.BackupCodesOptions{}).OnChange(func() { log("copied " + copied.Peek()) })
	})
}

func demoAccountPasskey(log func(string)) {
	added := ui.NewSignal(false)
	ui.Column().Style(s.Width(380)).Children(func() {
		account.Passkey(added, account.PasskeyOptions{}).OnChange(func() { log("added " + fmt.Sprint(added.Peek())) })
	})
}

func demoAccountSessions(log func(string)) {
	sessions := ui.NewSignalFunc([]account.Session{
		{ID: "mac", Device: "MacBook Pro", Location: "Portland, OR", Last: "Active now", Icon: "laptop", Current: true},
		{ID: "iphone", Device: "iPhone 15", Location: "Portland, OR", Last: "2 hours ago", Icon: "smartphone"},
		{ID: "ipad", Device: "iPad Air", Location: "Seattle, WA", Last: "Yesterday", Icon: "tablet"},
		{ID: "pc", Device: "Windows PC", Location: "Chicago, IL", Last: "3 days ago", Icon: "monitor"},
	}, slices.Equal)
	ui.Column().Style(s.Width(440)).Children(func() {
		account.Sessions(sessions, account.SessionsOptions{}).OnChange(func() { log("sessions " + fmt.Sprint(len(sessions.Peek()))) })
	})
}

func demoAccountDevicesList(log func(string)) {
	devices := ui.NewSignalFunc([]account.Device{
		{ID: "imac", Name: "Studio iMac", Last: "today, 09:12", Icon: "monitor"},
		{ID: "air", Name: "MacBook Air", Last: "yesterday", Icon: "laptop"},
		{ID: "pixel", Name: "Pixel 8", Last: "Oct 19", Icon: "smartphone"},
		{ID: "ipad", Name: "Kiln room iPad", Last: "Sep 30", Icon: "tablet"},
	}, slices.Equal)
	ui.Column().Style(s.Width(420)).Children(func() {
		account.DevicesList(devices, account.DevicesListOptions{}).OnChange(func() { log("devices " + fmt.Sprint(len(devices.Peek()))) })
	})
}

func demoAccountProfileSettings(log func(string)) {
	profile := ui.NewSignal(account.Profile{Name: "Maya Chen", Handle: "@mayachen",
		Bio: "Product designer at Kiln & Co. Lamps, mugs and slow mornings."})
	ui.Column().Style(s.Width(420)).Children(func() {
		account.ProfileSettings(profile, func(account.Profile) { log("saved") }, account.ProfileSettingsOptions{}).OnChange(func() {
			log("bioRunes " + fmt.Sprint(utf8.RuneCountInString(profile.Peek().Bio)))
		})
	})
}

func demoAccountAvatarEditor(log func(string)) {
	image := ui.NewSignal[ui.ImageSource](photos()[0])
	ui.Column().Style(s.Width(420)).Children(func() {
		account.AvatarEditor(image, func() { log("change") }, account.AvatarEditorOptions{}).OnChange(func() {
			log(fmt.Sprintf("image %v", image.Peek() != nil))
		})
	})
}

func demoAccountChangeEmail(log func(string)) {
	email := ui.NewSignal("maya@kiln.studio")
	ui.Column().Style(s.Width(420)).Children(func() {
		account.ChangeEmail(email, func(string) { log("verify") }, account.ChangeEmailOptions{
			Current: func() string { return "Now maya.chen@kiln.co" }}).
			OnChange(func() { log("emailRunes " + fmt.Sprint(utf8.RuneCountInString(email.Peek()))) })
	})
}

func demoAccountChangePassword(log func(string)) {
	value := ui.NewSignal(account.PasswordChange{Current: "glaze-firing-24", New: "cone6-oxidation"})
	ui.Column().Style(s.Width(400)).Children(func() {
		account.ChangePassword(value, func(account.PasswordChange) { log("changed") }, account.ChangePasswordOptions{}).OnChange(func() {
			v := value.Peek()
			log(fmt.Sprintf("currentRunes %d newRunes %d", utf8.RuneCountInString(v.Current), utf8.RuneCountInString(v.New)))
		})
	})
}

func demoAccountSecurityScore(log func(string)) {
	steps := []account.SecurityStep{{ID: "password", Title: "Use a strong password", Done: true}, {ID: "email", Title: "Verify your email", Done: true},
		{ID: "twostep", Title: "Turn on two-step verification", Done: true}, {ID: "passkey", Title: "Add a passkey"},
		{ID: "devices", Title: "Review signed-in devices"}}
	ui.Column().Style(s.Width(420)).Children(func() {
		account.SecurityScore(func() int { return 72 }, steps, account.SecurityScoreOptions{})
	})
}

func demoAccountAPIKeys(log func(string)) {
	keys := ui.NewSignalFunc([]account.APIKey{
		{ID: "prod", Name: "Production", Prefix: "ck_live_", Secret: "ck_live_9fQ2xLm7", Created: "Created Mar 4"},
		{ID: "stage", Name: "Staging", Prefix: "ck_test_", Secret: "ck_test_4hN8pRw1", Created: "Created Jun 18"},
		{ID: "ci", Name: "CI pipeline", Prefix: "ck_live_", Secret: "ck_live_2bV6tKs3", Created: "Created Jan 9", Revoked: true},
	}, slices.Equal)
	ui.Column().Style(s.Width(440)).Children(func() {
		account.APIKeys(keys, account.APIKeysOptions{OnCopy: func(string) { log("copied") }}).OnChange(func() {
			n := 0
			for _, k := range keys.Peek() {
				if k.Revoked {
					n++
				}
			}
			log("revoked " + fmt.Sprint(n))
		})
	})
}

func demoAccountPlanCard(log func(string)) {
	plan := account.Plan{Name: "Studio", Price: "$24", Period: "/ month", Note: "Renews Nov 12, 2026",
		Features: []string{"5 team seats", "50 GB of storage", "Custom domain for your shop", "Priority support"}}
	ui.Column().Style(s.Width(380)).Children(func() {
		account.PlanCard(func() account.Plan { return plan }, true, func() { log("change") }, account.PlanCardOptions{})
	})
}

func demoAccountUsage(log func(string)) {
	resources := []account.Resource{
		{ID: "storage", Name: "Storage", Unit: "GB", Icon: "hard-drive", Used: 42.6, Limit: 50},
		{ID: "bandwidth", Name: "Bandwidth", Unit: "GB", Icon: "cloud", Used: 312, Limit: 500},
		{ID: "seats", Name: "Team seats", Unit: "seats", Icon: "users", Used: 5, Limit: 5},
		{ID: "listings", Name: "Product listings", Unit: "items", Icon: "package", Used: 86, Limit: 250},
	}
	ui.Column().Style(s.Width(420)).Children(func() { account.Usage(resources, account.UsageOptions{}) })
}

func demoAccountInvoiceList(log func(string)) {
	downloaded := ui.NewSignal("")
	invoice := func(n int, date string, paid bool) account.Invoice {
		number := fmt.Sprintf("INV-2026-%03d", n)
		return account.Invoice{ID: number, Number: number, Date: date, Amount: "$24.00", Paid: paid,
			URL: "https://billing.kiln.co/invoices/" + number + ".pdf"}
	}
	invoices := []account.Invoice{invoice(10, "Oct 1, 2026", false), invoice(9, "Sep 1, 2026", true),
		invoice(8, "Aug 1, 2026", true), invoice(7, "Jul 1, 2026", true)}
	ui.Column().Style(s.Width(440)).Children(func() {
		account.InvoiceList(invoices, downloaded, account.InvoiceListOptions{}).OnChange(func() { log("downloaded " + downloaded.Peek()) })
	})
}
