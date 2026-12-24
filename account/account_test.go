package account

import (
	"image"
	"slices"
	"strings"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestSignIn(t *testing.T) {
	value := ui.NewSignal(Credentials{Email: "ana@example.com", Password: "password"})
	action, sent := ui.NewSignal(""), ""
	tt := show(t, func() {
		SignIn(value, []string{"Google"}, action, func(name string) { sent = name }, SignInOptions{})
	}, 500, 450)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Sign in")
	if action.Peek() != "signin" || sent != "signin" {
		t.Errorf("action %q sent %q", action.Peek(), sent)
	}
	uitest.Cues(t, before, sound.Tap)
}

func TestSignInError(t *testing.T) {
	message := ui.NewSignal("")
	tt := show(t, func() {
		SignIn(ui.NewSignal(Credentials{}), nil, ui.NewSignal(""), func(string) {}, SignInOptions{Error: message.Get})
	}, 500, 400)
	before := uitest.Baseline()
	message.Set("Invalid credentials")
	tt.Frame()
	if !tt.HasText("Invalid credentials") {
		t.Errorf("texts %q", tt.Texts())
	}
	uitest.Cues(t, before, sound.Error)
}

func TestSignUp(t *testing.T) {
	value := ui.NewSignal(SignUpValue{Name: "Ana", Email: "ana@example.com", Password: "password", Terms: true})
	var sent []SignUpValue
	tt := show(t, func() {
		SignUp(value, func(v SignUpValue) { sent = append(sent, v) }, SignUpOptions{})
	}, 500, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Create account")
	if !slices.Equal(sent, []SignUpValue{value.Peek()}) {
		t.Errorf("sign up reported %v", sent)
	}
	uitest.Cues(t, before, sound.Success)
}

func TestResetPassword(t *testing.T) {
	value := ui.NewSignal(ResetValue{Password: "Password1!", Confirm: "Password1!"})
	sent := ""
	tt := show(t, func() { ResetPassword(value, func(p string) { sent = p }, ResetPasswordOptions{}) }, 500, 350)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Reset password")
	if sent != value.Peek().Password || !tt.HasText("Strong") {
		t.Errorf("sent %q texts %q", sent, tt.Texts())
	}
	uitest.Cues(t, before, sound.Success)
}

func TestProviders(t *testing.T) {
	chosen, reported := ui.NewSignal(""), ""
	tt := show(t, func() {
		Providers([]string{"Google"}, chosen, func(p string) { reported = p }, ProvidersOptions{})
	}, 500, 180)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Google")
	if chosen.Peek() != "Google" || reported != "Google" {
		t.Errorf("chosen %q reported %q", chosen.Peek(), reported)
	}
	uitest.Cues(t, before, sound.Tap)
}

func TestMagicLink(t *testing.T) {
	resent := ui.NewSignal(0)
	tt := show(t, func() { MagicLink("ana@example.com", resent, MagicLinkOptions{}) }, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Resend")
	if resent.Peek() != 1 {
		t.Errorf("resent %d", resent.Peek())
	}
	uitest.Cues(t, before, sound.Send)
}

func TestTwoFactor(t *testing.T) {
	verified, reported := ui.NewSignal(false), ""
	tt := show(t, func() {
		TwoFactor(ui.NewSignal("123456"), ui.NewSignal(0), verified, func(code string) { reported = code }, TwoFactorOptions{})
	}, 500, 250)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Verify")
	if !verified.Peek() || reported != "123456" {
		t.Errorf("verified %v reported %q", verified.Peek(), reported)
	}
	uitest.Cues(t, before, sound.Success)
}

func TestBackupCodes(t *testing.T) {
	copied := ui.NewSignal("")
	tt := show(t, func() { BackupCodes([]BackupCode{{"a", "ABCD-1234"}}, copied, BackupCodesOptions{}) }, 500, 220)
	before := uitest.Baseline()
	uitest.Click(t, tt, "ABCD-1234")
	if copied.Peek() != "a" || tt.Clipboard() != "ABCD-1234" {
		t.Errorf("copied %q clipboard %q", copied.Peek(), tt.Clipboard())
	}
	uitest.Cues(t, before, sound.Pop)
}

func TestPasskey(t *testing.T) {
	added := ui.NewSignal(false)
	tt := show(t, func() { Passkey(added, PasskeyOptions{}) }, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Add passkey")
	if !added.Peek() {
		t.Error("passkey not added")
	}
	uitest.Cues(t, before, sound.Success)
}

func TestSessions(t *testing.T) {
	sessions := state(Session{ID: "s1", Device: "Laptop", Last: "now"})
	tt := show(t, func() { Sessions(sessions, SessionsOptions{}) }, 500, 220)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Sign out Laptop")
	uitest.Settles(t, tt, "row exit")
	if len(sessions.Peek()) != 0 || !tt.HasText("No other sessions") {
		t.Errorf("sessions %v texts %q", sessions.Peek(), tt.Texts())
	}
	uitest.Cues(t, before, sound.Close)
}

func TestDevicesList(t *testing.T) {
	devices := state(Device{ID: "d1", Name: "Laptop", Last: "now"})
	tt := show(t, func() { DevicesList(devices, DevicesListOptions{}) }, 500, 220)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Remove Laptop")
	if len(devices.Peek()) != 0 {
		t.Errorf("devices %v", devices.Peek())
	}
	uitest.Cues(t, before, sound.Delete)
}

func TestProfileSettings(t *testing.T) {
	profile, saved := ui.NewSignal(Profile{Name: "Ana", Handle: "@ana"}), Profile{}
	tt := show(t, func() { ProfileSettings(profile, func(p Profile) { saved = p }, ProfileSettingsOptions{}) }, 500, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Save")
	if saved != profile.Peek() {
		t.Errorf("profile saved as %+v", saved)
	}
	uitest.Cues(t, before, sound.Success)
}

func TestAvatarEditor(t *testing.T) {
	photo := ui.NewSignal[ui.ImageSource](ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2))))
	changes := 0
	tt := show(t, func() { AvatarEditor(photo, func() { changes++ }, AvatarEditorOptions{}) }, 500, 250)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Remove")
	if photo.Peek() != nil || changes != 0 {
		t.Errorf("avatar %v after %d change requests", photo.Peek(), changes)
	}
	uitest.Cues(t, before, sound.Pop)
	uitest.Click(t, tt, "Change")
	if changes != 1 {
		t.Errorf("%d change requests, want 1", changes)
	}
}

func TestChangeEmail(t *testing.T) {
	sent := ""
	tt := show(t, func() {
		ChangeEmail(ui.NewSignal("ana@example.com"), func(to string) { sent = to }, ChangeEmailOptions{})
	}, 500, 180)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Verify")
	if sent != "ana@example.com" {
		t.Errorf("verification sent to %q", sent)
	}
	uitest.Cues(t, before, sound.Send)
}

func TestChangePassword(t *testing.T) {
	value := ui.NewSignal(PasswordChange{Current: "oldpassword", New: "newpassword"})
	var sent []PasswordChange
	tt := show(t, func() {
		ChangePassword(value, func(v PasswordChange) { sent = append(sent, v) }, ChangePasswordOptions{})
	}, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Update password")
	if len(sent) != 1 || sent[0].New != "newpassword" {
		t.Errorf("password change reported %v", sent)
	}
	uitest.Cues(t, before, sound.Success)
}

func TestSecurityScore(t *testing.T) {
	steps := []SecurityStep{{ID: "p", Title: "Add passkey"}}
	tt := show(t, func() { SecurityScore(always(80), steps, SecurityScoreOptions{}) }, 500, 250)
	if !tt.HasText("80") || !tt.HasText("Add passkey") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestAPIKeys(t *testing.T) {
	keys := state(APIKey{ID: "k1", Name: "CI", Prefix: "ck_", Secret: "secret"})
	tt := show(t, func() { APIKeys(keys, APIKeysOptions{}) }, 500, 250)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Copy CI")
	if tt.Clipboard() != "secret" || strings.Contains(strings.Join(tt.Texts(), "\n"), "secret") {
		t.Errorf("clipboard or texts leaked: %q", tt.Texts())
	}
	uitest.Click(t, tt, "Revoke CI")
	if !keys.Peek()[0].Revoked {
		t.Error("key not revoked")
	}
	uitest.Cues(t, before, sound.Pop, sound.Delete)
}

func TestPlanCard(t *testing.T) {
	changes := 0
	plan := Plan{Name: "Pro", Price: "$10", Features: []string{"All"}}
	tt := show(t, func() { PlanCard(always(plan), true, func() { changes++ }, PlanCardOptions{}) }, 500, 350)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Change plan")
	if changes != 1 || !tt.HasText("Current plan") {
		t.Errorf("changes %d texts %q", changes, tt.Texts())
	}
	uitest.Cues(t, before, sound.Tap)
}

func TestUsage(t *testing.T) {
	resources := []Resource{{ID: "s", Name: "Storage", Unit: "GB", Used: 8, Limit: 10}}
	tt := show(t, func() { Usage(resources, UsageOptions{}) }, 500, 220)
	if !tt.HasText("8 of 10 GB") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestInvoiceList(t *testing.T) {
	downloaded := ui.NewSignal("")
	invoices := []Invoice{{ID: "i1", Number: "INV-1", Date: "Oct 1", Amount: "$10", URL: "https://example.test/i"}}
	tt := show(t, func() { InvoiceList(invoices, downloaded, InvoiceListOptions{}) }, 500, 220)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Download INV-1")
	if urls := tt.OpenedURLs(); downloaded.Peek() != "i1" || !slices.Equal(urls, []string{invoices[0].URL}) {
		t.Errorf("downloaded %q opened %q", downloaded.Peek(), urls)
	}
	uitest.Cues(t, before, sound.Tap)
}
