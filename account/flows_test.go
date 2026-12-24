package account

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestDataExport(t *testing.T) {
	status, downloads := ui.NewSignal(ExportIdle), 0
	tt := show(t, func() {
		DataExport(status, 0.4, DataExportOptions{URL: always("https://kiln.co/x.zip"), OnDownload: func() { downloads++ }})
	}, 500, 400)
	uitest.Click(t, tt, "Request export")
	tt.Advance(time.Second)
	if status.Peek() != ExportPreparing || !tt.HasExactText("40%") {
		t.Fatalf("preparing: %v %q", status.Peek(), tt.Texts())
	}
	status.Set(ExportReady)
	tt.Frame()
	uitest.Settles(t, tt, "ready")
	uitest.Click(t, tt, "Download ZIP")
	if urls := tt.OpenedURLs(); !slices.Equal(urls, []string{"https://kiln.co/x.zip"}) || downloads != 1 {
		t.Errorf("opened %v, %d downloads", urls, downloads)
	}
}

func TestMenus(t *testing.T) {
	var chosen []string
	items := []MenuItem{{ID: "settings", Label: "Settings", Icon: "settings"}}
	tt := show(t, func() {
		AccountMenu("Maya Chen", "m@k.co", items, func(id string) { chosen = append(chosen, id) }, AccountMenuOptions{})
	}, 500, 500)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Account menu")
	uitest.Click(t, tt, "Sign out")
	if !slices.Equal(chosen, []string{"signout"}) {
		t.Errorf("chosen %q", chosen)
	}
	uitest.Cues(t, before, sound.Open, sound.Close)

	orgs := []Org{{ID: "k", Name: "Kiln & Co.", Plan: "Studio"}, {ID: "b", Name: "Berg Furniture", Plan: "Pro"}}
	current := ui.NewSignal("k")
	tt = show(t, func() { OrgSwitcher(orgs, current, OrgSwitcherOptions{}) }, 500, 500)
	if !tt.HasExactText("KC") {
		t.Errorf("initials skip symbols: %q", tt.Texts())
	}
	uitest.Click(t, tt, "Switch organization")
	uitest.Click(t, tt, "Berg Furniture")
	if current.Peek() != "b" {
		t.Errorf("current %q", current.Peek())
	}
}

func TestOnboardingAndWelcome(t *testing.T) {
	steps := state(Step{ID: "a", Title: "Add your logo", Done: true}, Step{ID: "b", Title: "Invite your team"})
	tt := show(t, func() { Onboarding(steps, OnboardingOptions{}) }, 500, 500)
	uitest.Click(t, tt, "Invite your team")
	if !tt.HasExactText("You're all set") || !tt.HasExactText("2 of 2 done") {
		t.Errorf("onboarding: %q", tt.Texts())
	}

	page := ui.NewSignal(0)
	slides := []Slide{{Icon: "sparkles", Title: "Welcome", Text: "Hi"}, {Icon: "users", Title: "Team", Text: "Invite"}}
	tt = show(t, func() { Welcome(slides, page, WelcomeOptions{}) }, 500, 500)
	uitest.Click(t, tt, "Next")
	if page.Peek() != 1 || tt.HasText("Skip") {
		t.Fatalf("page %d texts %q", page.Peek(), tt.Texts())
	}
	uitest.Click(t, tt, "Get started")
	if page.Peek() != 2 || !tt.HasExactText("Welcome aboard") {
		t.Errorf("finish: %d %q", page.Peek(), tt.Texts())
	}
}

func TestLockout(t *testing.T) {
	var start time.Time
	lock := func(d time.Duration) *ui.Tester {
		return uitest.Open(t, uitest.Padded(func() {
			start = ui.Untrack(ui.Current().Now)
			Lockout(start, start.Add(d), LockoutOptions{})
		}), 500, 500)
	}
	tt := lock(5 * time.Minute)
	opening := tt.Now().Sub(start)
	if !tt.HasExactText("05:00") {
		t.Fatalf("start: %q", tt.Texts())
	}
	tt.Advance(61500 * time.Millisecond)
	if !tt.HasExactText("03:59") {
		t.Errorf("after 61s: %q", tt.Texts())
	}
	tt.Advance(5 * time.Minute)
	if !tt.HasExactText("You can try again now") {
		t.Errorf("unlocked: %q", tt.Texts())
	}
	if n := tt.Timers(); n != 0 {
		t.Errorf("%d timers run on after the lock", n)
	}
	at := tt.Now()
	if got := secondsTo(at.Add(90*time.Second+time.Nanosecond), at); got != 91 {
		t.Errorf("90 s and 1 ns are %d s, want 91", got)
	}
	// 90 s and 1 ns are left as it shows.
	if tt = lock(opening + 90*time.Second + time.Nanosecond); !tt.HasExactText("01:31") {
		t.Errorf("a part second rounds up: %q", tt.Texts())
	}
}
