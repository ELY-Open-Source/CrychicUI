package account

import (
	"image"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// bound is one component over a value of the caller.
type bound struct {
	view  func() ui.Element
	edit  func(t *testing.T, tt *ui.Tester)
	set   func()
	shows func(tt *ui.Tester) bool
}

func clicks(names ...string) func(*testing.T, *ui.Tester) {
	return func(t *testing.T, tt *ui.Tester) {
		t.Helper()
		for _, name := range names {
			uitest.Click(t, tt, name)
		}
	}
}

func types(name string) func(*testing.T, *ui.Tester) {
	return func(t *testing.T, tt *ui.Tester) { t.Helper(); typed(t, tt, name, "x") }
}

func text(want string) func(*ui.Tester) bool {
	return func(tt *ui.Tester) bool { return tt.HasExactText(want) }
}

func value(name, want string) func(*ui.Tester) bool {
	return func(tt *ui.Tester) bool { return fieldValue(tt, name) == want }
}

// green finds the success color where name is.
func green(tt *ui.Tester, name string) bool {
	r, _ := tt.Find(name)
	img := tt.Image()
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); int(p.G) > int(p.R)+60 && int(p.G) > int(p.B)+30 {
				return true
			}
		}
	}
	return false
}

func checked(name string) func(*ui.Tester) bool {
	return func(tt *ui.Tester) bool { return tt.Checked(name) }
}

// bind makes a component over v, set to later.
func bind[T any](v *ui.Signal[T], view func(*ui.Signal[T]) ui.Element, edit func(*testing.T, *ui.Tester), later T, shows func(*ui.Tester) bool) bound {
	return bound{func() ui.Element { return view(v) }, edit, func() { v.Set(later) }, shows}
}

// TestValues edits as a user, then from outside.
func TestValues(t *testing.T) {
	for name, b := range allBound() {
		t.Run(name, func(t *testing.T) {
			changes := 0
			tt := show(t, func() { b.view().OnChange(func() { changes++ }) }, 600, 700)
			b.edit(t, tt)
			if changes != 1 {
				t.Errorf("%d changes after one edit", changes)
			}
			tt.Advance(1e9)
			if b.shows(tt) {
				t.Fatalf("shows the later value already: %q", tt.Texts())
			}
			b.set()
			tt.Advance(1e9)
			if !b.shows(tt) {
				t.Errorf("an outside change does not show: %q", tt.Texts())
			}
			if changes != 1 {
				t.Errorf("%d changes after an outside change", changes)
			}
		})
	}
}

