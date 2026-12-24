package gallery

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestFormDemosLogEdits(t *testing.T) {
	ran := 0
	for _, e := range Entries() {
		switch e.Name {
		case "FormCard", "InlineForm", "ContactForm", "LoginBox", "NewsletterForm", "ProfileForm", "PaymentForm",
			"BugReport", "TypeToConfirm", "DynamicFields", "ActionBar", "QuestionBlock", "Repeater", "NumberRange":
		default:
			continue
		}
		ran++
		var logs []string
		tt := uitest.Open(t, func() { e.Demo(func(s string) { logs = append(logs, s) }) }, 600, 700)
		tt.Advance(0)
		tt.Key(0, ui.KeyTab)
		if e.Name == "ActionBar" {
			// Its scroll area is the first stop.
			tt.Key(0, ui.KeyTab)
		}
		tt.Type("4")
		tt.Frame()
		if len(logs) == 0 {
			t.Errorf("%s: typing logged nothing", e.Name)
		}
	}
	if ran != 14 {
		t.Errorf("ran %d demos, want 14", ran)
	}
}

func TestSurveyDemoLogsBack(t *testing.T) {
	var logs []string
	tt := uitest.Open(t, func() { demoSurvey(func(s string) { logs = append(logs, s) }) }, 600, 500)
	uitest.Click(t, tt, "Daily")
	tt.Advance(time.Second)
	uitest.Click(t, tt, "Back")
	tt.Frame()
	if !slices.Contains(logs, "back") {
		t.Errorf("logs %q", logs)
	}
}

func TestRepeaterDemoNumbersFollowTheRows(t *testing.T) {
	tt := uitest.Open(t, func() { demoRepeater(func(string) {}) }, 600, 500)
	uitest.Click(t, tt, "Add another")
	uitest.Rests(t, tt, "two guests")
	uitest.Find(t, tt, "Guest 2 name")
	uitest.Click(t, tt, "Remove group 1")
	uitest.Rests(t, tt, "one guest")
	uitest.Find(t, tt, "Guest 1 name")
	if tt.HasText("Guest 2 name") {
		t.Errorf("texts %q", tt.Texts())
	}
}
