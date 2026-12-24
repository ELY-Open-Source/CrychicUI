package account

import (
	"math"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestAccessibility(t *testing.T) {
	v, changes := ui.NewSignal(A11y{}), 0
	tt := show(t, func() { Accessibility(v, AccessibilityOptions{}).OnChange(func() { changes++ }) }, 420, 520)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Reduce motion")
	if got := v.Peek(); !got.ReduceMotion || got.HighContrast || changes != 1 {
		t.Errorf("motion switch gave %+v after %d changes", got, changes)
	}
	uitest.Cues(t, before, sound.Toggle)
	before = uitest.Baseline()
	uitest.Click(t, tt, "Text size 3")
	if v.Peek().TextSize != 2 || changes != 2 {
		t.Errorf("size step gave %+v after %d changes", v.Peek(), changes)
	}
	uitest.Cues(t, before, sound.Toggle)
	uitest.Settles(t, tt, "size step")
	before = uitest.Baseline()
	uitest.Click(t, tt, "Text size 3")
	if v.Peek().TextSize != 2 || changes != 2 {
		t.Errorf("the chosen size changed again: %+v, %d changes", v.Peek(), changes)
	}
	uitest.Cues(t, before)
	panics(t, `account: Accessibility "" needs a value with text size 0..3`, func() {
		Accessibility(ui.NewSignal(A11y{TextSize: 4}), AccessibilityOptions{})
	})
}

func TestSignOut(t *testing.T) {
	clicks := 0
	tt := show(t, func() { SignOut("Maya Chen", func() { clicks++ }, SignOutOptions{}) }, 420, 400)
	if !tt.HasText("You're signed out") || !tt.HasText("See you soon, Maya Chen.") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Sign in again")
	if clicks != 1 {
		t.Errorf("sign in reported %d clicks", clicks)
	}
	uitest.Cues(t, before, sound.Tap)
	panics(t, "account: SignOut needs a name", func() { SignOut("", func() {}, SignOutOptions{}) })
}

func TestVerifyBanner(t *testing.T) {
	resent, changes := ui.NewSignal(0), 0
	tt := show(t, func() {
		VerifyBanner("maya@kiln.co", resent, VerifyBannerOptions{}).OnChange(func() { changes++ })
	}, 520, 300)
	if !tt.HasText("Verify maya@kiln.co to keep your account secure.") || tt.HasText("Email sent") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Resend email")
	uitest.Settles(t, tt, "sent mark")
	if resent.Peek() != 1 || changes != 1 || !tt.HasText("Email sent") {
		t.Errorf("resend gave %d sends, %d changes, texts %q", resent.Peek(), changes, tt.Texts())
	}
	uitest.Cues(t, before, sound.Send)
	panics(t, `account: VerifyBanner "not an email" needs an email and resend count`, func() {
		VerifyBanner("not an email", ui.NewSignal(0), VerifyBannerOptions{})
	})
	full := ui.NewSignal(math.MaxInt)
	tt = show(t, func() { VerifyBanner("maya@kiln.co", full, VerifyBannerOptions{}) }, 520, 300)
	before = uitest.Baseline()
	uitest.Click(t, tt, "Resend email")
	if full.Peek() != math.MaxInt {
		t.Errorf("a full resend count wrapped to %d", full.Peek())
	}
	uitest.Cues(t, before)
}
