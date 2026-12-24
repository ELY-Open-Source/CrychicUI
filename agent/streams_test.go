package agent

import (
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestPromptBox(t *testing.T) {
	draft, changed, attached := ui.NewSignal(""), 0, 0
	var sent []string
	tt := open(t, func() {
		counted(PromptBox(draft, "GPT-6.1", func(x string) {
			sent = append(sent, x)
			if draft.Peek() != "" {
				t.Error("sent with a draft left")
			}
		}, PromptBoxOptions{OnAttach: func() { attached++ }}), &changed)
	}, 500, 300)
	shows(t, tt, "GPT-6.1")
	before := uitest.Baseline()
	click(t, tt, "Ask anything")
	tt.Type("review the deck")
	tt.Frame()
	if changed == 0 {
		t.Fatal("typing did not report a change")
	}
	edits := changed
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(sent) != 1 || sent[0] != "review the deck" || draft.Peek() != "" || changed != edits+1 {
		t.Fatalf("sent %q draft %q changed %d after %d", sent, draft.Peek(), changed, edits)
	}
	uitest.Cues(t, before, sound.Send)
	again := uitest.Baseline()
	click(t, tt, "Attach")
	if attached != 1 {
		t.Errorf("attached %d", attached)
	}
	uitest.Cues(t, again, sound.Tap)
	draft.Set("from the app")
	tt.Frame()
	if changed != edits+1 {
		t.Error("the app's own Set reported a change")
	}
	click(t, tt, "Send")
	if len(sent) != 2 || sent[1] != "from the app" || draft.Peek() != "" || changed != edits+2 {
		t.Errorf("sent %q draft %q changed %d after %d", sent, draft.Peek(), changed, edits)
	}
	const bad = "agent: PromptBox needs a draft, a model and a send func"
	panics(t, bad, func() { PromptBox(draft, "", func(string) {}, PromptBoxOptions{}) })
	panics(t, bad, func() { PromptBox(draft, "m", nil, PromptBoxOptions{}) })
}

func TestStreamText(t *testing.T) {
	text, done := "one two three four five six seven eight nine ten", ui.NewSignal(false)
	tt := first(t, func() { StreamText(text, done) }, 500, 200)
	joined := func() string { return strings.Join(tt.Texts(), " ") }
	start := joined()
	tt.Advance(700 * time.Millisecond)
	second := joined()
	if len(second) <= len(start) {
		t.Errorf("text did not grow: %q then %q", start, second)
	}
	if strings.Contains(second, "nine ten") {
		t.Errorf("revealed everything: %q", second)
	}
	spaced := "one\n  two\tthree four"
	other := first(t, func() { StreamText(spaced, false) }, 500, 200)
	other.Advance(170 * time.Millisecond)
	if len(other.Texts()) == 0 {
		t.Error("spaced text shows nothing")
	}
	for _, x := range other.Texts() {
		if !strings.HasPrefix(spaced, x) {
			t.Errorf("%q is not a prefix of %q", x, spaced)
		}
	}
	tt.Advance(2 * time.Second)
	if !strings.Contains(joined(), "nine ten") || !tt.Animating() {
		t.Errorf("stream %q animating %v", joined(), tt.Animating())
	}
	done.Set(true)
	tt.Frame()
	uitest.Rests(t, tt, "stream")
	if !strings.Contains(joined(), "nine ten") {
		t.Errorf("final %q", joined())
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	done.Set(false)
	tt.Frame()
	if !strings.Contains(joined(), "nine ten") {
		t.Errorf("reduced motion %q", joined())
	}
}

func TestStreamTextFollowsGrowingText(t *testing.T) {
	text := ui.NewSignal("one two")
	tt := first(t, func() { StreamText(text, false) }, 500, 200)
	tt.Advance(time.Second)
	shows(t, tt, "one two")
	text.Set("one two three")
	tt.Advance(time.Second)
	shows(t, tt, "one two three")
}

func TestThinking(t *testing.T) {
	tt := first(t, func() { Thinking(ui.Current().Now(), ThinkingOptions{}) }, 400, 200)
	if !tt.HasText("Thinking") || !tt.HasExactText("0s") {
		t.Errorf("texts %q", tt.Texts())
	}
	if !moves(tt, 300*time.Millisecond) {
		t.Error("label does not shimmer")
	}
	tt.Advance(2100 * time.Millisecond)
	shows(t, tt, "2s")
	panics(t, "agent: Thinking needs a start time", func() { Thinking(time.Time{}, ThinkingOptions{}) })
}

func TestReasoning(t *testing.T) {
	const body = "Noon suits all three calendars."
	unfolded, changed := ui.NewSignal(false), 0
	tt := open(t, func() {
		counted(Reasoning(body, unfolded, ReasoningOptions{Took: always(12 * time.Second)}), &changed)
	}, 500, 300)
	shows(t, tt, "Thought for 12s")
	lacks(t, tt, body)
	before := uitest.Baseline()
	click(t, tt, "Thought for 12s")
	uitest.Rests(t, tt, "open reasoning")
	if !unfolded.Peek() || changed != 1 {
		t.Errorf("open %v changed %d", unfolded.Peek(), changed)
	}
	shows(t, tt, body)
	uitest.Cues(t, before, sound.Toggle)
	unfolded.Set(false)
	uitest.Rests(t, tt, "closed reasoning")
	lacks(t, tt, body)
	if changed != 1 {
		t.Error("the app's own Set reported a change")
	}
	plain := first(t, func() { Reasoning("x", unfolded, ReasoningOptions{}) }, 300, 200)
	shows(t, plain, "Reasoning")
	panics(t, "agent: Reasoning needs a body, open and a time not negative", func() {
		Reasoning("x", unfolded, ReasoningOptions{Took: always(-time.Second)})
	})
}

func TestToolCall(t *testing.T) {
	unfolded, state, changed := ui.NewSignal(false), ui.NewSignal(StepRunning), 0
	tt := first(t, func() {
		counted(ToolCall("web_search", `{"query":"launch deck"}`, state.Get, unfolded, ToolCallOptions{}), &changed)
	}, 500, 300)
	if !tt.HasExactText("Running") || !tt.Animating() {
		t.Fatalf("running %q animating %v", tt.Texts(), tt.Animating())
	}
	before := uitest.Baseline()
	click(t, tt, "web_search")
	tt.Advance(time.Second)
	if !unfolded.Peek() || changed != 1 {
		t.Fatalf("open %v changed %d", unfolded.Peek(), changed)
	}
	shows(t, tt, "Input")
	uitest.Cues(t, before, sound.Toggle)
	state.Set(StepDone)
	tt.Frame()
	uitest.Rests(t, tt, "done call")
	shows(t, tt, "Done")
	lacks(t, tt, "Running")
	state.Set(StepFailed)
	tt.Frame()
	shows(t, tt, "Failed")
	unfolded.Set(false)
	uitest.Rests(t, tt, "closed call")
	lacks(t, tt, "Input")
	if changed != 1 {
		t.Error("the app's own Set reported a change")
	}
	panics(t, `agent: ToolCall "web_search" needs a name, open and a known state, got 4`, func() {
		ToolCall("web_search", "", always(StepFailed+1), unfolded, ToolCallOptions{})
	})
}

func TestToolResult(t *testing.T) {
	unfolded, changed, copies := ui.NewSignal(false), 0, 0
	body := "deck-v3.html\ndeck-notes.md\nlaunch-plan.pdf\n"
	tt := open(t, func() {
		counted(ToolResult("list_files", body, unfolded, ToolResultOptions{OnCopy: func() { copies++ }}), &changed)
	}, 500, 400)
	shows(t, tt, "3 lines")
	lacks(t, tt, body)
	before := uitest.Baseline()
	click(t, tt, "list_files")
	uitest.Rests(t, tt, "open result")
	if !unfolded.Peek() || changed != 1 {
		t.Errorf("open %v changed %d", unfolded.Peek(), changed)
	}
	shows(t, tt, body)
	click(t, tt, "Copy")
	if tt.Clipboard() != body || copies != 1 {
		t.Errorf("clipboard %q copies %d", tt.Clipboard(), copies)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Pop)
	tt.Advance(2 * time.Second) // the copy mark goes back
	unfolded.Set(false)
	uitest.Rests(t, tt, "closed result")
	lacks(t, tt, body)
	if changed != 1 {
		t.Error("the app's own Set reported a change")
	}
}

func TestPlan(t *testing.T) {
	steps := items(PlanStep{ID: "r", Title: "Read the brief", State: StepDone}, PlanStep{"d", "Draft the deck", "12 slides", StepRunning},
		PlanStep{ID: "t", Title: "Review together"})
	tt := first(t, func() { Plan("Launch plan", steps, PlanOptions{}) }, 500, 400)
	shows(t, tt, "1 of 3 done", "12 slides")
	tt.Advance(2 * time.Second)
	if !tt.Animating() {
		t.Error("the running step does not spin")
	}
	steps.Set([]PlanStep{{ID: "r", Title: "Read the brief", State: StepDone}, {"d", "Draft the deck", "12 slides", StepDone},
		{ID: "t", Title: "Review together", State: StepDone}})
	tt.Frame()
	uitest.Rests(t, tt, "finished plan")
	shows(t, tt, "3 of 3 done")
	panics(t, `agent: Plan "P" step "" needs a title and a known state, got 0`, func() { Plan("P", []PlanStep{{ID: "x"}}, PlanOptions{}) })
}

func TestTaskProgress(t *testing.T) {
	steps, current := []string{"Gather notes", "Outline", "Draft slides", "Polish"}, ui.NewSignal(2)
	tt := first(t, func() { TaskProgress("Launch deck", steps, current.Get, TaskProgressOptions{}) }, 500, 250)
	shows(t, tt, "50%", "Draft slides", "Step 3 of 4")
	current.Set(4)
	tt.Frame()
	uitest.Rests(t, tt, "finished task")
	shows(t, tt, "100%", "Finished", "Step 4 of 4")
	panics(t, `agent: TaskProgress "T" needs a label, steps and a current step`, func() { TaskProgress("T", steps, always(5), TaskProgressOptions{}) })
}
