package agent

import (
	"bytes"
	"image"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPlotsEndAsNew(t *testing.T) {
	used, amount, progress, state := ui.NewSignal(1200), ui.NewSignal(20.5), ui.NewSignal(0.4), ui.NewSignal(Idle)
	checks := items(EvalCheck{"a", "Accuracy", 0.92, 0.8}, EvalCheck{"t", "Tone", 0.55, 0.7})
	steps := items(RunStep{"p", "Plan", 2 * time.Second, StepDone}, RunStep{"w", "Write", 4 * time.Second, StepPending})
	for _, c := range []struct {
		name   string
		view   func()
		change func()
	}{
		{"tokens", func() { TokenCount(used.Get, 4000, TokenCountOptions{}) }, func() { used.Set(3900) }},
		{"ring", func() { ContextMeter(used.Get, 4000, ContextMeterOptions{}) }, func() { used.Set(400) }},
		{"cost", func() { CostMeter(amount, 50, "USD", CostMeterOptions{}) }, func() { amount.Set(45) }},
		{"image", func() { ImageGenerating("A lighthouse", progress) }, func() { progress.Set(1) }},
		{"status", func() { AgentStatus(state.Get, AgentStatusOptions{}) }, func() { state.Set(Done) }},
		{"evals", func() { EvalScore("Evals", checks, EvalScoreOptions{}) },
			func() { checks.Set([]EvalCheck{{"a", "Accuracy", 0.3, 0.8}, {"t", "Tone", 0.9, 0.5}}) }},
		{"run", func() { RunTimeline("Run", steps, RunTimelineOptions{}) },
			func() {
				steps.Set([]RunStep{{"p", "Plan", 5 * time.Second, StepFailed}, {"w", "Write", time.Second, StepDone}})
			}},
	} {
		t.Run(c.name, func(t *testing.T) {
			tt := first(t, c.view, 440, 450)
			tt.Advance(2 * time.Second)
			before := bytes.Clone(tt.Image().Pix)
			c.change()
			uitest.Settles(t, tt, c.name)
			if bytes.Equal(before, tt.Image().Pix) {
				t.Errorf("%s looks as before", c.name)
			}
			if fresh := open(t, c.view, 440, 450); !alike(tt.Image(), fresh.Image()) {
				t.Errorf("%s differs from one built on the same values", c.name)
			}
		})
	}
}

// alike allows one step a channel of rounding.
func alike(a, b *image.RGBA) bool {
	if len(a.Pix) != len(b.Pix) {
		return false
	}
	for i := range a.Pix {
		if max(a.Pix[i], b.Pix[i])-min(a.Pix[i], b.Pix[i]) > 1 {
			return false
		}
	}
	return true
}

func TestRowsKeepTheirPlaces(t *testing.T) {
	steps := items(PlanStep{ID: "a", Title: "First", State: StepDone}, PlanStep{ID: "b", Title: "Second"})
	tt := open(t, func() { Plan("Plan", steps, PlanOptions{}) }, 400, 300)
	steps.Set([]PlanStep{{ID: "b", Title: "Second"}, {ID: "a", Title: "First", State: StepDone}})
	uitest.Rests(t, tt, "reordered plan")
	if a, b := uitest.Find(t, tt, "First"), uitest.Find(t, tt, "Second"); b.Y >= a.Y {
		t.Errorf("Second at %v, First at %v", b, a)
	}
}

func TestStarterGap(t *testing.T) {
	tt := open(t, func() { Suggestions("Starters", []Suggestion{{"a", "Go", "list"}}, ui.NewSignal("")) }, 300, 100)
	a, ok := tt.AccessByRole(ui.RoleButton, "Go")
	if !ok {
		t.Fatal("no chip")
	}
	words := uitest.Open(t, func() { ui.Row().Children(func() { ui.Text("Go").Style(rem(0.9)) }) }, 300, 100)
	// Border, padding, icon and gap beside the words.
	if around := a.Bounds.W - uitest.Find(t, words, "Go").W; around < 45 || around > 49 {
		t.Errorf("chip is %v wider than its words, want 46 to 48", around)
	}
}

func TestSendingKeepsTheFocus(t *testing.T) {
	draft := ui.NewSignal("hello")
	tt := open(t, func() { PromptBox(draft, "m", func(string) {}, PromptBoxOptions{}) }, 500, 300)
	if err := tt.Focus("Send"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Type("next")
	tt.Frame()
	if draft.Peek() != "next" {
		t.Errorf("draft %q, want the field to hold the focus", draft.Peek())
	}
}

func TestEmptyDraftIsNotSent(t *testing.T) {
	draft, sent := ui.NewSignal("  "), 0
	tt := open(t, func() { PromptBox(draft, "m", func(string) { sent++ }, PromptBoxOptions{}) }, 500, 300)
	uitest.Click(t, tt, "Ask anything")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.ClickAt(uitest.Find(t, tt, "Send").Center())
	tt.Frame()
	if sent != 0 {
		t.Errorf("sent %d blank drafts", sent)
	}
}

func TestAnotherSpacing(t *testing.T) {
	height := func(space float32, view func()) float32 {
		var c *ui.Context
		tt := uitest.Open(t, func() {
			c = ui.Current()
			ui.Column().Style(s.Width(400)).Children(view)
		}, 500, 900)
		theme := ui.LightTheme()
		theme.Spacing = space
		c.SetTheme(theme)
		tt.Advance(2 * time.Second)
		a, ok := tt.AccessNamed("probe")
		if !ok {
			t.Fatal("no probe")
		}
		return a.Bounds.H
	}
	for name, view := range map[string]func(){
		"approval": func() { Approval("shell", "ls", "why", ui.NewSignal(Undecided), ApprovalOptions{Title: "probe"}) },
		"plan":     func() { Plan("probe", []PlanStep{{ID: "a", Title: "One"}, {ID: "b", Title: "Two"}}, PlanOptions{}) },
		"cost":     func() { CostMeter(1, 2, "USD", CostMeterOptions{Label: "probe"}) },
		"eval":     func() { EvalScore("probe", []EvalCheck{{"a", "One", 1, 1}}, EvalScoreOptions{}) },
	} {
		if small, big := height(4, view), height(6, view); big <= small+4 {
			t.Errorf("%s: %v high at spacing 4, %v at 6", name, small, big)
		}
	}
}
