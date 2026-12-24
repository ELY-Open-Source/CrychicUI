package agent

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func testSource() Source {
	return Source{Title: "Layout in MyGo", Host: "mygo.egoist.dev", URL: "https://mygo.egoist.dev/docs/ui", Snippet: "Rows, columns and grids."}
}

func TestCitation(t *testing.T) {
	opened := 0
	tt := open(t, func() { Citation(2, testSource(), CitationOptions{OnOpen: func() { opened++ }}) }, 400, 200)
	shows(t, tt, "2")
	before := uitest.Baseline()
	click(t, tt, "2 Layout in MyGo")
	if opened != 1 || len(tt.OpenedURLs()) != 1 || tt.OpenedURLs()[0] != testSource().URL {
		t.Errorf("ran %d opened %q", opened, tt.OpenedURLs())
	}
	uitest.Cues(t, before, sound.Open)
	panics(t, "agent: Citation 0 needs a number from 1", func() { Citation(0, testSource(), CitationOptions{}) })
	panics(t, "agent: Citation source needs a title, a host and a URL", func() { Citation(1, Source{Title: "x", Host: "y"}, CitationOptions{}) })
}

func TestSourceCard(t *testing.T) {
	opened := 0
	tt := open(t, func() { SourceCard(1, testSource(), SourceCardOptions{OnOpen: func() { opened++ }}) }, 400, 300)
	shows(t, tt, "mygo.egoist.dev", "M", "Rows, columns and grids.")
	before := uitest.Baseline()
	click(t, tt, "Layout in MyGo")
	if opened != 1 || len(tt.OpenedURLs()) != 1 || tt.OpenedURLs()[0] != testSource().URL {
		t.Errorf("ran %d opened %q", opened, tt.OpenedURLs())
	}
	uitest.Cues(t, before, sound.Tap)
}

func TestModelPicker(t *testing.T) {
	selected, changed := ui.NewSignal("o"), 0
	models := []Model{{"o", "Opus", "Deep reasoning", "Slow", "$$$"}, {ID: "h", Name: "Haiku", Speed: "Fast", Cost: "$"}}
	tt := open(t, func() { counted(ModelPicker("Models", models, selected), &changed) }, 500, 300)
	shows(t, tt, "Deep reasoning", "$$$")
	before := uitest.Baseline()
	click(t, tt, "Haiku")
	click(t, tt, "Haiku")
	if selected.Peek() != "h" || changed != 1 {
		t.Errorf("selected %q changed %d", selected.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Select)
	selected.Set("o")
	tt.Frame()
	if !tt.Checked("Opus") || tt.Checked("Haiku") || changed != 1 {
		t.Errorf("the app's choice shows wrong, changed %d", changed)
	}
	panics(t, `agent: ModelPicker "M" needs a label, models and a choice or -1`, func() { ModelPicker("M", models, ui.NewSignal("z")) })
	panics(t, `agent: ModelPicker "M" models need unique names`, func() {
		ModelPicker("M", []Model{{ID: "a", Name: "A"}, {ID: "b", Name: "A"}}, ui.NewSignal("a"))
	})
}

func TestModelPickerKeepsIdentityOnReorder(t *testing.T) {
	selected := ui.NewSignal("")
	opus, haiku := Model{ID: "o", Name: "Opus"}, Model{ID: "h", Name: "Haiku"}
	models := items(opus, haiku)
	tt := open(t, func() { ModelPicker("Models", models, selected) }, 500, 300)
	swapUnderPress(t, tt, "Opus", func() { models.Set([]Model{haiku, opus}) })
	if selected.Peek() != "o" {
		t.Errorf("selected %q, want Opus", selected.Peek())
	}
}

func TestTokenCount(t *testing.T) {
	used := ui.NewSignal(1200)
	tt := open(t, func() { TokenCount(used.Get, 4000, TokenCountOptions{}) }, 400, 200)
	shows(t, tt, "2800 left")
	used.Set(4500)
	tt.Frame()
	uitest.Rests(t, tt, "over")
	shows(t, tt, "500 over")
	panics(t, "agent: TokenCount needs counts from 0 to 2^53, got 1 of 0", func() { TokenCount(always(1), 0, TokenCountOptions{}) })
	panics(t, "agent: TokenCount needs counts from 0 to 2^53, got 9007199254740993 of 9007199254740992", func() {
		TokenCount(always(exact+1), exact, TokenCountOptions{})
	})
}

func TestContextMeter(t *testing.T) {
	used := ui.NewSignal(90_000)
	tt := open(t, func() { ContextMeter(used.Get, 200_000, ContextMeterOptions{}) }, 400, 200)
	shows(t, tt, "45%", "90k of 200k tokens")
	lacks(t, tt, "Older messages will be summarized")
	used.Set(170_000)
	tt.Frame()
	uitest.Rests(t, tt, "near full")
	shows(t, tt, "85%", "Older messages will be summarized")
	if short(950) != "950" || short(12_400) != "12.4k" || short(1_000_000) != "1M" {
		t.Errorf("short %q %q %q", short(950), short(12_400), short(1_000_000))
	}
	panics(t, "agent: ContextMeter needs 0 ≤ used ≤ limit, got 3 of 2", func() { ContextMeter(always(3), 2, ContextMeterOptions{}) })
}

func TestCostMeter(t *testing.T) {
	amount := ui.NewSignal(20.5)
	tt := open(t, func() { CostMeter(amount, 50, "USD", CostMeterOptions{}) }, 400, 250)
	shows(t, tt, "USD 20.50", "USD 50.00", "41% used", "Budget")
	amount.Set(45)
	uitest.Rests(t, tt, "more spent")
	shows(t, tt, "USD 45.00", "90% used")
	panics(t, "agent: CostMeter needs a finite amount, a budget and a currency, got 1 of 0", func() { CostMeter(1, 0, "USD", CostMeterOptions{}) })
}