func allBound() map[string]bound {
	str, none := ui.NewSignal[string], func(string) {}
	orgs := []Org{{ID: "k", Name: "Kiln", Plan: "Studio"}, {ID: "b", Name: "Berg", Plan: "Pro"}, {ID: "c", Name: "Cone", Plan: "Free"}}
	cards := []Card{{ID: "v", Brand: "Visa", Last4: "4242", Expiry: "08/28"}, {ID: "m", Brand: "Amex", Last4: "5555", Expiry: "01/27"}}
	roles := []Role{{ID: "a", Name: "Admin", Description: "All"}, {ID: "v", Name: "Viewer", Description: "Reads"}}
	slides := []Slide{{"sparkles", "One", "a"}, {"users", "Two", "b"}, {"users", "Three", "c"}}
	photo := func() ui.ImageSource { return ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2))) }
	enabled := func(name string) func(*ui.Tester) bool {
		return func(tt *ui.Tester) bool { a, _ := tt.AccessByRole(ui.RoleButton, name); return !a.Disabled }
	}
	return map[string]bound{
		"SignIn": bind(ui.NewSignal(Credentials{}), func(v *ui.Signal[Credentials]) ui.Element {
			return SignIn(v, nil, str(""), none, SignInOptions{})
		}, types("Email"), Credentials{Email: "b@k.co"}, value("Email", "b@k.co")),
		"SignIn action": bind(str(""), func(v *ui.Signal[string]) ui.Element {
			return SignIn(ui.NewSignal(Credentials{}), []string{"Google", "Apple"}, v, none, SignInOptions{})
		}, clicks("Google"), "Apple", checked("Apple")),
		"SignUp": bind(ui.NewSignal(SignUpValue{}), func(v *ui.Signal[SignUpValue]) ui.Element {
			return SignUp(v, func(SignUpValue) {}, SignUpOptions{})
		}, types("Email"), SignUpValue{Email: "b@k.co"}, value("Email", "b@k.co")),
		"ForgotPassword": bind(str(""), func(v *ui.Signal[string]) ui.Element {
			return ForgotPassword(v, none, ForgotPasswordOptions{})
		}, types("Email"), "b@k.co", value("Email", "b@k.co")),
		"ResetPassword": bind(ui.NewSignal(ResetValue{}), func(v *ui.Signal[ResetValue]) ui.Element {
			return ResetPassword(v, none, ResetPasswordOptions{})
		}, types("New password"), ResetValue{"Cone6&Oxide", "Cone6"}, text("Passwords do not match")),
		"Providers": bind(str(""), func(v *ui.Signal[string]) ui.Element {
			return Providers([]string{"Google", "Apple"}, v, none, ProvidersOptions{})
		}, clicks("Google"), "Apple", checked("Apple")),
		"MagicLink": bind(ui.NewSignal(0), func(v *ui.Signal[int]) ui.Element {
			return MagicLink("a@k.co", v, MagicLinkOptions{})
		}, clicks("Resend"), 7, text("Sent again ×7")),
		"VerifyBanner": bind(ui.NewSignal(0), func(v *ui.Signal[int]) ui.Element {
			return VerifyBanner("a@k.co", v, VerifyBannerOptions{})
		}, clicks("Resend email"), 0, func(tt *ui.Tester) bool { return !tt.HasText("Email sent") }),
		"TwoFactor": bind(str(""), func(v *ui.Signal[string]) ui.Element {
			return TwoFactor(v, ui.NewSignal(0), ui.NewSignal(false), none, TwoFactorOptions{})
		}, types("Six-digit code"), "482915", value("Six-digit code", "482915")),
		"BackupCodes": bind(str(""), func(v *ui.Signal[string]) ui.Element {
			return BackupCodes([]BackupCode{{"a", "AAAA"}, {"b", "BBBB"}}, v, BackupCodesOptions{})
		}, clicks("AAAA"), "b", text("Code 02 copied")),
		"Passkey": bind(ui.NewSignal(false), func(v *ui.Signal[bool]) ui.Element {
			return Passkey(v, PasskeyOptions{})
		}, clicks("Add passkey"), false, text("Add passkey")),
		"Sessions": bind(state(Session{ID: "a", Device: "Mac", Last: "now"}), func(v *ui.Signal[[]Session]) ui.Element {
			return Sessions(v, SessionsOptions{})
		}, clicks("Sign out Mac"), []Session{{ID: "b", Device: "iPad", Last: "now"}}, text("iPad")),
		"DevicesList": bind(state(Device{ID: "a", Name: "Mac", Last: "now"}), func(v *ui.Signal[[]Device]) ui.Element {
			return DevicesList(v, DevicesListOptions{})
		}, clicks("Remove Mac"), []Device{{ID: "b", Name: "iPad", Last: "now"}}, text("iPad")),
		"ProfileSettings": bind(ui.NewSignal(Profile{Name: "Ana", Handle: "@ana"}), func(v *ui.Signal[Profile]) ui.Element {
			return ProfileSettings(v, func(Profile) {}, ProfileSettingsOptions{})
		}, types("Name"), Profile{Name: "Maya", Handle: "@maya"}, value("Name", "Maya")),
		"AvatarEditor": bind(ui.NewSignal(photo()), func(v *ui.Signal[ui.ImageSource]) ui.Element {
			return AvatarEditor(v, func() {}, AvatarEditorOptions{})
		}, clicks("Remove"), photo(), enabled("Remove")),
		"ChangeEmail": bind(str(""), func(v *ui.Signal[string]) ui.Element {
			return ChangeEmail(v, none, ChangeEmailOptions{})
		}, types("New email"), "b@k.co", value("New email", "b@k.co")),
		"ChangePassword": bind(ui.NewSignal(PasswordChange{}), func(v *ui.Signal[PasswordChange]) ui.Element {
			return ChangePassword(v, func(PasswordChange) {}, ChangePasswordOptions{})
		}, types("New password"), PasswordChange{"oldpassword", "newpassword"}, enabled("Update password")),
		"APIKeys": bind(state(APIKey{ID: "a", Name: "CI", Prefix: "p", Secret: "1"}), func(v *ui.Signal[[]APIKey]) ui.Element {
			return APIKeys(v, APIKeysOptions{})
		}, clicks("Revoke CI"), []APIKey{{ID: "a", Name: "Bot", Prefix: "p", Secret: "1"}}, text("Bot")),
		"InvoiceList": bind(str(""), func(v *ui.Signal[string]) ui.Element {
			return InvoiceList([]Invoice{{ID: "a", Number: "INV-1", Date: "d", Amount: "$1", URL: "https://a"}}, v, InvoiceListOptions{})
		}, clicks("Download INV-1"), "", func(tt *ui.Tester) bool { return !green(tt, "Download INV-1") }),
		"PaymentMethods": bind(str("v"), func(v *ui.Signal[string]) ui.Element {
			return PaymentMethods(cards, v, PaymentMethodsOptions{})
		}, clicks("Amex ending 5555"), "v", checked("Visa ending 4242")),
		"TeamMembers": bind(state(Member{ID: "a", Name: "Ana", Email: "a@k.co", Role: "R"}), func(v *ui.Signal[[]Member]) ui.Element {
			return TeamMembers(v, TeamMembersOptions{})
		}, clicks("Remove Ana"), []Member{{ID: "b", Name: "Maya", Email: "m@k.co", Role: "R"}}, text("Maya")),
		"RoleSelect": bind(str("a"), func(v *ui.Signal[string]) ui.Element {
			return RoleSelect("Role", roles, v)
		}, clicks("Viewer"), "a", checked("Admin")),
		"PendingInvites": bind(state(Invite{ID: "a", Email: "a@k.co", Role: "R", Sent: "now"}), func(v *ui.Signal[[]Invite]) ui.Element {
			return PendingInvites(v, PendingInvitesOptions{})
		}, clicks("Resend a@k.co"), []Invite{{ID: "a", Email: "a@k.co", Role: "R", Sent: "now"}}, text("Resend")),
		"OrgSwitcher": bind(str("k"), func(v *ui.Signal[string]) ui.Element {
			return OrgSwitcher(orgs, v, OrgSwitcherOptions{})
		}, clicks("Switch organization", "Berg"), "c", text("Cone")),
		"Privacy": bind(state(Setting{ID: "a", Title: "Online", Detail: "x"}), func(v *ui.Signal[[]Setting]) ui.Element {
			return Privacy(v, PrivacyOptions{})
		}, clicks("Online"), []Setting{{ID: "a", Title: "Online", Detail: "y"}}, func(tt *ui.Tester) bool { return !tt.Checked("Online") }),
		"NotifyPrefs": bind(state(Topic{ID: "a", Name: "Orders"}), func(v *ui.Signal[[]Topic]) ui.Element {
			return NotifyPrefs(v, NotifyPrefsOptions{})
		}, clicks("Email Orders"), []Topic{{ID: "a", Name: "Orders", SMS: true}}, checked("SMS Orders")),
		"ConnectedApps": bind(state(App{ID: "a", Name: "Slack", Access: "x", Since: "y"}), func(v *ui.Signal[[]App]) ui.Element {
			return ConnectedApps(v, ConnectedAppsOptions{})
		}, clicks("Disconnect Slack"), []App{{ID: "b", Name: "Figma", Access: "x", Since: "y"}}, text("Figma")),
		"Onboarding": bind(state(Step{ID: "a", Title: "Logo"}, Step{ID: "b", Title: "Team"}), func(v *ui.Signal[[]Step]) ui.Element {
			return Onboarding(v, OnboardingOptions{})
		}, clicks("Logo"), []Step{{ID: "a", Title: "Logo", Done: true}, {ID: "b", Title: "Team", Done: true}}, text("2 of 2 done")),
		"Accessibility": bind(ui.NewSignal(A11y{}), func(v *ui.Signal[A11y]) ui.Element {
			return Accessibility(v, AccessibilityOptions{})
		}, clicks("Reduce motion"), A11y{TextSize: 3}, checked("Text size 4")),
		"Appearance": bind(ui.NewSignal(ThemeLight), func(v *ui.Signal[ThemeMode]) ui.Element {
			return Appearance(v, ui.NewSignal(DensityCompact), AppearanceOptions{})
		}, clicks("Dark"), ThemeSystem, checked("System")),
		"Appearance density": bind(ui.NewSignal(DensityCompact), func(v *ui.Signal[Density]) ui.Element {
			return Appearance(ui.NewSignal(ThemeLight), v, AppearanceOptions{})
		}, clicks("Comfortable"), DensitySpacious, checked("Spacious")),
		"LanguagePrefs": bind(str("English"), func(v *ui.Signal[string]) ui.Element {
			return LanguagePrefs([]string{"English", "Deutsch", "Suomi"}, v, []string{"Finland"}, str("Finland"), LanguagePrefsOptions{})
		}, clicks("Language", "Deutsch"), "Suomi", text("Suomi")),
		"Welcome": bind(ui.NewSignal(0), func(v *ui.Signal[int]) ui.Element {
			return Welcome(slides, v, WelcomeOptions{})
		}, clicks("Next"), 2, text("Three")),
		"DataExport": bind(ui.NewSignal(ExportIdle), func(v *ui.Signal[ExportStatus]) ui.Element {
			return DataExport(v, 0.4, DataExportOptions{URL: always("https://a")})
		}, clicks("Request export"), ExportReady, text("Your archive is ready")),
	}
}
