package agent

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestAgentAvatar(t *testing.T) {
	working := ui.NewSignal(true)
	tt := first(t, func() { AgentAvatar("Planner Bot", nil, working) }, 300, 200)
	if !tt.HasExactText("PB") || !moves(tt, 300*time.Millisecond) {
		t.Errorf("working avatar %q does not spin", tt.Texts())
	}
	working.Set(false)
	tt.Frame()
	uitest.Rests(t, tt, "idle avatar")
	working.Set(true)
	tt.Advance(time.Second)
	if !moves(tt, 300*time.Millisecond) {
		t.Error("avatar at work again does not spin")
	}
	panics(t, `agent: AgentAvatar "" needs a name`, func() { AgentAvatar("", nil, false) })
}

func TestVoiceOrb(t *testing.T) {
	level := ui.NewSignal(0.2)
	var accent s.Color
	tt := uitest.Open(t, uitest.Padded(func() {
		c := ui.Current()
		ui.Effect(func() { accent = c.Theme().Accent })
		VoiceOrb(level, VoiceOrbOptions{})
	}), 300, 300)
	tt.Advance(time.Second)
	quiet := inked(tt, accent)
	level.Set(1)
	tt.Advance(time.Second)
	if loud := inked(tt, accent); quiet == 0 || loud <= quiet*3/2 {
		t.Errorf("core did not grow: %d then %d pixels", quiet, loud)
	}
	if !moves(tt, 300*time.Millisecond) {
		t.Error("orb does not breathe")
	}
	panics(t, "agent: VoiceOrb needs a level from 0 to 1, got 1.5", func() { VoiceOrb(1.5, VoiceOrbOptions{}) })
}

func TestMemories(t *testing.T) {
	facts, changed := items(Memory{"a", "Prefers metric units", "Saved 2 days ago"}, Memory{ID: "b", Fact: "Works in Lisbon"}), 0
	tt := open(t, func() { counted(Memories("Memory", facts, MemoriesOptions{}), &changed) }, 500, 400)
	shows(t, tt, "2 remembered", "Saved 2 days ago")
	before := uitest.Baseline()
	click(t, tt, "Forget Prefers metric units")
	if now := facts.Peek(); len(now) != 1 || now[0].Fact != "Works in Lisbon" || changed != 1 {
		t.Fatalf("facts %v changed %d", now, changed)
	}
	click(t, tt, "Forget Works in Lisbon")
	uitest.Rests(t, tt, "empty memories")
	shows(t, tt, "Nothing remembered yet")
	uitest.Cues(t, before, sound.Delete, sound.Delete)
	facts.Set([]Memory{{ID: "c", Fact: "Likes tea"}})
	uitest.Rests(t, tt, "a new memory")
	shows(t, tt, "Likes tea", "1 remembered")
	lacks(t, tt, "Nothing remembered yet")
	if changed != 2 {
		t.Errorf("changed %d, want only the user's 2", changed)
	}
	panics(t, `agent: Memories "M" facts must be unique and not empty`, func() {
		Memories("M", items(Memory{ID: "a", Fact: "a"}, Memory{ID: "b", Fact: "a"}), MemoriesOptions{})
	})
}

func TestAgentStatus(t *testing.T) {
	state := ui.NewSignal(Working)
	tt := first(t, func() { AgentStatus(state.Get, AgentStatusOptions{}) }, 300, 200)
	if !tt.HasExactText("Working") || !moves(tt, 300*time.Millisecond) {
		t.Errorf("working status %q does not pulse", tt.Texts())
	}
	state.Set(Blocked)
	tt.Frame()
	uitest.Rests(t, tt, "blocked status")
	shows(t, tt, "Blocked")
	panics(t, "agent: AgentStatus state 4 unknown", func() { AgentStatus(always(runStateCount), AgentStatusOptions{}) })
}

func TestRunTimeline(t *testing.T) {
	steps := items(RunStep{"a", "Plan", 2 * time.Second, StepDone}, RunStep{"b", "Search", 9 * time.Second, StepDone},
		RunStep{"c", "Write", 4 * time.Second, StepRunning})
	tt := first(t, func() { RunTimeline("Run", steps, RunTimelineOptions{}) }, 500, 300)
	shows(t, tt, "3 steps · 0:15", "0:09")
	if !moves(tt, 200*time.Millisecond) {
		t.Error("bars do not grow")
	}
	steps.Set([]RunStep{{"a", "Plan", 2 * time.Second, StepDone}, {"c", "Write", 5 * time.Second, StepDone}})
	uitest.Rests(t, tt, "finished run")
	shows(t, tt, "2 steps · 0:07", "0:05")
	lacks(t, tt, "Search")
	panics(t, `agent: RunTimeline "R" needs a positive total`, func() { RunTimeline("R", []RunStep{{ID: "x", Name: "x"}}, RunTimelineOptions{}) })
}

func TestAgentBoard(t *testing.T) {
	agents := items(BoardAgent{"p", "Planner", "Outline", Working}, BoardAgent{ID: "w", Name: "Writer", Status: Idle})
	tt := uitest.Open(t, uitest.Padded(func() { AgentBoard("Team", agents, AgentBoardOptions{}) }), 900, 400)
	tt.Advance(time.Second)
	working := uitest.Find(t, tt, "Planner")
	agents.Set([]BoardAgent{{"p", "Planner", "Outline", Done}, {ID: "w", Name: "Writer", Status: Idle}})
	tt.Frame()
	tt.Advance(time.Second)
	if done := uitest.Find(t, tt, "Planner"); done.X <= working.X {
		t.Errorf("card stayed in its column: %v then %v", working, done)
	}
	shows(t, tt, "None", "Outline")
	panics(t, `agent: AgentBoard "T" needs unique named agents in known states`, func() {
		AgentBoard("T", []BoardAgent{{ID: "a", Name: "a"}, {ID: "b", Name: "a"}}, AgentBoardOptions{})
	})
}

