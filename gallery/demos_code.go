package gallery

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/code"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var codeEntries = []Entry{
	{901, "CodeBlock", "code", "Numbered, highlighted code with copy.", demoCodeBlock},
	{902, "CodeEditor", "code", "MyGo's code editor with a status bar.", demoCodeEditor},
	{903, "DiffView", "code", "MyGo's diff viewer, split or unified.", demoDiffView},
	{904, "Terminal", "code", "Output lines and a blinking prompt.", demoTerminal},
	{905, "CommandLine", "code", "A prompt with history and output rows.", demoCommandLine},
	{906, "CodeTabs", "code", "Files as tabs over numbered code.", demoCodeTabs},
	{907, "FileHeader", "code", "A path, language and actions bar.", demoFileHeader},
	{908, "Snippet", "code", "Short code with a title and copy.", demoSnippet},
	{909, "LineHighlight", "code", "Code with marked lines pulsing once.", demoLineHighlight},
	{910, "Annotated", "code", "Code with numbered notes.", demoAnnotatedCode},
	{911, "StackTrace", "code", "An error over frames; library frames fold.", demoStackTrace},
	{912, "ErrorOverlay", "code", "A compile error panel sliding down.", demoErrorOverlay},
	{913, "Gutter", "code", "Line numbers that toggle breakpoints.", demoGutterCode},
	{914, "DebugBar", "code", "Continue, step over, in, out and stop.", demoDebugBar},
	{915, "Variables", "code", "A tree of names, values and types.", demoVariables},
	{916, "Watches", "code", "Expressions and values; add and remove.", demoWatches},
	{917, "CallStack", "code", "Frames with the current one marked.", demoCallStack},
	{918, "Problems", "code", "Errors and warnings by file.", demoProblems},
	{919, "Outline", "code", "Symbols of a file by kind.", demoOutlineCode},
	{920, "Minimap", "code", "A file drawn small with a viewport box.", demoMinimap},
}

func init() { register(codeEntries...) }

const billingClose = `// Close totals the month and sends the invoice.
func Close(ctx context.Context, ws Workspace) (*Invoice, error) {
	seats, err := ws.ActiveSeats(ctx)
	if err != nil {
		return nil, fmt.Errorf("count seats: %w", err)
	}
	inv := &Invoice{Workspace: ws.ID, Seats: seats}
	inv.Total = Price(ws.Plan, seats)
	return inv, send(ctx, inv, 30*time.Second)
}
`

const billingPrice = `// Price is the monthly cost of a plan.
func Price(p Plan, seats int) Money {
	base := Money(seats) * p.Rate
	if p.Annual && seats >= 5 {
		return base * 10 * 9 / 10
	}
	return base * 12
}
`

const billingTest = `func TestPriceAnnual(t *testing.T) {
	got := Price(Plan{Rate: 900, Annual: true}, 5)
	if got != 40500 {
		t.Errorf("price %d, want 40500", got)
	}
}
`

// billingFrames is a panic inside the billing service.
var billingFrames = []code.StackFrame{
	{ID: "add", Func: "billing.(*Ledger).Add", File: "ledger.go", Line: 58, App: true},
	{ID: "close", Func: "billing.Close", File: "invoice.go", Line: 31, App: true},
	{ID: "handler", Func: "net/http.HandlerFunc.ServeHTTP", File: "server.go", Line: 2136},
	{ID: "server", Func: "net/http.serverHandler.ServeHTTP", File: "server.go", Line: 2938},
	{ID: "conn", Func: "net/http.(*conn).serve", File: "server.go", Line: 1999},
	{ID: "exit", Func: "runtime.goexit", File: "asm_amd64.s", Line: 1700},
}

func goBuffer(src string) *editor.Buffer {
	buf := editor.NewBuffer(src)
	buf.SetLanguage(editor.LanguageFor("main.go"))
	return buf
}

// codeSlot is a column of a code demo's width.
func codeSlot(width float32, content func()) {
	ui.Column().Style(s.Width(width), s.Gap(12)).Children(content)
}

func demoCodeBlock(log func(string)) {
	codeSlot(520, func() { billingBlock(log) })
}

