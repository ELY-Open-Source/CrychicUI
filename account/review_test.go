package account

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestResetRejectsShortMixedPassword(t *testing.T) {
	sends := 0
	tt := show(t, func() {
		ResetPassword(ui.NewSignal(ResetValue{Password: "Aa1", Confirm: "Aa1"}), func(string) { sends++ }, ResetPasswordOptions{})
	}, 500, 350)
	uitest.Click(t, tt, "Reset password")
	if sends != 0 || !tt.HasText("Weak") {
		t.Errorf("short password accepted: sent %d texts %q", sends, tt.Texts())
	}
}

func TestUsageFractions(t *testing.T) {
	resources := []Resource{{ID: "s", Name: "Storage", Unit: "GB", Used: 0.1, Limit: 0.2}}
	tt := show(t, func() { Usage(resources, UsageOptions{}) }, 500, 220)
	if !tt.HasText("0.1 of 0.2 GB") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestAPIKeyCopyTracksSecret(t *testing.T) {
	key := APIKey{ID: "k1", Name: "CI", Prefix: "ck_", Secret: "first"}
	keys := state(key)
	tt := show(t, func() { APIKeys(keys, APIKeysOptions{}) }, 500, 250)
	uitest.Click(t, tt, "Copy CI")
	if !tt.HasText("Copied") {
		t.Errorf("no copied state: %q", tt.Texts())
	}
	key.Secret = "second"
	keys.Set([]APIKey{key})
	tt.Frame()
	if !tt.HasText("Copy") || tt.HasText("Copied") || tt.Clipboard() != "first" {
		t.Errorf("stale copy state: %q clipboard %q", tt.Texts(), tt.Clipboard())
	}
}

func TestSignInSubmitKeepsFocusOnError(t *testing.T) {
	value := ui.NewSignal(Credentials{Email: "ana@example.com", Password: "password"})
	message := ui.NewSignal("")
	tt := show(t, func() {
		SignIn(value, nil, ui.NewSignal(""), func(string) {}, SignInOptions{Error: message.Get})
	}, 500, 400)
	uitest.Click(t, tt, "Sign in")
	message.Set("Try again")
	tt.Frame()
	if !tt.Focused("Sign in") {
		t.Error("submit lost focus after error")
	}
}

func TestPlanButtonKeepsFocusOnFeatureInsert(t *testing.T) {
	features := state[string]()
	plan := func() Plan { return Plan{Name: "Pro", Price: "$10", Features: features.Get()} }
	tt := show(t, func() { PlanCard(plan, true, func() {}, PlanCardOptions{}) }, 500, 350)
	uitest.Click(t, tt, "Change plan")
	features.Set([]string{"New feature"})
	tt.Frame()
	if !tt.Focused("Change plan") || !tt.HasExactText("New feature") {
		t.Errorf("change button focused %v after insertion: %q", tt.Focused("Change plan"), tt.Texts())
	}
}

func TestBackupCodesIdentityDuringReorder(t *testing.T) {
	codes := state(BackupCode{"a", "code-A"}, BackupCode{"b", "code-B"})
	tt := show(t, func() { BackupCodes(codes, ui.NewSignal(""), BackupCodesOptions{}) }, 500, 250)
	swapUnderPress(t, tt, "code-A", flip(codes))
	if tt.Clipboard() == "code-B" {
		t.Error("reordered press copied the wrong code")
	}
	if tt.Clipboard() != "" && tt.Clipboard() != "code-A" {
		t.Errorf("unexpected clipboard %q", tt.Clipboard())
	}
}

func TestBackupCodesMayRepeat(t *testing.T) {
	codes := []BackupCode{{"a", "same-secret"}, {"b", "same-secret"}}
	uitest.Open(t, func() { BackupCodes(codes, ui.NewSignal(""), BackupCodesOptions{}) }, 500, 220)
}
