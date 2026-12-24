package agent

import (
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// framed lays view out in a padded column of width.
func framed(width float32, view func()) func() {
	return func() { ui.Column().Style(s.Width(width), s.Padding(10)).Children(view) }
}

func TestAgentBoardColumnsAndFlight(t *testing.T) {
	for _, settle := range []time.Duration{800 * time.Millisecond, 1500 * time.Millisecond} {
		agents := items(BoardAgent{ID: "a", Name: "Alpha", Status: Working}, BoardAgent{ID: "b", Name: "Beta", Status: Blocked})
		tt := uitest.Open(t, framed(500, func() { AgentBoard("Team", agents, AgentBoardOptions{}) }), 600, 500)
		tt.Advance(settle)
		a, b := uitest.Find(t, tt, "Alpha"), uitest.Find(t, tt, "Beta")
		if a.W > 250 || a.X+a.W > b.X {
			t.Fatalf("columns overlap: %v %v", a, b)
		}
		agents.Set([]BoardAgent{{ID: "a", Name: "Alpha", Status: Blocked}, {ID: "b", Name: "Beta", Status: Blocked}})
		tt.Frame()
		tt.Advance(16 * time.Millisecond)
		if n := dark(tt, a); n < 20 {
			t.Errorf("after %v: card left its column at once: %d dark pixels where it was", settle, n)
		}
		tt.Advance(time.Second)
		if n := dark(tt, a); n > 0 {
			t.Errorf("after %v: card stayed: %d dark pixels", settle, n)
		}
	}
}

func TestSearchStepsLabelsLikeKeys(t *testing.T) {
	uitest.Open(t, func() {
		SearchSteps("Search", []SearchStep{{ID: "a", Label: "sep.Reading"}, {ID: "b", Label: "Reading", State: StepRunning}})
	}, 500, 400)
	panics(t, `agent: SearchSteps "Search" step "Reading" needs a unique label, a count and a known state`, func() {
		SearchSteps("Search", []SearchStep{{ID: "a", Label: "Reading"}, {ID: "b", Label: "Reading"}})
	})
}

// dark counts near-black text pixels inside r.
func dark(tt *ui.Tester, r ui.Rect) int {
	img, n := tt.Image(), 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); p.R < 80 && p.G < 80 && p.B < 80 {
				n++
			}
		}
	}
	return n
}

func TestContextFilesLongNameAndEmpty(t *testing.T) {
	name := strings.Repeat("quarterly-revenue-", 6) + ".csv"
	files := items(ContextFile{"q", name, 10})
	tt := uitest.Open(t, framed(320, func() { ContextFiles("Files", files, ContextFilesOptions{}) }), 500, 300)
	tt.Advance(time.Second)
	if r := uitest.Find(t, tt, "Remove "+name); r.X+r.W > 330 {
		t.Fatalf("remove pushed out: %v", r)
	}
	click(t, tt, "Remove "+name)
	tt.Advance(time.Second)
	if len(files.Peek()) != 0 {
		t.Errorf("files %v", files.Peek())
	}
	shows(t, tt, "No files attached")
}

func TestRateAnswerLongReasonFits(t *testing.T) {
	long := strings.Repeat("The answer ignored the attached spreadsheet ", 3)
	tt := uitest.Open(t, framed(320, func() {
		RateAnswer(ui.NewSignal(-1), []RateReason{{"l", long}}, ui.NewSignal(""), ui.NewSignal(false), RateAnswerOptions{})
	}), 500, 400)
	tt.Advance(time.Second)
	if r := uitest.Find(t, tt, long); r.X+r.W > 330 {
		t.Errorf("reason overflows to %v", r.X+r.W)
	}
}

func TestDiffKinds(t *testing.T) {
	lines := []string{"--- a/x.go", "+++ b/x.go", "@@ -1 +1 @@", "-----", "++counter;", " same"}
	if got := string(diffKinds(lines)); got != "   -+ " {
		t.Errorf("kinds %q", got)
	}
}

func TestAgentWelcomeSharedLabel(t *testing.T) {
	uitest.Open(t, func() {
		AgentWelcome("Hi", []Suggestion{{"r", "Research", "search"}}, []Capability{{ID: "r", Icon: "search", Title: "Research"}},
			ui.NewSignal(""), AgentWelcomeOptions{})
	}, 500, 400)
}