func billingBlock(log func(string)) {
	code.CodeBlock("Go", billingClose, code.CodeBlockOptions{Title: "billing/invoice.go", OnCopy: func() {
		log(fmt.Sprintf("copied %d runes", utf8.RuneCountInString(billingClose)))
	}})
}

func demoCodeEditor(log func(string)) {
	st := &editor.State{Buffer: goBuffer(billingClose)}
	name := func() string { return "invoice.go" }
	codeSlot(520, func() {
		code.CodeEditor(st, code.CodeEditorOptions{Height: 300, Name: name}).OnChange(func() {
			log(fmt.Sprintf("edited, %d lines", st.Buffer.LineCount()))
		})
	})
}

func demoDiffView(log func(string)) {
	old := strings.Replace(billingPrice, "p.Annual && seats >= 5", "p.Annual", 1)
	st, split := &editor.DiffState{Old: goBuffer(old), New: goBuffer(billingPrice)}, ui.NewSignal(false)
	codeSlot(520, func() {
		code.DiffView(st, split, code.DiffViewOptions{Height: 280, Name: "billing/price.go"}).OnChange(func() {
			log(map[bool]string{true: "layout split", false: "layout unified"}[split.Peek()])
		})
	})
}

func demoTerminal(log func(string)) {
	lines := ui.NewSignalFunc([]string{
		"$ go build -o bin/api ./cmd/api",
		"$ go test ./billing/...",
		"ok  	github.com/acme/billing	0.412s",
		"ok  	github.com/acme/billing/tax	0.087s",
	}, slices.Equal[[]string])
	runs := 0
	codeSlot(480, func() {
		code.Terminal("zsh — acme/api", lines, code.TerminalOptions{Height: 220})
		button.Outline("Run vet", func() {
			runs++
			lines.Set(append(slices.Clone(lines.Peek()), "$ go vet ./...", fmt.Sprintf("vet: %d packages clean", 11+runs)))
			log(fmt.Sprintf("%d lines", len(lines.Peek())))
		})
	})
}

func demoCommandLine(log func(string)) {
	history := ui.NewSignalFunc([]code.Command{
		{Text: "git status --short", Output: " M billing/price.go\n?? billing/tax/vat.go"},
		{Text: "git log --oneline -2", Output: "8fa0fc3 Close invoices on the 1st\n5465e35 Add VAT for EU workspaces"},
	}, slices.Equal[[]code.Command])
	draft := ui.NewSignal("")
	run := func(text string) {
		name := strings.Fields(text)[0]
		out := "zsh: command not found: " + name
		switch name {
		case "pwd":
			out = "/Users/ana/src/acme/api"
		case "ls":
			out = "billing  cmd  go.mod  go.sum  README.md"
		case "date":
			out = "Fri Oct 24 09:41:00 CEST 2026"
		}
		history.Set(append(slices.Clone(history.Peek()), code.Command{Text: text, Output: out}))
		log(fmt.Sprintf("ran %d runes", utf8.RuneCountInString(text)))
	}
	codeSlot(480, func() {
		code.CommandLine("zsh — acme/api", history, draft, run, code.CommandLineOptions{Height: 200}).OnChange(func() {
			log(fmt.Sprintf("draft %d runes", utf8.RuneCountInString(draft.Peek())))
		})
	})
}

func demoCodeTabs(log func(string)) {
	files := []code.CodeFile{
		{ID: "invoice.go", Name: "invoice.go", Lang: "go", Code: billingClose},
		{ID: "price.go", Name: "price.go", Lang: "go", Code: billingPrice},
		{ID: "price_test.go", Name: "price_test.go", Lang: "go", Code: billingTest},
	}
	current := ui.NewSignal(files[0].ID)
	codeSlot(520, func() {
		code.CodeTabs(files, current).OnChange(func() { log("selected " + current.Peek()) })
	})
}

func demoFileHeader(log func(string)) {
	codeSlot(480, func() {
		code.FileHeader("billing/internal/invoice/close.go", "Go", code.FileHeaderOptions{
			Meta: "84 lines · 2.6 KB", OnCopy: func() { log("copied the path") }})
	})
}

