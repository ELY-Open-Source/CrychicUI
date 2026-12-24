package code

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestSymbolSearch(t *testing.T) {
	symbols := []Symbol{{"a", SymFunc, "runServer", 12}, {"b", SymType, "Server", 30}, {"c", SymVar, "port", 5}}
	query, chosen := ui.NewSignal(""), ui.NewSignal("")
	changed := 0
	tt := open(t, 500, 400, func() {
		root, _ := SymbolSearch("Symbols", symbols, query, chosen, SymbolSearchOptions{})
		root.OnChange(func() { changed++ })
	})
	tt.Key(0, ui.KeyTab)
	tt.Type("serv")
	uitest.Rests(t, tt, "symbols")
	hides(t, tt, "port")
	uitest.Find(t, tt, "runServer")
	uitest.Find(t, tt, "Server")
	shows(t, tt, "2 of 3")
	if changed == 0 {
		t.Error("typing is not reported")
	}
	was := changed
	before := uitest.Baseline()
	uitest.Click(t, tt, "runServer")
	if chosen.Peek() != "a" || changed != was+1 {
		t.Fatalf("chosen %q changed %d", chosen.Peek(), changed-was)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Rests(t, tt, "symbols")
	outside(t, tt, &changed, func() { query.Set("zzz") })
	shows(t, tt, "No symbols match")
	const bad = `code: SymbolSearch "x" needs symbols, a query and a choice or -1`
	rejects(t, bad, func() { SymbolSearch("x", symbols, nil, chosen, SymbolSearchOptions{}) })
	rejects(t, bad, func() { SymbolSearch("x", symbols, query, ui.NewSignal("z"), SymbolSearchOptions{}) })

	many := make([]Symbol, 13)
	for i := range many {
		many[i] = Symbol{ID: string(rune('a' + i)), Kind: SymFunc, Name: "foo", Line: i + 1}
	}
	many[2].Name = "foo1"
	collide := open(t, 500, 500, func() { SymbolSearch("Symbols", many, ui.NewSignal(""), ui.NewSignal(""), SymbolSearchOptions{}) })
	shows(t, collide, "foo1")
}

func TestBranchPicker(t *testing.T) {
	branches := []Branch{{ID: "a", Name: "main"}, {ID: "b", Name: "dev", Ahead: 2}, {ID: "c", Name: "feature/review", Behind: 5}}
	current, query := ui.NewSignal("a"), ui.NewSignal("")
	changed := 0
	tt := open(t, 500, 300, func() {
		root, _ := BranchPicker("Branches", branches, current, query, BranchPickerOptions{})
		root.OnChange(func() { changed++ })
	})
	tt.Key(0, ui.KeyTab)
	tt.Type("feat")
	uitest.Rests(t, tt, "branches")
	hides(t, tt, "main")
	uitest.Find(t, tt, "feature/review")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	uitest.Rests(t, tt, "branches")
	was := changed
	before := uitest.Baseline()
	uitest.Click(t, tt, "dev")
	if current.Peek() != "b" || changed != was+1 {
		t.Fatalf("current %q changed %d", current.Peek(), changed-was)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Rests(t, tt, "branches")
	outside(t, tt, &changed, func() { current.Set("c") })
	rejects(t, `code: BranchPicker "x" needs branches and bound values`, func() {
		BranchPicker("x", branches, ui.NewSignal("z"), query, BranchPickerOptions{})
	})
}

func TestKeyTable(t *testing.T) {
	groups := []KeyGroup{{Name: "Editor", Shortcuts: []Shortcut{{"Ctrl+S", "Save the file"}, {"Ctrl+Shift+P", "Open the palette"}}}}
	tt := uitest.Open(t, uitest.Padded(func() { KeyTable("Shortcuts", groups) }), 500, 300)
	tt.Frame()
	uitest.Settles(t, tt, "keys")
	shows(t, tt, "Ctrl", "Shift", "Save the file")
	rejects(t, `code: KeyTable "x" needs keys and an action in every shortcut`, func() {
		KeyTable("x", []KeyGroup{{"g", []Shortcut{{"", "a"}}}})
	})
}

func TestConsole(t *testing.T) {
	entries := []LogEntry{{Level: LevelLog, Text: "server started"}, {Level: LevelWarn, Text: "slow query", Source: "db.go:88"},
		{Level: LevelError, Text: "write failed"}}
	filter, changed := ui.NewSignal(7), 0
	tt := open(t, 500, 300, func() { Console("Console", entries, filter, ConsoleOptions{}).OnChange(func() { changed++ }) })
	shows(t, tt, "server started")
	uitest.Find(t, tt, "Error 1")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Log 1")
	if filter.Peek() != 6 || changed != 1 {
		t.Fatalf("filter %d changed %d", filter.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Toggle)
	uitest.Rests(t, tt, "console")
	hides(t, tt, "server started")
	shows(t, tt, "db.go:88")
	outside(t, tt, &changed, func() { filter.Set(0) })
	shows(t, tt, "No messages")
	rejects(t, `code: Console "x" needs a known level and text in every entry`, func() {
		Console("x", []LogEntry{{Level: logLevelCount, Text: "y"}}, filter, ConsoleOptions{})
	})
	rejects(t, `code: Console "x" needs a label and a filter from 0 to 7`, func() { Console("x", entries, ui.NewSignal(8), ConsoleOptions{}) })
}

func TestEnv(t *testing.T) {
	vars := []EnvVar{{"API_KEY", "secret-one"}, {"REGION", "us-east"}}
	shown, changed := ui.NewSignal(false), 0
	tt := open(t, 500, 300, func() { Env("Env", vars, shown, EnvOptions{}).OnChange(func() { changed++ }) })
	hides(t, tt, "secret-one")
	shows(t, tt, "API_KEY")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Show values")
	if !shown.Peek() || changed != 1 {
		t.Fatalf("shown %v changed %d", shown.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Toggle)
	shows(t, tt, "secret-one")
	uitest.Rests(t, tt, "env")
	outside(t, tt, &changed, func() { shown.Set(false) })
	rejects(t, `code: Env "x" needs a unique key in every variable`, func() { Env("x", []EnvVar{{"", "v"}}, shown, EnvOptions{}) })
}

func TestEnvMaskKeepsLengthSecret(t *testing.T) {
	vars := []EnvVar{{"A", "x"}, {"B", "a much longer secret value"}}
	tt := open(t, 500, 300, func() { Env("Env", vars, ui.NewSignal(false), EnvOptions{}) })
	hides(t, tt, "a much longer secret value", "x")
	shows(t, tt, "••••••••")
}

func TestPlayground(t *testing.T) {
	buf := editor.NewBuffer("println(\"hi\")\n")
	buf.SetLanguage(editor.LanguageFor("main.go"))
	st := &editor.State{Buffer: buf}
	output := ui.NewSignal("")
	var ran []string
	changed := 0
	tt := open(t, 500, 500, func() {
		Playground("Playground", st, output, func(code string) {
			ran = append(ran, code)
			output.Set("hi")
		}, PlaygroundOptions{}).OnChange(func() { changed++ })
	})
	before := uitest.Baseline()
	uitest.Click(t, tt, "Code editor")
	tt.Type("x")
	tt.Frame()
	if changed != 1 {
		t.Fatalf("edits reported %d changes", changed)
	}
	uitest.Cues(t, before, sound.Tick)
	before = uitest.Baseline()
	outside(t, tt, &changed, func() { buf.Edit(editor.Edit{Start: 0, End: 0, Text: "// external"}) })
	r := uitest.Find(t, tt, "Playground")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + 20})
	tt.Frame()
	outside(t, tt, &changed, func() { buf.Edit(editor.Edit{Start: 0, End: 0, Text: "y"}) })
	uitest.Cues(t, before)
	before = uitest.Baseline()
	src := buf.String()
	uitest.Click(t, tt, "Run")
	if !slices.Equal(ran, []string{src}) || changed != 2 {
		t.Fatalf("ran %q changed %d", ran, changed)
	}
	uitest.Cues(t, before, sound.Tap)
	shows(t, tt, "hi")
	rejects(t, `code: Playground "Playground" needs an editor, output and run callback`, func() {
		Playground("Playground", st, output, nil, PlaygroundOptions{})
	})
}

func TestPlaygroundOutputStaysInItsPane(t *testing.T) {
	const output = "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12"
	st := &editor.State{Buffer: editor.NewBuffer("x")}
	tt := open(t, 500, 300, func() {
		Playground("Playground", st, ui.NewSignal(output), func(string) {}, PlaygroundOptions{Height: 100, OutputHeight: 60})
		ui.Text("after")
	})
	after, play := uitest.Find(t, tt, "after"), uitest.Find(t, tt, "Playground")
	if play.Y+play.H > after.Y || play.H > 240 {
		t.Errorf("output overflows: playground at %v, after at %v", play, after)
	}
}
