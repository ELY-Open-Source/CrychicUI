package account

import (
	"math"
	"strconv"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestTwinsShareAColumn(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Children(func() {
			for range 2 {
				Providers([]string{"Google"}, ui.NewSignal(""), func(string) {}, ProvidersOptions{})
				ui.Text("Footer")
			}
			for range 2 {
				SignUp(ui.NewSignal(SignUpValue{}), func(SignUpValue) {}, SignUpOptions{})
				ui.Text("Footer")
			}
		})
	}, 600, 1200)
	footers := 0
	for _, text := range tt.Texts() {
		if text == "Footer" {
			footers++
		}
	}
	if footers != 4 {
		t.Errorf("%d footers, want 4", footers)
	}
}

func TestUsageHugeValues(t *testing.T) {
	r := []Resource{{ID: "s", Name: "Storage", Unit: "GB", Used: math.MaxFloat64, Limit: math.MaxFloat64}}
	tt := show(t, narrow(func() { Usage(r, UsageOptions{}) }), 500, 400)
	if name := uitest.Find(t, tt, "Storage"); name.W < 40 {
		t.Errorf("the resource name shrank away: %+v", name)
	}
	big := strconv.FormatFloat(math.MaxFloat64, 'g', -1, 64)
	if v := uitest.Find(t, tt, big+" of "+big+" GB"); v.X+v.W > 330.5 {
		t.Errorf("value spans to %.1f past the 330 card edge", v.X+v.W)
	}
	panics(t, `account: Usage "Storage" percent overflows`, func() {
		Usage([]Resource{{ID: "s", Name: "Storage", Unit: "GB", Used: 1e308, Limit: 1}}, UsageOptions{})
	})
}

func TestLongMetaLeavesActions(t *testing.T) {
	long := "October 21, 2026 at 10:45 AM"
	sessions := state(Session{ID: "a", Device: "iPad Air", Location: "Seattle, WA", Last: long})
	tt := show(t, narrow(func() { Sessions(sessions, SessionsOptions{}) }), 500, 400)
	clears(t, tt, long, "Sign out iPad Air")

	created := "Created " + long
	keys := state(APIKey{ID: "s", Name: "Staging", Prefix: "ck_test_", Secret: "2", Created: created})
	tt = show(t, narrow(func() { APIKeys(keys, APIKeysOptions{}) }), 500, 400)
	clears(t, tt, created, "Copy Staging")
}

func TestPlanBorderAnimates(t *testing.T) {
	current := ui.NewSignal(false)
	tt := show(t, func() {
		PlanCard(always(Plan{Name: "Studio", Price: "$24"}), current, func() {}, PlanCardOptions{})
	}, 500, 400)
	current.Set(true)
	tt.Frame()
	if !tt.Animating() {
		t.Error("current border snapped instead of animating")
	}
}

func TestRowsFollowTheSpacing(t *testing.T) {
	var c *ui.Context
	tt := show(t, func() {
		c = ui.Current()
		Sessions(state(Session{ID: "a", Device: "iPad Air", Last: "now"}), SessionsOptions{})
	}, 500, 400)
	left := uitest.Find(t, tt, "iPad Air").X
	theme := ui.LightTheme()
	theme.Spacing = 5
	c.SetTheme(theme)
	tt.Advance(1e9)
	if x := uitest.Find(t, tt, "iPad Air").X; x <= left {
		t.Errorf("the device stays at %v with more spacing, was %v", x, left)
	}
}