func demoSnippet(log func(string)) {
	src := "curl -fsSL https://get.acme.dev/cli | sh"
	codeSlot(480, func() {
		code.Snippet("Install the CLI", "sh", src, code.SnippetOptions{
			Description: "Puts acme in /usr/local/bin and checks its signature.",
			OnCopy:      func() { log(fmt.Sprintf("copied %d runes", utf8.RuneCountInString(src))) }})
	})
}

func demoLineHighlight(func(string)) {
	codeSlot(520, func() { code.LineHighlight("go", billingClose, []int{4, 5, 6}) })
}

func demoAnnotatedCode(func(string)) {
	notes := []code.Note{
		{Line: 3, Text: "Seats count per workspace, not per user."},
		{Line: 4, Text: "Annual plans of five seats or more get ten percent off."},
		{Line: 7, Text: "Monthly plans pay a full year up front."},
	}
	codeSlot(520, func() { code.Annotated("go", billingPrice, notes) })
}

func demoStackTrace(log func(string)) {
	open := ui.NewSignal(false)
	codeSlot(520, func() {
		code.StackTrace("panic: assignment to entry in nil map", billingFrames, open, code.StackTraceOptions{}).
			OnChange(func() { log(fmt.Sprintf("open %v", open.Peek())) })
	})
}

func demoErrorOverlay(log func(string)) {
	open := ui.NewSignal(true)
	codeSlot(520, func() {
		code.ErrorOverlay("Build failed", "billing/invoice.go:9:14: undefined: send\n\treturn inv, send(ctx, inv, 30*time.Second)",
			open, code.ErrorOverlayOptions{}, func() { billingBlock(log) }).OnChange(func() { log(fmt.Sprintf("open %v", open.Peek())) })
		button.Outline("Rebuild", func() {
			open.Set(true)
			log("open true")
		})
	})
}

func demoGutterCode(log func(string)) {
	breakpoints := ui.NewSignalFunc([]int{4}, slices.Equal[[]int])
	codeSlot(520, func() {
		code.Gutter("go", billingClose, breakpoints, code.GutterOptions{}).OnChange(func() {
			log(fmt.Sprintf("%d breakpoints", len(breakpoints.Peek())))
		})
	})
}

func demoDebugBar(log func(string)) {
	running := ui.NewSignal(false)
	act := func(name string, runs bool) func() {
		return func() {
			running.Set(runs)
			log(name)
		}
	}
	codeSlot(420, func() {
		code.DebugBar(running.Get, code.DebugBarOptions{OnContinue: act("continue", true), OnOver: act("over", false),
			OnInto: act("into", false), OnOut: act("out", false), OnStop: act("stop", false)})
		ui.Text(func() string {
			if running.Get() {
				return "Running billing.Close…"
			}
			return "Paused on invoice.go:8 in billing.Close"
		}).Style(s.FontSize(kit.Rem(0.85)), s.TextColor(s.Palette.TextMuted))
	})
}

func demoVariables(log func(string)) {
	vars := []code.Variable{
		{Name: "ws", Type: "Workspace", Value: "{…}", Children: []code.Variable{
			{Name: "ID", Type: "string", Value: `"ws_8f2k"`},
			{Name: "Plan", Type: "Plan", Value: "{…}", Children: []code.Variable{
				{Name: "Rate", Type: "Money", Value: "900"},
				{Name: "Annual", Type: "bool", Value: "true"},
			}},
		}},
		{Name: "seats", Type: "int", Value: "14"},
		{Name: "inv", Type: "*Invoice", Value: "nil"},
		{Name: "err", Type: "error", Value: "nil"},
	}
	codeSlot(420, func() { code.Variables("Locals", vars).OnChange(func() { log("toggled") }) })
}

func demoWatches(log func(string)) {
	watches := ui.NewSignalFunc([]code.Watch{{Expr: "seats * p.Rate", Value: "12600"}, {Expr: "ws.Plan.Annual", Value: "true"}, {Expr: "inv.Total"}},
		slices.Equal[[]code.Watch])
	codeSlot(420, func() {
		code.Watches("Watch", watches, code.WatchesOptions{}).OnChange(func() { log(fmt.Sprintf("%d watches", len(watches.Peek()))) })
	})
}

