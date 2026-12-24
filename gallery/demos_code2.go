package gallery

import (
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/code"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var codeEntries2 = []Entry{
	{ID: 921, Name: "Breadcrumb", Category: "code", Summary: "Folder, file and symbol path; cue Tap.", Demo: demoCodeBreadcrumb},
	{ID: 922, Name: "SymbolSearch", Category: "code", Summary: "Symbols filtered as typed; cue Select.", Demo: demoCodeSymbolSearch},
	{ID: 923, Name: "RegexTester", Category: "code", Summary: "Pattern, text, matches marked and listed.", Demo: demoRegexTester},
	{ID: 924, Name: "JSONFormat", Category: "code", Summary: "Formats or minifies JSON; cue Success, Error.", Demo: demoJSONFormat},
	{ID: 925, Name: "Base64Tool", Category: "code", Summary: "Encode and decode panes; cue Tick.", Demo: demoBase64Tool},
	{ID: 926, Name: "HashTool", Category: "code", Summary: "SHA-256 of text; digest cross-fades.", Demo: demoHashTool},
	{ID: 927, Name: "UnixTime", Category: "code", Summary: "Epoch and date converter; cue Tick.", Demo: demoUnixTime},
	{ID: 928, Name: "Commit", Category: "code", Summary: "Author, message, age and hash; cue Pop on copy.", Demo: demoCodeCommit},
	{ID: 929, Name: "BranchPicker", Category: "code", Summary: "Branches with search and current mark; cue Select.", Demo: demoBranchPicker},
	{ID: 930, Name: "PullRequest", Category: "code", Summary: "Title, status, branches, checks and reviewers.", Demo: demoPullRequest},
	{ID: 931, Name: "Checks", Category: "code", Summary: "CI checks with spinners, results and times.", Demo: demoCodeChecks},
	{ID: 932, Name: "Blame", Category: "code", Summary: "Code beside who changed it and when.", Demo: demoBlame},
	{ID: 933, Name: "CommitGraph", Category: "code", Summary: "Lanes, merges and dots of commits.", Demo: demoCommitGraph},
	{ID: 934, Name: "Language", Category: "code", Summary: "Language bar of shares; segments grow.", Demo: demoCodeLanguage},
	{ID: 935, Name: "KeyTable", Category: "code", Summary: "Keyboard shortcuts in key caps by group.", Demo: demoKeyTable},
	{ID: 936, Name: "Console", Category: "code", Summary: "Log, warn, error rows with filter; cue Toggle.", Demo: demoCodeConsole},
	{ID: 937, Name: "REPL", Category: "code", Summary: "Input evaluating arithmetic with history; cue Send.", Demo: demoREPL},
	{ID: 938, Name: "PackageCard", Category: "code", Summary: "Name, version, stats, install copy; cue Pop.", Demo: demoPackageCard},
	{ID: 939, Name: "Env", Category: "code", Summary: "KEY=value rows with masked values; cue Toggle.", Demo: demoEnv},
	{ID: 940, Name: "Playground", Category: "code", Summary: "Code editor and output pane; run; cue Tap.", Demo: demoPlayground},
}

func init() { register(codeEntries2...) }

// billingChecks is one CI run of the billing service.
var billingChecks = []code.Check{
	{Name: "build", State: code.CheckPass, Duration: 72 * time.Second},
	{Name: "unit tests", State: code.CheckPass, Duration: 160 * time.Second},
	{Name: "lint", State: code.CheckPending},
	{Name: "e2e", State: code.CheckFail, Duration: 242 * time.Second},
}

func demoCodeBreadcrumb(log func(string)) {
	var parts []code.PathPart
	for _, name := range []string{"billing", "internal", "invoice", "close.go", "Close"} {
		parts = append(parts, code.PathPart{ID: name, Name: name})
	}
	at := ui.NewSignal("Close")
	codeSlot(520, func() { code.Breadcrumb("Path", parts, at).OnChange(func() { log("at " + at.Peek()) }) })
}

