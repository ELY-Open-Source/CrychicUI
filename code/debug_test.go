package code

import (
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestLineHighlight(t *testing.T) {
	tt := uitest.Open(t, uitest.Padded(func() { LineHighlight("go", "one\ntwo\nthree", []int{2}) }), 500, 300)
	tt.Frame()
	if !tt.Animating() {
		t.Error("marked line does not pulse")
	}
	r := uitest.Find(t, tt, "two")
	other := uitest.Find(t, tt, "one")
	px := func(r ui.Rect) color.RGBA { return tt.Image().RGBAAt(int(r.X+r.W-8), int(r.Y+r.H/2)) }
	pulsing := px(r)
	uitest.Rests(t, tt, "lines")
	if px(r) == pulsing {
		t.Error("the pulse never fades")
	}
	if px(r) == px(other) {
		t.Error("the marked line loses its tint after the pulse")
	}
	rejects(t, "code: LineHighlight marks must be unique lines from 1 to 1", func() { LineHighlight("go", "one", []int{2}) })
	rejects(t, "code: LineHighlight marks must be unique lines from 1 to 2", func() { LineHighlight("go", "one\ntwo", []int{1, 1}) })
}

func TestCodeKeepsIndentation(t *testing.T) {
	tt := open(t, 500, 300, func() { LineHighlight("go", "func f() {\n\treturn\n}", nil) })
	shows(t, tt, "    return")
}

func TestAnnotated(t *testing.T) {
	notes := []Note{{Line: 2, Text: "This runs first."}, {Line: 3, Text: "Then this."}}
	tt := open(t, 500, 400, func() { Annotated("go", "one\ntwo\nthree", notes) })
	code, note := uitest.Find(t, tt, "two"), uitest.Find(t, tt, "This runs first.")
	if note.X < code.X+code.W || note.Y > code.Y+code.H || note.Y+note.H < code.Y {
		t.Errorf("note not beside its line: note %v line %v", note, code)
	}
	rejects(t, "code: Annotated notes must be ascending lines from 1 to 2 with text", func() {
		Annotated("go", "one\ntwo", []Note{{Line: 2, Text: "a"}, {Line: 1, Text: "b"}})
	})
	rejects(t, "code: Annotated notes must be ascending lines from 1 to 1 with text", func() { Annotated("go", "one", []Note{{Line: 1}}) })
}

func TestStackTrace(t *testing.T) {
	list := []StackFrame{
		{ID: "a", Func: "main.(*Server).handle", File: "server.go", Line: 42, App: true},
		{ID: "b", Func: "net/http.HandlerFunc.ServeHTTP", File: "server.go", Line: 2136},
		{ID: "c", Func: "net/http.(*conn).serve", File: "server.go", Line: 2009},
	}
	unfolded, changed := ui.NewSignal(false), 0
	tt := open(t, 500, 400, func() {
		StackTrace("panic: nil map", list, unfolded, StackTraceOptions{}).OnChange(func() { changed++ })
	})
	shows(t, tt, "panic: nil map", "(*Server).handle", "Show 2 library frames")
	hides(t, tt, "(*conn).serve")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Show 2 library frames")
	if !unfolded.Peek() || changed != 1 {
		t.Fatalf("open %v changed %d", unfolded.Peek(), changed)
	}
	shows(t, tt, "(*conn).serve", "Hide library frames")
	uitest.Cues(t, before, sound.Toggle)
	uitest.Click(t, tt, "Hide library frames")
	uitest.Rests(t, tt, "trace")
	if unfolded.Peek() {
		t.Error("still open")
	}
	hides(t, tt, "(*conn).serve")
	outside(t, tt, &changed, func() { unfolded.Set(true) })

	lib := []StackFrame{{ID: "a", Func: "runtime.goexit", File: "asm.s", Line: 1}, {ID: "b", Func: "runtime.main", File: "proc.go", Line: 9}}
	only := open(t, 500, 300, func() { StackTrace("fatal", lib, ui.NewSignal(false), StackTraceOptions{}) })
	shows(t, only, "goexit", "Show 1 library frames")
	hides(t, only, "proc.go:9")
	rejects(t, "code: StackTrace frames need a function, a file and a line", func() {
		StackTrace("x", []StackFrame{{Func: "f"}}, ui.NewSignal(false), StackTraceOptions{})
	})
	rejects(t, `code: StackTrace "x" needs a message, frames and open`, func() { StackTrace("x", lib, nil, StackTraceOptions{}) })
}

func TestSplitFunc(t *testing.T) {
	for in, want := range map[string][2]string{
		"net/http.(*conn).serve": {"net/http.", "(*conn).serve"},
		"main.main":              {"main.", "main"},
		"goexit":                 {"", "goexit"},
	} {
		if pkg, name := splitFunc(in); pkg != want[0] || name != want[1] {
			t.Errorf("%q split %q %q", in, pkg, name)
		}
	}
}

func TestErrorOverlay(t *testing.T) {
	shown, changed := ui.NewSignal(true), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		ErrorOverlay("Build failed", "main.go:12:5: undefined: deck\n\tdeck.Ship()", shown, ErrorOverlayOptions{}, func() {
			ui.Text("editor content")
		}).OnChange(func() { changed++ })
	}), 500, 300)
	tt.Frame()
	if !tt.Animating() {
		t.Error("panel does not slide down")
	}
	uitest.Rests(t, tt, "overlay")
	shows(t, tt, "Build failed", "editor content", "    deck.Ship()")
	panel, detail := uitest.Find(t, tt, "Build failed"), uitest.Find(t, tt, "    deck.Ship()")
	if detail.Y+detail.H > 300 || detail.Y < panel.Y {
		t.Errorf("detail outside the box: %v", detail)
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Close")
	if shown.Peek() || changed != 1 {
		t.Fatalf("open %v changed %d", shown.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Close)
	uitest.Rests(t, tt, "closed overlay")
	hides(t, tt, "Build failed")
	outside(t, tt, &changed, func() { shown.Set(true) })
	shows(t, tt, "Build failed")
	rejects(t, `code: ErrorOverlay "x" needs a title, open and content`, func() { ErrorOverlay("x", "", shown, ErrorOverlayOptions{}, nil) })
}

func TestGutter(t *testing.T) {
	breakpoints := ui.NewSignalFunc([]int{}, slices.Equal[[]int])
	changed := 0
	tt := open(t, 400, 300, func() {
		Gutter("go", "a := 1\nb := 2\nc := a + b\nprint(c)\nreturn", breakpoints, GutterOptions{}).OnChange(func() { changed++ })
	})
	shows(t, tt, "c := a + b")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Breakpoint on line 2")
	if got := breakpoints.Peek(); !slices.Equal(got, []int{2}) || changed != 1 {
		t.Fatalf("breakpoints %v changed %d", got, changed)
	}
	uitest.Click(t, tt, "Breakpoint on line 2")
	if got := breakpoints.Peek(); len(got) != 0 || changed != 2 {
		t.Errorf("breakpoints %v changed %d", got, changed)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle)
	uitest.Rests(t, tt, "gutter")
	outside(t, tt, &changed, func() { breakpoints.Set([]int{4}) })
	uitest.Panics(t, "code: Gutter breakpoints must be lines from 1 to 5", func() {
		breakpoints.Set([]int{9})
		tt.Frame()
	})
	rejects(t, "code: Gutter needs code and breakpoints", func() { Gutter("go", "", breakpoints, GutterOptions{}) })
	rejects(t, "code: Gutter breakpoints must be lines from 1 to 2", func() {
		Gutter("go", "a\nb", ui.NewSignalFunc([]int{9}, slices.Equal[[]int]), GutterOptions{})
	})
}

func TestDebugBar(t *testing.T) {
	running := ui.NewSignal(false)
	var heard []string
	on := func(name string) func() { return func() { heard = append(heard, name) } }
	changed := 0
	tt := open(t, 500, 200, func() {
		DebugBar(running.Get, DebugBarOptions{OnContinue: on("continue"), OnOver: on("over"), OnInto: on("into"), OnOut: on("out"),
			OnStop: on("stop")}).OnChange(func() { changed++ })
	})
	shows(t, tt, "Paused")
	before := uitest.Baseline()
	for _, name := range []string{"Continue", "Step over", "Step in", "Step out", "Stop"} {
		uitest.Click(t, tt, name)
	}
	if want := []string{"continue", "over", "into", "out", "stop"}; !slices.Equal(heard, want) || changed != 5 {
		t.Fatalf("heard %v changed %d", heard, changed)
	}
	uitest.Cues(t, before, sound.Tap, sound.Tap, sound.Tap, sound.Tap, sound.Tap)
	running.Set(true)
	tt.Frame()
	if !tt.HasText("Running") || !moves(tt, 600*time.Millisecond) {
		t.Errorf("running pill still: %q", tt.Texts())
	}
	again := uitest.Baseline()
	for _, name := range []string{"Continue", "Step over", "Step in", "Step out"} {
		uitest.Click(t, tt, name)
	}
	if len(heard) != 5 {
		t.Errorf("an action that is off fired: %v", heard)
	}
	uitest.Click(t, tt, "Stop")
	if len(heard) != 6 || changed != 6 {
		t.Errorf("heard %v changed %d", heard, changed)
	}
	uitest.Cues(t, again, sound.Tap)
}

func TestVariables(t *testing.T) {
	vars := []Variable{
		{Name: "cfg", Type: "Config", Value: "{…}", Children: []Variable{{Name: "port", Type: "int", Value: "8080"}}},
		{Name: "ready", Type: "bool", Value: "true"},
	}
	changed := 0
	tt := open(t, 500, 300, func() { Variables("Locals", vars).OnChange(func() { changed++ }) })
	shows(t, tt, "Locals", "port", "8080", "ready")
	before := uitest.Baseline()
	uitest.Click(t, tt, "cfg")
	uitest.Rests(t, tt, "variables")
	if changed != 1 {
		t.Fatalf("changed %d", changed)
	}
	hides(t, tt, "port")
	uitest.Cues(t, before, sound.Toggle)
	uitest.Click(t, tt, "cfg")
	shows(t, tt, "port")
	rejects(t, `code: Variables "x" variables need unique names`, func() { Variables("x", []Variable{{Name: ""}}) })
	rejects(t, `code: Variables "x" variables need unique names`, func() { Variables("x", []Variable{{Name: "a"}, {Name: "a"}}) })
}

func TestValueInk(t *testing.T) {
	for v, want := range map[string]s.Color{`"hi"`: s.Palette.Success, "true": s.Palette.Warning, "nil": s.Palette.Warning,
		"-3.5": s.Palette.Accent, "Config{}": s.Palette.Text} {
		if got := valueInk(v); got != want {
			t.Errorf("%q ink %v, want %v", v, got, want)
		}
	}
}

func TestWatches(t *testing.T) {
	watches := ui.NewSignalFunc([]Watch{{Expr: "len(deck)", Value: "12"}}, slices.Equal[[]Watch])
	changed := 0
	tt := open(t, 500, 400, func() { Watches("Watch", watches, WatchesOptions{}).OnChange(func() { changed++ }) })
	before := uitest.Baseline()
	enter := func() {
		uitest.Click(t, tt, "Watch an expression")
		tt.Type("x + 1")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
	}
	enter()
	if got := watches.Peek(); len(got) != 2 || got[1].Expr != "x + 1" || changed != 1 {
		t.Fatalf("watches %v changed %d", got, changed)
	}
	shows(t, tt, "x + 1", "not available")
	uitest.Cues(t, before, sound.Pop)
	enter()
	if got := watches.Peek(); len(got) != 2 {
		t.Errorf("duplicate added: %v", got)
	}
	uitest.Cues(t, before, sound.Pop)
	uitest.Click(t, tt, "Remove len(deck)")
	uitest.Rests(t, tt, "watches")
	uitest.Click(t, tt, "Remove x + 1")
	uitest.Rests(t, tt, "watches")
	if got := watches.Peek(); len(got) != 0 {
		t.Errorf("watches %v", got)
	}
	shows(t, tt, "No expressions watched")
	uitest.Cues(t, before, sound.Pop, sound.Pop, sound.Pop)
	outside(t, tt, &changed, func() { watches.Set([]Watch{{Expr: "n", Value: "3"}}) })
	shows(t, tt, "3")
	rejects(t, `code: Watches "x" watches need unique expressions`, func() {
		Watches("x", ui.NewSignalFunc([]Watch{{Expr: ""}}, slices.Equal[[]Watch]), WatchesOptions{})
	})
}

func TestCallStack(t *testing.T) {
	list := []StackFrame{
		{ID: "a", Func: "main.(*Server).handle", File: "server.go", Line: 42, App: true},
		{ID: "b", Func: "net/http.(*conn).serve", File: "server.go", Line: 2009},
	}
	current, changed := ui.NewSignal("a"), 0
	tt := open(t, 500, 300, func() { CallStack("Call stack", list, current).OnChange(func() { changed++ }) })
	shows(t, tt, "Call stack", "net/http.")
	before := uitest.Baseline()
	uitest.Click(t, tt, "net/http.(*conn).serve")
	if current.Peek() != "b" || changed != 1 {
		t.Fatalf("current %q changed %d", current.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Rests(t, tt, "stack")
	outside(t, tt, &changed, func() { current.Set("a") })
	rejects(t, `code: CallStack "x" requires non-empty frames and a current frame`, func() { CallStack("x", list, ui.NewSignal("z")) })
}

func TestProblems(t *testing.T) {
	problems := []Problem{
		{ID: "a", Severity: ProbError, File: "main.go", Line: 12, Message: "undefined: deck"},
		{ID: "b", Severity: ProbWarning, File: "main.go", Line: 30, Message: "unused variable"},
		{ID: "c", Severity: ProbWarning, File: "util.go", Line: 4, Message: "missing return"},
	}
	selected, changed := ui.NewSignal(""), 0
	tt := open(t, 500, 400, func() {
		Problems("Problems", problems, selected, ProblemsOptions{}).OnChange(func() { changed++ })
	})
	shows(t, tt, "util.go", "undefined: deck", "Ln 30")
	before := uitest.Baseline()
	uitest.Click(t, tt, "missing return")
	if selected.Peek() != "c" || changed != 1 {
		t.Fatalf("selected %q changed %d", selected.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Rests(t, tt, "problems")
	outside(t, tt, &changed, func() { selected.Set("a") })
	rejects(t, `code: Problems "x" needs a severity, a file, a line and a message`, func() {
		Problems("x", []Problem{{Severity: ProbError, File: "f", Message: "m"}}, selected, ProblemsOptions{})
	})
	rejects(t, `code: Problems "x" needs a label, problems and a choice or -1`, func() {
		Problems("x", problems, ui.NewSignal("z"), ProblemsOptions{})
	})
}

func TestOutline(t *testing.T) {
	symbols := []Symbol{
		{ID: "a", Kind: SymFunc, Name: "Serve", Line: 20},
		{ID: "b", Kind: SymType, Name: "Config", Line: 3},
		{ID: "c", Kind: SymVar, Name: "cache", Line: 41},
	}
	selected, changed := ui.NewSignal(""), 0
	tt := open(t, 500, 300, func() { Outline("Outline", symbols, selected, OutlineOptions{}).OnChange(func() { changed++ }) })
	shows(t, tt, "Types", "Functions")
	hides(t, tt, "Constants")
	if uitest.Find(t, tt, "Config").Y > uitest.Find(t, tt, "Serve").Y {
		t.Error("types do not lead")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Serve")
	if selected.Peek() != "a" || changed != 1 {
		t.Fatalf("selected %q changed %d", selected.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Rests(t, tt, "outline")
	outside(t, tt, &changed, func() { selected.Set("c") })
	rejects(t, `code: Outline "x" needs a kind, a name and a line`, func() {
		Outline("x", []Symbol{{Kind: 9, Name: "a", Line: 1}}, selected, OutlineOptions{})
	})
}