func demoCallStack(log func(string)) {
	current := ui.NewSignal(billingFrames[0].ID)
	codeSlot(480, func() {
		code.CallStack("Call stack", billingFrames, current).OnChange(func() {
			i := slices.IndexFunc(billingFrames, func(f code.StackFrame) bool { return f.ID == current.Peek() })
			log(fmt.Sprintf("selected %d", i))
		})
	})
}

func demoProblems(log func(string)) {
	selected := ui.NewSignal("")
	problems := []code.Problem{
		{ID: "send", Severity: code.ProbError, File: "invoice.go", Line: 9, Message: "undefined: send"},
		{ID: "heap", Severity: code.ProbWarning, File: "invoice.go", Line: 7, Message: "inv escapes to the heap"},
		{ID: "seats", Severity: code.ProbError, File: "price.go", Line: 3, Message: "cannot use seats (variable of type int64) as int value"},
		{ID: "discount", Severity: code.ProbWarning, File: "price.go", Line: 5, Message: "integer division truncates the discount"},
	}
	codeSlot(480, func() {
		code.Problems("Problems", problems, selected, code.ProblemsOptions{}).OnChange(func() {
			i := slices.IndexFunc(problems, func(p code.Problem) bool { return p.ID == selected.Peek() })
			log("selected " + problems[i].Message)
		})
	})
}

func demoOutlineCode(log func(string)) {
	selected := ui.NewSignal("")
	symbols := []code.Symbol{
		{ID: "defaultTerms", Kind: code.SymConst, Name: "defaultTerms", Line: 4},
		{ID: "ledger", Kind: code.SymVar, Name: "ledger", Line: 7},
		{ID: "Invoice", Kind: code.SymType, Name: "Invoice", Line: 10},
		{ID: "Line", Kind: code.SymType, Name: "Line", Line: 17},
		{ID: "Close", Kind: code.SymFunc, Name: "Close", Line: 24},
		{ID: "send", Kind: code.SymFunc, Name: "send", Line: 36},
	}
	codeSlot(360, func() {
		code.Outline("invoice.go", symbols, selected, code.OutlineOptions{}).OnChange(func() { log("selected " + selected.Peek()) })
	})
}

// ledgerSource is a long file for the minimap.
func ledgerSource() string {
	var b strings.Builder
	b.WriteString("package billing\n\nimport \"fmt\"\n\n")
	for _, name := range []string{"Add", "Remove", "Total", "Close", "Reopen", "Export", "Import", "Audit"} {
		fmt.Fprintf(&b, "// %s edits one ledger.\nfunc (l *Ledger) %s(e Entry) error {\n", name, name)
		b.WriteString("\tl.mu.Lock()\n\tdefer l.mu.Unlock()\n\tif e.Amount == 0 {\n\t\treturn nil\n\t}\n")
		fmt.Fprintf(&b, "\tif err := l.check(e); err != nil {\n\t\treturn fmt.Errorf(\"%s: %%w\", err)\n\t}\n", strings.ToLower(name))
		b.WriteString("\tl.entries = append(l.entries, e)\n\tl.total += e.Amount\n\treturn l.flush()\n}\n\n")
	}
	return b.String()
}

func demoMinimap(log func(string)) {
	src := ledgerSource()
	lines := strings.Split(src, "\n")
	const visible = 16
	at := ui.NewSignal(20)
	title := func() string { return fmt.Sprintf("ledger.go · lines %d–%d", at.Get()+1, at.Get()+visible) }
	shown := func() string { return strings.Join(lines[at.Get():at.Get()+visible], "\n") }
	ui.Row().Style(s.Width(520), s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			code.Snippet(title, "go", shown, code.SnippetOptions{OnCopy: func() {
				log(fmt.Sprintf("copied lines %d–%d", at.Peek()+1, at.Peek()+visible))
			}})
		})
		code.Minimap("Editor map", "go", src, visible, at, code.MinimapOptions{Height: 360}).OnChange(func() { log(fmt.Sprintf("at %d", at.Peek())) })
	})
}