// searched logs a search's typing and its new choices apart.
func searched(root, field ui.Element, query, chosen *ui.Signal[string], log func(string)) {
	field.OnChange(func() { log(fmt.Sprintf("query %d chars", utf8.RuneCountInString(query.Peek()))) })
	last := chosen.Peek()
	root.OnChange(func() {
		if now := chosen.Peek(); now != last {
			last = now
			log("selected " + now)
		}
	})
}

func demoCodeSymbolSearch(log func(string)) {
	symbols := []code.Symbol{
		{ID: "Invoice", Kind: code.SymType, Name: "Invoice", Line: 10},
		{ID: "InvoiceLine", Kind: code.SymType, Name: "InvoiceLine", Line: 17},
		{ID: "Close", Kind: code.SymFunc, Name: "Close", Line: 24},
		{ID: "sendInvoice", Kind: code.SymFunc, Name: "sendInvoice", Line: 36},
		{ID: "Price", Kind: code.SymFunc, Name: "Price", Line: 52},
		{ID: "ledger", Kind: code.SymVar, Name: "ledger", Line: 7},
		{ID: "defaultTerms", Kind: code.SymConst, Name: "defaultTerms", Line: 4},
	}
	query, chosen := ui.NewSignal("inv"), ui.NewSignal("")
	codeSlot(420, func() {
		root, field := code.SymbolSearch("Symbols", symbols, query, chosen, code.SymbolSearchOptions{})
		searched(root, field, query, chosen, log)
	})
}

func demoRegexTester(log func(string)) {
	pattern := ui.NewSignal(`INV-\d{4}`)
	text := ui.NewSignal("Paid INV-0042 and INV-0043; INV-12 is a typo.\nRefund INV-0007 on Friday.")
	codeSlot(480, func() {
		code.RegexTester("Invoice numbers", pattern, text, code.RegexTesterOptions{}).OnChange(func() { log("edited") })
	})
}

func demoJSONFormat(log func(string)) {
	text := ui.NewSignal(`{"invoice":"INV-0042","seats":14,"total":{"amount":12600,"currency":"EUR"},"paid":true}`)
	codeSlot(480, func() {
		code.JSONFormat("invoice.json", text, code.JSONFormatOptions{}).OnChange(func() {
			log(fmt.Sprintf("action on %d runes", utf8.RuneCountInString(text.Peek())))
		})
	})
}

func demoBase64Tool(log func(string)) {
	text, encode := ui.NewSignal("ws_8f2k:invoice-2026-10"), ui.NewSignal(true)
	codeSlot(480, func() {
		code.Base64Tool("Base64", text, encode, code.Base64ToolOptions{OnCopy: func() { log("copied") }}).
			OnChange(func() { log(fmt.Sprintf("encode %v", encode.Peek())) })
	})
}

func demoHashTool(log func(string)) {
	text := ui.NewSignal("billing-v2.4.1.tar.gz")
	codeSlot(480, func() {
		code.HashTool("SHA-256", text, code.HashToolOptions{OnCopy: func() { log("copied digest") }}).OnChange(func() { log("edited") })
	})
}

func demoUnixTime(log func(string)) {
	epoch := ui.NewSignal(int64(1761292800))
	codeSlot(480, func() {
		code.UnixTime("Unix time", epoch, code.UnixTimeOptions{}).OnChange(func() { log(fmt.Sprintf("epoch %d", epoch.Peek())) })
	})
}

func demoCodeCommit(log func(string)) {
	at := ui.Current().Now().Add(-3 * time.Hour)
	codeSlot(520, func() {
		code.Commit("8fa0fc3e1b2d", "Close invoices on the 1st of each month", "Mei Chen", at,
			code.CommitOptions{OnCopy: func() { log("copied hash") }})
	})
}

func demoBranchPicker(log func(string)) {
	branches := []code.Branch{
		{ID: "main", Name: "main"},
		{ID: "feature/eu-vat", Name: "feature/eu-vat", Ahead: 3},
		{ID: "fix/rounding", Name: "fix/rounding", Ahead: 1, Behind: 4},
		{ID: "release/2.4", Name: "release/2.4", Behind: 12},
		{ID: "chore/deps", Name: "chore/deps", Ahead: 2},
	}
	current, query := ui.NewSignal("main"), ui.NewSignal("")
	codeSlot(420, func() {
		root, field := code.BranchPicker("Branches", branches, current, query, code.BranchPickerOptions{})
		searched(root, field, query, current, log)
	})
}

