package code

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestCodeBlock(t *testing.T) {
	code := "func main() {\n\tprintln(\"hi\")\n}"
	copies, changed := 0, 0
	tt := open(t, 500, 300, func() {
		CodeBlock("go", code, CodeBlockOptions{OnCopy: func() { copies++ }}).OnChange(func() { changed++ })
	})
	shows(t, tt, "func main() {", "go")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Copy")
	if copies != 1 || changed != 1 || tt.Clipboard() != code {
		t.Errorf("copies %d changed %d clipboard %q", copies, changed, tt.Clipboard())
	}
	uitest.Cues(t, before, sound.Pop)
	rejects(t, "code: CodeBlock needs a language and code", func() { CodeBlock("go", "", CodeBlockOptions{}) })
}

func TestCodeEditor(t *testing.T) {
	buf := editor.NewBuffer("package main\n\n")
	buf.SetLanguage(editor.LanguageFor("main.go"))
	calls := 0
	st := &editor.State{Buffer: buf, OnInput: func(editor.InputEvent) bool { calls++; return false }}
	changed := 0
	tt := open(t, 500, 400, func() { CodeEditor(st, CodeEditorOptions{}).OnChange(func() { changed++ }) })
	shows(t, tt, "Go", "Ln 1, Col 1", "3 lines")
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("x")
	tt.Frame()
	if changed != 1 {
		t.Errorf("typing reported %d changes", changed)
	}
	shows(t, tt, "Ln 1, Col 2")
	uitest.Cues(t, before, sound.Tick)
	if calls == 0 {
		t.Error("the caller's OnInput is lost")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if changed != 1 {
		t.Errorf("navigation reported %d changes", changed-1)
	}

	// The app's own edits show and stay silent.
	recent := uitest.Baseline()
	outside(t, tt, &changed, func() { buf.Edit(editor.Edit{Start: 0, End: 0, Text: "// external\n"}) })
	shows(t, tt, "4 lines")
	uitest.Cues(t, recent)
	rejects(t, "code: CodeEditor needs a state", func() { CodeEditor(nil, CodeEditorOptions{}) })
	rejects(t, "code: CodeEditor sizes must be finite and not negative", func() { CodeEditor(st, CodeEditorOptions{Height: -1}) })
}

func TestCodeEditorCompositionAndMenu(t *testing.T) {
	st := &editor.State{Buffer: editor.NewBuffer("")}
	changed := 0
	tt := open(t, 500, 400, func() { CodeEditor(st, CodeEditorOptions{}).OnChange(func() { changed++ }) })
	tt.Key(0, ui.KeyTab)
	uitest.Baseline()
	tt.Compose("に", 1)
	tt.Frame()
	tt.Type("に")
	tt.Frame()
	if changed == 0 || st.Buffer.String() != "に" {
		t.Fatalf("composition changed %d text %q", changed, st.Buffer.String())
	}
	if recent := sound.Recent(); recent[len(recent)-1] != sound.Tick {
		t.Errorf("composition cues %v", recent)
	}

	changed = 0
	before := uitest.Baseline()
	tt.SetClipboard("menu")
	if err := tt.RightClick("Code editor"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Paste"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if changed != 1 || st.Buffer.String() != "にmenu" {
		t.Errorf("menu paste changed %d text %q", changed, st.Buffer.String())
	}
	uitest.Cues(t, before, sound.Tick)
}

func TestDiffView(t *testing.T) {
	oldBuf, newBuf := editor.NewBuffer("a\nb\nc\n"), editor.NewBuffer("a\nB\nc\n")
	oldBuf.SetLanguage(editor.LanguageFor("main.go"))
	newBuf.SetLanguage(editor.LanguageFor("main.go"))
	st := &editor.DiffState{Old: oldBuf, New: newBuf}
	split, changed := ui.NewSignal(true), 0
	tt := open(t, 600, 400, func() { DiffView(st, split, DiffViewOptions{}).OnChange(func() { changed++ }) })
	shows(t, tt, "+1", "−1")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Unified")
	if split.Peek() || st.Layout != editor.DiffUnified || changed != 1 {
		t.Fatalf("split %v layout %v changed %d", split.Peek(), st.Layout, changed)
	}
	uitest.Click(t, tt, "Split")
	if !split.Peek() || st.Layout != editor.DiffSplit || changed != 2 {
		t.Errorf("split %v layout %v changed %d", split.Peek(), st.Layout, changed)
	}
	uitest.Cues(t, before, sound.Select, sound.Select)
	uitest.Rests(t, tt, "diff")
	outside(t, tt, &changed, func() { split.Set(false) })
	rejects(t, "code: DiffView needs a state and a layout flag", func() { DiffView(st, nil, DiffViewOptions{}) })
}

func TestTerminal(t *testing.T) {
	lines := ui.NewSignalFunc([]string{"building…", "done in 1.2s"}, slices.Equal[[]string])
	tt := uitest.Open(t, uitest.Padded(func() { Terminal("Shell", lines, TerminalOptions{}) }), 500, 300)
	tt.Frame()
	if !moves(tt, 650*time.Millisecond) {
		t.Error("caret does not blink")
	}
	shows(t, tt, "done in 1.2s", "$")
	lines.Set(append(slices.Clone(lines.Peek()), "test ok"))
	tt.Frame()
	shows(t, tt, "test ok")
	rejects(t, "code: Terminal needs a label", func() { Terminal[[]string]("", nil, TerminalOptions{}) })
}

func TestCommandLine(t *testing.T) {
	history := ui.NewSignalFunc([]Command{{Text: "ls", Output: "deck.md"}}, slices.Equal[[]Command])
	draft := ui.NewSignal("")
	var ran []string
	changed := 0
	tt := open(t, 500, 400, func() {
		CommandLine("Shell", history, draft, func(s string) { ran = append(ran, s) }, CommandLineOptions{}).OnChange(func() { changed++ })
	})
	shows(t, tt, "deck.md", "ls", "Shell")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Run a command")
	tt.Type("pwd")
	tt.Frame()
	if changed != 1 {
		t.Fatalf("typing reported %d changes", changed)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !slices.Equal(ran, []string{"pwd"}) || draft.Peek() != "" || changed != 2 {
		t.Fatalf("ran %q draft %q changed %d", ran, draft.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Send)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if draft.Peek() != "ls" || changed != 3 {
		t.Errorf("draft %q changed %d after Up", draft.Peek(), changed)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if draft.Peek() != "" {
		t.Errorf("draft %q after Down", draft.Peek())
	}
	history.Set(nil)
	tt.Frame()
	uitest.Click(t, tt, "Run a command")
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	uitest.Cues(t, before, sound.Send, sound.Tick, sound.Tick)
	uitest.Rests(t, tt, "prompt")
	outside(t, tt, &changed, func() { draft.Set("make") })
	uitest.Click(t, tt, "Run")
	if !slices.Equal(ran, []string{"pwd", "make"}) || draft.Peek() != "" {
		t.Errorf("ran %q draft %q after Run", ran, draft.Peek())
	}
	rejects(t, `code: CommandLine "x" needs a label, a draft and a run func`, func() {
		CommandLine("x", []Command(nil), draft, nil, CommandLineOptions{})
	})
}

func TestCodeTabs(t *testing.T) {
	files := []CodeFile{
		{ID: "a", Name: "main.go", Lang: "go", Code: "package main"},
		{ID: "b", Name: "util.go", Lang: "go", Code: "package util"},
	}
	current, changed := ui.NewSignal("a"), 0
	tt := open(t, 500, 300, func() { CodeTabs(files, current).OnChange(func() { changed++ }) })
	shows(t, tt, "package main")
	before := uitest.Baseline()
	uitest.Click(t, tt, "util.go")
	if current.Peek() != "b" || changed != 1 {
		t.Fatalf("current %q changed %d", current.Peek(), changed)
	}
	shows(t, tt, "package util")
	uitest.Cues(t, before, sound.Select)
	uitest.Rests(t, tt, "tabs")
	outside(t, tt, &changed, func() { current.Set("a") })
	rejects(t, "code: CodeTabs requires non-empty files and a current tab signal", func() { CodeTabs(files, ui.NewSignal("z")) })
}

func TestFileHeader(t *testing.T) {
	copies := 0
	tt := open(t, 500, 200, func() { FileHeader("cmd/gallery/main.go", "Go", FileHeaderOptions{OnCopy: func() { copies++ }}) })
	before := uitest.Baseline()
	uitest.Click(t, tt, "Copy path")
	if copies != 1 || tt.Clipboard() != "cmd/gallery/main.go" {
		t.Errorf("copies %d clipboard %q", copies, tt.Clipboard())
	}
	uitest.Cues(t, before, sound.Pop)
	rejects(t, "code: FileHeader needs a file path", func() { FileHeader("", "Go", FileHeaderOptions{}) })
}

func TestSnippet(t *testing.T) {
	code := ui.NewSignal("http.ListenAndServe(\":8080\", nil)")
	copies := 0
	tt := open(t, 500, 300, func() { Snippet("Serve the gallery", "go", code, SnippetOptions{OnCopy: func() { copies++ }}) })
	before := uitest.Baseline()
	uitest.Click(t, tt, "Copy")
	if copies != 1 || tt.Clipboard() != code.Peek() {
		t.Errorf("copies %d clipboard %q", copies, tt.Clipboard())
	}
	uitest.Cues(t, before, sound.Pop)
	code.Set("log.Print(1)")
	tt.Advance(2 * time.Second)
	uitest.Rests(t, tt, "snippet")
	shows(t, tt, "log.Print(1)")
	rejects(t, "code: Snippet needs a title and code", func() { Snippet("", "go", "x", SnippetOptions{}) })
}
