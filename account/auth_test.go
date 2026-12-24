package account

import (
	"strings"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestAccountListsKeepIdentity(t *testing.T) {
	providers, chosen := state("Google", "Apple"), ui.NewSignal("")
	tt := show(t, func() { Providers(providers, chosen, func(string) {}, ProvidersOptions{}) }, 500, 300)
	swapUnderPress(t, tt, "Apple", flip(providers))
	if chosen.Peek() == "Google" {
		t.Error("Providers chose the row that slid in")
	}

	sessions := state(Session{ID: "a", Device: "iPhone 15", Last: "now"}, Session{ID: "b", Device: "iPad Air", Last: "now"})
	tt = show(t, func() { Sessions(sessions, SessionsOptions{}) }, 500, 400)
	swapUnderPress(t, tt, "Sign out iPad Air", flip(sessions))
	if left := sessions.Peek(); len(left) == 1 && left[0].ID == "b" {
		t.Errorf("Sessions signed out the row that slid in: %v", left)
	}

	keys := state(APIKey{ID: "p", Name: "Production", Prefix: "ck_", Secret: "1"}, APIKey{ID: "s", Name: "Staging", Prefix: "ck_", Secret: "2"})
	tt = show(t, func() { APIKeys(keys, APIKeysOptions{}) }, 500, 400)
	swapUnderPress(t, tt, "Revoke Staging", flip(keys))
	for _, k := range keys.Peek() {
		if k.ID == "p" && k.Revoked {
			t.Error("APIKeys revoked the row that slid in")
		}
	}
}

func TestAccountRepeatsPanic(t *testing.T) {
	invoice := Invoice{ID: "a", Number: "INV-1", Date: "Oct 1", Amount: "$1", URL: "https://a"}
	r := Resource{ID: "a", Name: "Storage", Unit: "GB", Used: 1, Limit: 2}
	named, twin := r, r
	named.ID, twin.Name = "b", "Seats"
	for _, tc := range []struct {
		name, item string
		view       func()
	}{
		{"Providers", "Google", func() {
			Providers([]string{"Google", "Google"}, ui.NewSignal(""), func(string) {}, ProvidersOptions{})
		}},
		{"SignIn", "Apple", func() {
			SignIn(ui.NewSignal(Credentials{}), []string{"Apple", "Apple"}, ui.NewSignal(""), func(string) {}, SignInOptions{})
		}},
		{"Sessions", "a", func() {
			Sessions(state(Session{ID: "a", Device: "Mac", Last: "now"}, Session{ID: "a", Device: "PC", Last: "now"}), SessionsOptions{})
		}},
		{"DevicesList", "a", func() {
			DevicesList(state(Device{ID: "a", Name: "Mac", Last: "now"}, Device{ID: "a", Name: "PC", Last: "now"}), DevicesListOptions{})
		}},
		{"APIKeys", "a", func() {
			APIKeys(state(APIKey{ID: "a", Name: "A", Prefix: "p", Secret: "1"}, APIKey{ID: "a", Name: "B", Prefix: "p", Secret: "2"}), APIKeysOptions{})
		}},
		{"Usage", "Storage", func() { Usage([]Resource{r, r}, UsageOptions{}) }},
		{"Usage", "a", func() { Usage([]Resource{r, twin}, UsageOptions{}) }},
		{"Usage", "Storage", func() { Usage([]Resource{r, named}, UsageOptions{}) }},
		{"InvoiceList", "a", func() { InvoiceList([]Invoice{invoice, invoice}, ui.NewSignal(""), InvoiceListOptions{}) }},
	} {
		t.Run(tc.name+" "+tc.item, func(t *testing.T) { repeats(t, tc.name, tc.item, tc.view) })
	}
}

// repeats checks the panic for a repeated item.
func repeats(t *testing.T, component, item string, view func()) {
	t.Helper()
	panics(t, "account: "+component+` item "`+item+`" is blank or repeated`, view)
}

func TestSessionsCurrentAndEmpty(t *testing.T) {
	sessions := state(Session{ID: "a", Device: "MacBook Pro", Last: "now", Current: true}, Session{ID: "b", Device: "iPad Air", Last: "now"})
	tt := show(t, func() { Sessions(sessions, SessionsOptions{}) }, 500, 400)
	if !tt.HasExactText("This device") || tt.HasText("Sign out MacBook Pro") {
		t.Errorf("current session: %q", tt.Texts())
	}
	devices := state(Device{ID: "d", Name: "Pixel 8", Last: "Oct 19"})
	tt = show(t, func() { DevicesList(devices, DevicesListOptions{}) }, 500, 400)
	if !tt.HasExactText("Last seen Oct 19") {
		t.Errorf("seen: %q", tt.Texts())
	}
	uitest.Click(t, tt, "Remove Pixel 8")
	uitest.Settles(t, tt, "row exit")
	if len(devices.Peek()) != 0 || !tt.HasExactText("No remembered devices") {
		t.Errorf("empty: %v %q", devices.Peek(), tt.Texts())
	}
}

func TestNoteClearsForAnotherAddress(t *testing.T) {
	next := ui.NewSignal("maya@kiln.studio")
	tt := show(t, func() { ChangeEmail(next, func(string) {}, ChangeEmailOptions{}) }, 500, 400)
	uitest.Click(t, tt, "Verify")
	if !tt.HasExactText("We sent a confirmation link to maya@kiln.studio.") {
		t.Fatalf("no sent note: %q", tt.Texts())
	}
	next.Set("maya@kiln.shop")
	tt.Frame()
	if tt.HasText("We sent a confirmation link") {
		t.Error("ChangeEmail kept its note for another address")
	}
}

func TestResetMismatchAndTwoFactorVerified(t *testing.T) {
	value := ui.NewSignal(ResetValue{Password: "Cone6&Oxide", Confirm: "Cone6&Oxid"})
	tt := show(t, func() { ResetPassword(value, func(string) {}, ResetPasswordOptions{}) }, 500, 500)
	if !tt.HasExactText("Passwords do not match") || !tt.HasExactText("Strong") {
		t.Errorf("reset: %q", tt.Texts())
	}
	tt = show(t, func() {
		TwoFactor(ui.NewSignal("482915"), ui.NewSignal(0), ui.NewSignal(false), func(string) {}, TwoFactorOptions{})
	}, 500, 400)
	uitest.Click(t, tt, "Verify")
	if !tt.HasExactText("Verified") {
		t.Errorf("two factor: %q", tt.Texts())
	}
}

func TestProfileBioLimit(t *testing.T) {
	profile := ui.NewSignal(Profile{Name: "Maya Chen", Handle: "@mayachen", Bio: strings.Repeat("a", 161)})
	saves := 0
	tt := show(t, func() { ProfileSettings(profile, func(Profile) { saves++ }, ProfileSettingsOptions{}) }, 500, 600)
	uitest.Click(t, tt, "Save")
	if saves != 0 || !tt.HasExactText("161/160") {
		t.Errorf("over-limit bio saved %d times: %q", saves, tt.Texts())
	}
	profile.Set(Profile{Name: "Maya Chen", Handle: "@mayachen", Bio: "Potter"})
	tt.Frame()
	uitest.Click(t, tt, "Save")
	if saves != 1 || !tt.HasExactText("Profile saved") {
		t.Errorf("save: %d %q", saves, tt.Texts())
	}
}

func TestSecurityBands(t *testing.T) {
	steps := []SecurityStep{{ID: "a", Title: "Strong password", Done: true}, {ID: "b", Title: "Add a passkey"}}
	for score, want := range map[int]string{49: "At risk", 50: "Fair", 79: "Fair", 80: "Strong"} {
		tt := show(t, func() { SecurityScore(always(score), steps, SecurityScoreOptions{}) }, 500, 400)
		if !tt.HasExactText(want) || !tt.HasExactText("1 of 2 done") {
			t.Errorf("score %d: %q", score, tt.Texts())
		}
	}
}

func TestUsagePercents(t *testing.T) {
	for _, tc := range []struct {
		used, limit float64
		want        string
		over        bool
	}{{0.29, 1, "29%", false}, {0.996, 1, "99%", false}, {5, 5, "100%", false}, {6, 5, "120%", true}} {
		r := []Resource{{ID: "s", Name: "Storage", Unit: "GB", Used: tc.used, Limit: tc.limit}}
		tt := show(t, func() { Usage(r, UsageOptions{}) }, 500, 300)
		if !tt.HasExactText(tc.want) || tt.HasExactText("Over limit") != tc.over {
			t.Errorf("%v of %v: %q", tc.used, tc.limit, tt.Texts())
		}
	}
	panics(t, `account: Usage "Storage" share overflows`, func() {
		Usage([]Resource{{ID: "s", Name: "Storage", Unit: "GB", Used: 1e308, Limit: 1e-308}}, UsageOptions{})
	})
}

func TestCopiedAndResentNotes(t *testing.T) {
	codes := []BackupCode{{"a", "7KQ2-M9XD"}, {"b", "P4WT-8LNC"}}
	tt := show(t, func() { BackupCodes(codes, ui.NewSignal(""), BackupCodesOptions{}) }, 500, 400)
	uitest.Click(t, tt, "P4WT-8LNC")
	if !tt.HasExactText("Code 02 copied") {
		t.Errorf("backup: %q", tt.Texts())
	}
	tt = show(t, func() { MagicLink("maya.chen@kiln.co", ui.NewSignal(0), MagicLinkOptions{}) }, 500, 500)
	uitest.Click(t, tt, "Resend")
	if !tt.HasExactText("Sent again ×1") {
		t.Errorf("magic link: %q", tt.Texts())
	}
	invoices := []Invoice{{ID: "a", Number: "INV-1", Date: "Oct 1", Amount: "$24.00", URL: "https://a"},
		{ID: "b", Number: "INV-2", Date: "Sep 1", Amount: "$24.00", URL: "https://b", Paid: true}}
	tt = show(t, func() { InvoiceList(invoices, ui.NewSignal(""), InvoiceListOptions{}) }, 500, 400)
	if !tt.HasExactText("Due") || !tt.HasExactText("Paid") {
		t.Errorf("invoice status: %q", tt.Texts())
	}
}
