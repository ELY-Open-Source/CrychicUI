package agent

import (
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestProposedDiff(t *testing.T) {
	diff := "@@ -1,3 +1,3 @@\n # Launch\n-Ship in June\n+Ship in July\n+Add pricing slide\n"
	for _, tc := range []struct {
		button, shown string
		want          Decision
		cue           sound.Cue
	}{{"Apply", "Applied", Allowed, sound.Success}, {"Reject", "Rejected", Denied, sound.Close}} {
		decision, changed := ui.NewSignal(Undecided), 0
		tt := open(t, func() { counted(ProposedDiff("docs/deck.md", diff, decision, ProposedDiffOptions{}), &changed) }, 600, 400)
		shows(t, tt, "+2", "−1")
		if !tt.HasText("Ship in July") {
			t.Fatalf("texts %q", tt.Texts())
		}
		before := uitest.Baseline()
		click(t, tt, tc.button)
		uitest.Rests(t, tt, "decided diff")
		if decision.Peek() != tc.want || changed != 1 || !tt.HasExactText(tc.shown) || tt.Click("Apply") == nil {
			t.Errorf("%s: decision %d changed %d texts %q", tc.button, decision.Peek(), changed, tt.Texts())
		}
		uitest.Cues(t, before, tc.cue)
		decision.Set(Undecided)
		uitest.Rests(t, tt, "asked again")
		shows(t, tt, "Apply", "Reject")
		if changed != 1 {
			t.Error("the app's own Set reported a change")
		}
	}
	panics(t, `agent: ProposedDiff "a" needs a path, a diff and a decision`, func() { ProposedDiff("a", "+b", nil, ProposedDiffOptions{}) })
}

func TestEvalScore(t *testing.T) {
	checks := items(EvalCheck{"a", "Accuracy", 0.92, 0.8}, EvalCheck{"t", "Tone", 0.55, 0.7})
	tt := open(t, func() { EvalScore("Evals", checks, EvalScoreOptions{}) }, 500, 300)
	shows(t, tt, "1 of 2 passed", "0.92", "0.55")
	checks.Set([]EvalCheck{{"a", "Accuracy", 0.92, 0.8}, {"t", "Tone", 0.75, 0.7}})
	uitest.Rests(t, tt, "better score")
	shows(t, tt, "2 of 2 passed", "0.75")
	panics(t, `agent: EvalScore "E" check "x" needs values from 0 to 1`, func() {
		EvalScore("E", []EvalCheck{{ID: "x", Name: "x", Score: 2}}, EvalScoreOptions{})
	})
}

func TestRateAnswer(t *testing.T) {
	rating, reason, sent, changed := ui.NewSignal(0), ui.NewSignal(""), ui.NewSignal(false), 0
	reasons := []RateReason{{"i", "Inaccurate"}, {"l", "Too long"}}
	tt := open(t, func() { counted(RateAnswer(rating, reasons, reason, sent, RateAnswerOptions{}), &changed) }, 500, 300)
	lacks(t, tt, "Too long")
	before := uitest.Baseline()
	click(t, tt, "Not helpful")
	uitest.Rests(t, tt, "reasons")
	tt.ClickAt(uitest.Find(t, tt, "Send feedback").Center())
	tt.Frame()
	if sent.Peek() {
		t.Fatal("sent without a reason")
	}
	click(t, tt, "Too long")
	click(t, tt, "Send feedback")
	uitest.Rests(t, tt, "thanks")
	if !sent.Peek() || rating.Peek() != -1 || reason.Peek() != "l" || changed != 3 {
		t.Errorf("rating %d reason %q sent %v changed %d", rating.Peek(), reason.Peek(), sent.Peek(), changed)
	}
	shows(t, tt, "Thanks for the feedback")
	uitest.Cues(t, before, sound.Toggle, sound.Select, sound.Send)
	sent.Set(false)
	rating.Set(1)
	uitest.Rests(t, tt, "asked again")
	if !tt.Checked("Helpful") || !tt.Checked("Too long") || changed != 3 {
		t.Errorf("the app's values show wrong, changed %d: %q", changed, tt.Texts())
	}
}

func TestStreamCode(t *testing.T) {
	code := "package main\n\nfunc main() {\n\tprintln(\"hi\")\n}\n"
	done, copies := ui.NewSignal(false), 0
	tt := first(t, func() { StreamCode("go", code, done, StreamCodeOptions{OnCopy: func() { copies++ }}) }, 500, 400)
	tt.Advance(130 * time.Millisecond)
	if strings.Contains(strings.Join(tt.Texts(), " "), "println") {
		t.Errorf("revealed everything: %q", tt.Texts())
	}
	tt.Advance(2 * time.Second)
	shows(t, tt, "    println(\"hi\")", "5")
	done.Set(true)
	tt.Frame()
	uitest.Rests(t, tt, "stream")
	before := uitest.Baseline()
	click(t, tt, "Copy")
	if tt.Clipboard() != code || copies != 1 {
		t.Errorf("clipboard %q copies %d", tt.Clipboard(), copies)
	}
	uitest.Cues(t, before, sound.Pop)
	panics(t, `agent: StreamCode "go" needs a language and code`, func() { StreamCode("go", "", false, StreamCodeOptions{}) })
}

func TestSearchSteps(t *testing.T) {
	steps := items(SearchStep{ID: "s", Label: "Searching", Count: 12, State: StepDone},
		SearchStep{ID: "r", Label: "Reading", Count: 3, State: StepRunning}, SearchStep{ID: "w", Label: "Writing"})
	tt := first(t, func() { SearchSteps("Research", steps) }, 600, 200)
	shows(t, tt, "12", "Reading")
	if !moves(tt, 200*time.Millisecond) {
		t.Error("the running phase does not spin")
	}
	steps.Set([]SearchStep{{ID: "s", Label: "Searching", Count: 14, State: StepDone}, {ID: "r", Label: "Reading", State: StepDone}})
	uitest.Rests(t, tt, "finished search")
	shows(t, tt, "14")
	lacks(t, tt, "Writing", "3")
	panics(t, `agent: SearchSteps "S" step "x" needs a unique label, a count and a known state`, func() {
		SearchSteps("S", []SearchStep{{ID: "x", Label: "x", Count: -1}})
	})
}

func TestImageGenerating(t *testing.T) {
	progress := ui.NewSignal(0.4)
	tt := first(t, func() { ImageGenerating("A lighthouse at dusk", progress) }, 500, 450)
	shows(t, tt, "40%", "A lighthouse at dusk")
	if !moves(tt, 200*time.Millisecond) {
		t.Error("no sheen")
	}
	progress.Set(1)
	tt.Frame()
	uitest.Rests(t, tt, "finished image")
	shows(t, tt, "100%")
	panics(t, `agent: ImageGenerating "x" needs a prompt and progress from 0 to 1`, func() { ImageGenerating("x", 2) })
}

func TestAgentHandoff(t *testing.T) {
	at := time.Date(2026, 10, 24, 9, 30, 0, 0, time.Local)
	tt := first(t, func() { AgentHandoff("Researcher", "Writer", "Sources gathered", at) }, 600, 300)
	shows(t, tt, "Researcher", "Sources gathered")
	if !moves(tt, 200*time.Millisecond) {
		t.Error("handoff does not move")
	}
	uitest.Rests(t, tt, "handoff")
	panics(t, `agent: AgentHandoff "a" needs two agents and a time`, func() { AgentHandoff("a", "b", "", time.Time{}) })
}

func TestStopButton(t *testing.T) {
	running, stops := ui.NewSignal(true), 0
	tt := first(t, func() { StopButton(running, func() { stops++ }, StopButtonOptions{}) }, 300, 200)
	if !moves(tt, 200*time.Millisecond) {
		t.Error("stop does not pulse")
	}
	before := uitest.Baseline()
	click(t, tt, "Stop")
	if stops != 1 {
		t.Fatalf("stops %d", stops)
	}
	uitest.Cues(t, before, sound.Close)
	running.Set(false)
	tt.Frame()
	uitest.Rests(t, tt, "stopped")
	again := uitest.Baseline()
	tt.ClickAt(uitest.Find(t, tt, "Stop").Center())
	tt.Frame()
	uitest.Cues(t, again)
	if stops != 1 {
		t.Error("stop ran with nothing running")
	}
}

func TestPromptHistory(t *testing.T) {
	entries := []PastPrompt{{"a", "Draft the deck"}, {"b", "Review the brief"}, {"c", "Plan the sprint"}}
	at, changed := ui.NewSignal("a"), 0
	tt := open(t, func() { counted(PromptHistory(entries, at, PromptHistoryOptions{}), &changed) }, 500, 300)
	shows(t, tt, "1 of 3", "Plan the sprint")
	before := uitest.Baseline()
	click(t, tt, "Older")
	if at.Peek() != "b" || changed != 1 {
		t.Fatalf("at %q changed %d", at.Peek(), changed)
	}
	shows(t, tt, "2 of 3")
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if at.Peek() != "c" {
		t.Errorf("up keys left at %q", at.Peek())
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if at.Peek() != "b" {
		t.Errorf("down key left at %q", at.Peek())
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	at.Set("a")
	tt.Frame()
	shows(t, tt, "1 of 3")
	if changed != 3 {
		t.Errorf("changed %d, want the user's 3", changed)
	}
	panics(t, "agent: PromptHistory needs entries and a position, got -1 of 3", func() {
		PromptHistory(entries, ui.NewSignal("d"), PromptHistoryOptions{})
	})
}

func TestAgentWelcome(t *testing.T) {
	picked, changed := ui.NewSignal(""), 0
	prompts := []Suggestion{{"d", "Draft the deck", "presentation"}, {"p", "Plan a trip", "map"}}
	caps := []Capability{{"r", "search", "Research", "Reads the web"}, {ID: "c", Icon: "code", Title: "Code"}}
	tt := first(t, func() {
		counted(AgentWelcome("Good morning, Ana", prompts, caps, picked, AgentWelcomeOptions{Subtitle: "How can I help?"}), &changed)
	}, 700, 500)
	if !moves(tt, 100*time.Millisecond) {
		t.Error("welcome does not rise in")
	}
	uitest.Rests(t, tt, "welcome")
	shows(t, tt, "Reads the web", "How can I help?")
	before := uitest.Baseline()
	click(t, tt, "Plan a trip")
	if picked.Peek() != "p" || changed != 1 {
		t.Errorf("picked %q changed %d", picked.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tap)
	picked.Set("d")
	tt.Frame()
	if !tt.Checked("Draft the deck") || tt.Checked("Plan a trip") || changed != 1 {
		t.Errorf("the app's pick shows wrong, changed %d", changed)
	}
}