func demoPullRequest(func(string)) {
	codeSlot(520, func() {
		code.PullRequest(code.PR{
			Number: 1842, Title: "Charge VAT for EU workspaces", Author: "Ana Reyes", Head: "feature/eu-vat", Base: "main",
			State: code.PROpen, Added: 248, Removed: 61, Checks: billingChecks,
			Reviewers: []string{"Kai Mori", "Mei Chen", "Lena Fischer"},
		}, code.PullRequestOptions{})
	})
}

func demoCodeChecks(func(string)) {
	codeSlot(480, func() { code.Checks("CI · feature/eu-vat", billingChecks, code.ChecksOptions{}) })
}

func demoBlame(func(string)) {
	now := ui.Current().Now()
	ago := func(d time.Duration) time.Time { return now.Add(-d) }
	lines := []code.BlameLine{
		{Author: "Mei Chen", Text: "// Close totals the month and sends the invoice.", At: ago(41 * 24 * time.Hour)},
		{Author: "Mei Chen", Text: "func Close(ctx context.Context, ws Workspace) (*Invoice, error) {", At: ago(41 * 24 * time.Hour)},
		{Author: "Kai Mori", Text: "\tseats, err := ws.ActiveSeats(ctx)", At: ago(6 * 24 * time.Hour)},
		{Author: "Kai Mori", Text: "\tif err != nil {", At: ago(6 * 24 * time.Hour)},
		{Author: "Kai Mori", Text: "\t\treturn nil, fmt.Errorf(\"count seats: %w\", err)", At: ago(6 * 24 * time.Hour)},
		{Author: "Kai Mori", Text: "\t}", At: ago(6 * 24 * time.Hour)},
		{Author: "Ana Reyes", Text: "\tinv := &Invoice{Workspace: ws.ID, Seats: seats}", At: ago(3 * time.Hour)},
		{Author: "Ana Reyes", Text: "\tinv.Total = Price(ws.Plan, seats)", At: ago(3 * time.Hour)},
		{Author: "Mei Chen", Text: "\treturn inv, send(ctx, inv, 30*time.Second)", At: ago(41 * 24 * time.Hour)},
		{Author: "Mei Chen", Text: "}", At: ago(41 * 24 * time.Hour)},
	}
	codeSlot(520, func() { code.Blame("invoice.go", lines, code.BlameOptions{Lang: "go"}) })
}

func demoCommitGraph(func(string)) {
	codeSlot(520, func() {
		code.CommitGraph("History", []code.GraphCommit{
			{Hash: "4d8da0d9", Message: "Merge feature/eu-vat", Author: "Ana Reyes", Lane: 0, Parents: []string{"35b918c2", "80637aa1"}, Refs: []string{"main"}},
			{Hash: "80637aa1", Message: "Charge VAT on EU invoices", Author: "Kai Mori", Lane: 1, Parents: []string{"5465e35b"}, Refs: []string{"feature/eu-vat"}},
			{Hash: "35b918c2", Message: "Round totals to cents", Author: "Mei Chen", Lane: 0, Parents: []string{"8fa0fc3e"}},
			{Hash: "5465e35b", Message: "Add VAT rates table", Author: "Kai Mori", Lane: 1, Parents: []string{"8fa0fc3e"}},
			{Hash: "8fa0fc3e", Message: "Close invoices on the 1st", Author: "Mei Chen", Lane: 0, Parents: []string{"1849e62a"}},
			{Hash: "1849e62a", Message: "Send invoice emails", Author: "Ana Reyes", Lane: 0, Parents: []string{"0c1d2e3f"}, Refs: []string{"v2.4.0"}},
		})
	})
}

func demoCodeLanguage(func(string)) {
	codeSlot(480, func() {
		code.Language("Languages", []code.LangShare{
			{Name: "Go", Share: 0.68}, {Name: "TypeScript", Share: 0.17}, {Name: "Shell", Share: 0.08}, {Name: "CSS", Share: 0.04}, {Name: "Markdown", Share: 0.03},
		})
	})
}