func TestContextFiles(t *testing.T) {
	files, changed := items(ContextFile{"a", "brief.pdf", 248_000}, ContextFile{"b", "main.go", 1200}), 0
	tt := open(t, func() { counted(ContextFiles("Files", files, ContextFilesOptions{}), &changed) }, 500, 200)
	before := uitest.Baseline()
	click(t, tt, "Remove brief.pdf")
	if now := files.Peek(); len(now) != 1 || now[0].Name != "main.go" || changed != 1 {
		t.Errorf("files %v changed %d", now, changed)
	}
	uitest.Cues(t, before, sound.Delete)
	files.Set([]ContextFile{{"c", "data.csv", 10}})
	uitest.Rests(t, tt, "another file")
	shows(t, tt, "data.csv")
	lacks(t, tt, "main.go")
	if changed != 1 {
		t.Errorf("changed %d by the app's own Set", changed)
	}
	if fileGlyph("a.go") != "file-code" || fileGlyph("a.PNG") != "file-image" || fileGlyph("a.md") != "file-text" {
		t.Error("file glyphs")
	}
}

func TestSlashCommands(t *testing.T) {
	cmds := []Command{{"d", "/deploy", "Ship to production", "rocket"}, {ID: "r", Name: "/review", Icon: "eye"}}
	picked, query, changed := ui.NewSignal(""), ui.NewSignal("/de"), 0
	tt := open(t, func() { counted(SlashCommands("Commands", cmds, query, picked, SlashCommandsOptions{}), &changed) }, 500, 300)
	shows(t, tt, "Ship to production")
	lacks(t, tt, "/review")
	before := uitest.Baseline()
	click(t, tt, "/deploy")
	if picked.Peek() != "d" || changed != 1 || !tt.Checked("/deploy") {
		t.Errorf("picked %q changed %d", picked.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Select)
	query.Set("/zz")
	tt.Frame()
	shows(t, tt, "No matching commands")
	query.Set("/")
	picked.Set("r")
	tt.Frame()
	if !tt.Checked("/review") || tt.Checked("/deploy") || changed != 1 {
		t.Errorf("the app's pick shows wrong, changed %d", changed)
	}
}

func TestSystemPrompt(t *testing.T) {
	text, changed := ui.NewSignal("Be brief."), 0
	tt := open(t, func() { counted(SystemPrompt("System prompt", text, SystemPromptOptions{}), &changed) }, 500, 300)
	shows(t, tt, "≈ 3 tokens")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	before := uitest.Baseline()
	tt.Type(" Cite sources.")
	tt.Frame()
	if text.Peek() != "Be brief. Cite sources." || changed == 0 {
		t.Errorf("text %q changed %d", text.Peek(), changed)
	}
	shows(t, tt, "≈ 6 tokens")
	want := make([]sound.Cue, changed)
	for i := range want {
		want[i] = sound.Tick
	}
	uitest.Cues(t, before, want...)
	edits := changed
	text.Set("Hi")
	tt.Frame()
	shows(t, tt, "≈ 1 tokens")
	if changed != edits {
		t.Error("the app's own Set reported a change")
	}
}

func TestTemperature(t *testing.T) {
	value, changed := ui.NewSignal(0.5), 0
	tt := open(t, func() { counted(Temperature(value, TemperatureOptions{}), &changed) }, 500, 200)
	shows(t, tt, "Balanced", "0.50")
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if value.Peek() != 1 || changed != 1 {
		t.Fatalf("value %v changed %d texts %q", value.Peek(), changed, tt.Texts())
	}
	shows(t, tt, "1.00")
	uitest.Rests(t, tt, "creative")
	lacks(t, tt, "Balanced")
	uitest.Cues(t, before, sound.Tick)
	value.Set(0.5)
	uitest.Rests(t, tt, "balanced again")
	shows(t, tt, "Balanced", "0.50")
	uitest.Cues(t, before, sound.Tick)
	if changed != 1 {
		t.Error("the app's own Set reported a change")
	}
	panics(t, "agent: Temperature needs a value from 0 to 1", func() { Temperature(ui.NewSignal(1.5), TemperatureOptions{}) })
}

func TestTemperatureTicksOnceADrag(t *testing.T) {
	value := ui.NewSignal(0.5)
	tt := open(t, func() { Temperature(value, TemperatureOptions{}) }, 500, 200)
	a, ok := tt.AccessByRole(ui.RoleSlider, "Temperature")
	if !ok {
		t.Fatal("no slider")
	}
	at := a.Bounds.Center()
	before := uitest.Baseline()
	tt.PressButton(at, 0, 1)
	for range 5 {
		at.X += 20
		tt.MoveTo(at)
		tt.Frame()
	}
	uitest.Cues(t, before)
	tt.ReleaseButton(at, 0)
	tt.Frame()
	uitest.Cues(t, before, sound.Tick)
	if value.Peek() <= 0.6 {
		t.Errorf("value %v", value.Peek())
	}
}