func demoKeyTable(func(string)) {
	codeSlot(480, func() {
		code.KeyTable("Shortcuts", []code.KeyGroup{
			{Name: "Editor", Shortcuts: []code.Shortcut{
				{Keys: "Ctrl+S", Action: "Save the file"},
				{Keys: "Ctrl+Shift+P", Action: "Open the command palette"},
				{Keys: "Ctrl+/", Action: "Toggle a line comment"},
			}},
			{Name: "Debug", Shortcuts: []code.Shortcut{
				{Keys: "F5", Action: "Continue"},
				{Keys: "F10", Action: "Step over"},
				{Keys: "Shift+F11", Action: "Step out"},
			}},
		})
	})
}

func demoCodeConsole(log func(string)) {
	entries := []code.LogEntry{
		{Level: code.LevelLog, Text: "billing listening on :8080", Source: "main.go:31"},
		{Level: code.LevelLog, Text: "closed 214 invoices for October", Source: "invoice.go:42"},
		{Level: code.LevelWarn, Text: "VAT rate missing for country XK, using 0%", Source: "tax.go:88"},
		{Level: code.LevelLog, Text: "sent 214 invoice emails", Source: "mail.go:17"},
		{Level: code.LevelError, Text: "stripe: card_declined for ws_8f2k", Source: "charge.go:63"},
	}
	filter := ui.NewSignal(7)
	codeSlot(520, func() {
		code.Console("Console", entries, filter, code.ConsoleOptions{}).OnChange(func() { log(fmt.Sprintf("filter %d", filter.Peek())) })
	})
}

func demoREPL(log func(string)) {
	history := ui.NewSignalFunc([]code.REPLLine{{In: "12600 * 0.19", Out: "2394"}, {In: "(12600 + 2394) / 14", Out: "1071"}},
		slices.Equal[[]code.REPLLine])
	draft := ui.NewSignal("")
	codeSlot(480, func() {
		code.REPL("Calculator", history, draft, code.REPLOptions{}).OnChange(func() { log(fmt.Sprintf("%d lines", len(history.Peek()))) })
	})
}

func demoPackageCard(log func(string)) {
	codeSlot(480, func() {
		code.PackageCard(code.Package{
			Name: "github.com/egoist/mygo", Version: "v0.5.5", License: "MIT", Downloads: 12400,
			Description: "Native UI for Go: one codebase for desktop, mobile and the web.",
		}, code.PackageCardOptions{OnCopy: func() { log("copied install") }})
	})
}

func demoEnv(log func(string)) {
	shown := ui.NewSignal(false)
	vars := []code.EnvVar{
		{Key: "DATABASE_URL", Value: "postgres://billing@db.internal:5432/billing"},
		{Key: "STRIPE_SECRET_KEY", Value: "sk_test_sample_9f2c"},
		{Key: "REGION", Value: "eu-central-1"},
		{Key: "MAX_RETRIES", Value: "5"},
		{Key: "LOG_LEVEL", Value: "info"},
	}
	codeSlot(480, func() {
		code.Env(".env.production", vars, shown, code.EnvOptions{}).OnChange(func() {
			log("values " + map[bool]string{true: "shown", false: "hidden"}[shown.Peek()])
		})
	})
}

const playgroundSource = `package main

import "fmt"

func main() {
	seats, rate := 14, 9.00
	fmt.Println("Invoice INV-0042")
	fmt.Printf("Seats %d\n", seats)
	fmt.Printf("Total €%.2f\n", float64(seats)*rate)
}
`

func demoPlayground(log func(string)) {
	st, output := &editor.State{Buffer: goBuffer(playgroundSource)}, ui.NewSignal("")
	codeSlot(520, func() {
		code.Playground("main.go", st, output, func(src string) {
			output.Set("Invoice INV-0042\nSeats 14\nTotal €126.00\n\nProgram exited.")
			log(fmt.Sprintf("ran %d runes", utf8.RuneCountInString(src)))
		}, code.PlaygroundOptions{Height: 220, OutputHeight: 130}).OnChange(func() {
			log(fmt.Sprintf("edited, %d lines", st.Buffer.LineCount()))
		})
	})
}
