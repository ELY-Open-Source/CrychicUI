package code

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestRegexTester(t *testing.T) {
	pattern, text := ui.NewSignal("a+"), ui.NewSignal("banana")
	changed := 0
	tt := open(t, 500, 400, func() { RegexTester("Rx", pattern, text, RegexTesterOptions{}).OnChange(func() { changed++ }) })
	set := func(p, s string) {
		pattern.Set(p)
		text.Set(s)
		uitest.Rests(t, tt, "regex")
	}
	shows(t, tt, "3 matches")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Pattern")
	tt.Key(0, ui.KeyHome)
	tt.Type("x")
	tt.Frame()
	if pattern.Peek() != "xa+" || changed != 1 {
		t.Fatalf("pattern %q changed %d", pattern.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tick)
	uitest.Click(t, tt, "Pattern")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("([")
	tt.Frame()
	shows(t, tt, "bad pattern: error parsing regexp: missing closing ]: `[`")
	rejects(t, `code: RegexTester "x" needs a label and bound fields`, func() { RegexTester("x", nil, nil, RegexTesterOptions{}) })

	outside(t, tt, &changed, func() { set("foo|bar", "foo\nbar") })
	foo, bar := uitest.Find(t, tt, "foo"), uitest.Find(t, tt, "bar")
	if foo.Y == bar.Y {
		t.Errorf("matches share a line: %v %v", foo, bar)
	}
	custom := open(t, 500, 400, func() { RegexTester("Rx", pattern, text, RegexTesterOptions{Pattern: "Motif", Matches: "%d Treffer"}) })
	shows(t, custom, "Motif", "2 Treffer")

	set("(?s)foo.*bar", "foo\nbar")
	foos := 0
	for _, s := range tt.Texts() {
		if s == "foo" {
			foos++
		}
	}
	if foos != 1 {
		t.Errorf("foo appears %d times: %q", foos, tt.Texts())
	}
	set("foo|bar", "foo\n\nbar")
	foo2, bar2 := uitest.Find(t, tt, "foo"), uitest.Find(t, tt, "bar")
	if bar2.Y-foo2.Y < 2*foo2.H {
		t.Errorf("blank line collapsed: foo %v bar %v", foo2, bar2)
	}
	set("bar", "foo bar")
	shows(t, tt, "foo bar")

	errCustom := open(t, 500, 300, func() {
		RegexTester("Rx", ui.NewSignal("["), text, RegexTesterOptions{FormatError: func(error) string { return "Motif invalide" }})
	})
	shows(t, errCustom, "Motif invalide")
}

func TestRegexTesterClearsMatchedText(t *testing.T) {
	text := ui.NewSignal("banana")
	tt := open(t, 500, 500, func() { RegexTester("Rx", ui.NewSignal("a+"), text, RegexTesterOptions{}) })
	uitest.Click(t, tt, "Text")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if text.Peek() != "" {
		t.Errorf("text %q", text.Peek())
	}
	shows(t, tt, "0 matches")
}

func TestJSONFormat(t *testing.T) {
	text, changed := ui.NewSignal(`{"a":1}`), 0
	tt := open(t, 500, 400, func() { JSONFormat("JSON", text, JSONFormatOptions{}).OnChange(func() { changed++ }) })
	before := uitest.Baseline()
	uitest.Click(t, tt, "Format")
	if !strings.Contains(text.Peek(), "\n  \"a\": 1\n") || changed != 1 {
		t.Fatalf("text %q changed %d", text.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Success)
	uitest.Click(t, tt, "Minify")
	if text.Peek() != `{"a":1}` {
		t.Fatalf("text %q", text.Peek())
	}
	uitest.Rests(t, tt, "json")
	outside(t, tt, &changed, func() { text.Set("{bad") })
	before = uitest.Baseline()
	uitest.Click(t, tt, "Format")
	uitest.Cues(t, before, sound.Error)
	shows(t, tt, "invalid character 'b' looking for beginning of object key string")
	rejects(t, `code: JSONFormat "x" needs a label and a bound text`, func() { JSONFormat("x", nil, JSONFormatOptions{}) })
	for _, src := range []string{`{"id":9007199254740993}`, `{"a":1,"a":2}`} {
		text.Set(src)
		uitest.Click(t, tt, "Minify")
		if text.Peek() != src {
			t.Fatalf("%q became %q", src, text.Peek())
		}
	}
	text.Set(`{"a":1} {"b":2}`)
	before = uitest.Baseline()
	uitest.Click(t, tt, "Format")
	if text.Peek() != `{"a":1} {"b":2}` {
		t.Fatalf("trailing content kept: %q", text.Peek())
	}
	uitest.Cues(t, before, sound.Error)
	shows(t, tt, "invalid JSON: more than one JSON value")

	custom := open(t, 500, 300, func() {
		JSONFormat("JSON", ui.NewSignal("{"), JSONFormatOptions{FormatError: func(error) string { return "JSON invalide" }})
	})
	uitest.Click(t, custom, "Format")
	shows(t, custom, "JSON invalide")
}

func TestJSONFormatKeepsActionFocus(t *testing.T) {
	tt := open(t, 500, 400, func() { JSONFormat("invoice.json", ui.NewSignal("{"), JSONFormatOptions{}) })
	uitest.Click(t, tt, "JSON")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Format") {
		t.Fatal("Tab does not reach Format")
	}
	before := uitest.Baseline()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.Focused("Format") {
		t.Error("the error row took Format's focus")
	}
	uitest.Cues(t, before, sound.Error, sound.Error)
}

func TestBase64Tool(t *testing.T) {
	text, encode := ui.NewSignal("hi"), ui.NewSignal(true)
	changed, copies := 0, 0
	tt := open(t, 500, 400, func() {
		Base64Tool("Base64 tool", text, encode, Base64ToolOptions{OnCopy: func() { copies++ }}).OnChange(func() { changed++ })
	})
	shows(t, tt, "aGk=")
	uitest.Click(t, tt, "Copy")
	if copies != 1 || changed != 0 || tt.Clipboard() != "aGk=" {
		t.Errorf("copies %d changed %d clipboard %q", copies, changed, tt.Clipboard())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Decode")
	if encode.Peek() || changed != 1 {
		t.Fatalf("encode %v changed %d", encode.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tick)
	shows(t, tt, "invalid base64")
	tt.Advance(2 * time.Second)
	uitest.Rests(t, tt, "base64")
	outside(t, tt, &changed, func() { text.Set("aGk=") })
	shows(t, tt, "hi")
	rejects(t, `code: Base64Tool "x" needs a label and bound values`, func() { Base64Tool("x", text, nil, Base64ToolOptions{}) })
}

func TestHashTool(t *testing.T) {
	text := ui.NewSignal("abc")
	tt := open(t, 500, 300, func() { HashTool("Hash", text, HashToolOptions{}) })
	uitest.Find(t, tt, "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad")
	text.Set("abcd")
	tt.Frame()
	if !moves(tt, 300*time.Millisecond) {
		t.Error("digest does not cross-fade")
	}
	uitest.Rests(t, tt, "hash")
	rejects(t, `code: HashTool "x" needs a label and a bound text`, func() { HashTool("x", nil, HashToolOptions{}) })
}

func TestUnixTime(t *testing.T) {
	epoch, changed := ui.NewSignal(int64(1700000000)), 0
	tt := open(t, 500, 300, func() { UnixTime("Unix", epoch, UnixTimeOptions{}).OnChange(func() { changed++ }) })
	enter := func(text string) {
		uitest.Click(t, tt, "Unix seconds")
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type(text)
		tt.Frame()
	}
	before := uitest.Baseline()
	enter("1704067200")
	if epoch.Peek() != 1704067200 || changed != 1 {
		t.Fatalf("epoch %d changed %d", epoch.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tick)
	uitest.Rests(t, tt, "unix")
	outside(t, tt, &changed, func() { epoch.Set(1735689600) })
	enter("1700000000")
	if epoch.Peek() != 1700000000 {
		t.Fatalf("epoch after external update %d", epoch.Peek())
	}
	enter("x")
	shows(t, tt, "not a whole number")
	epoch.Set(1704067200)
	uitest.Rests(t, tt, "unix")
	hides(t, tt, "not a whole number")
	rejects(t, `code: UnixTime "x" needs a label and a bound epoch`, func() { UnixTime("x", nil, UnixTimeOptions{}) })
}

func TestUnixTimeFarAndNow(t *testing.T) {
	tt := open(t, 500, 300, func() { UnixTime("Unix", ui.NewSignal(int64(16725225600)), UnixTimeOptions{}) })
	shows(t, tt, "Friday, 1 January 2500", "y")
	hides(t, tt, "292y")
	uitest.Click(t, tt, "Now")
	uitest.Rests(t, tt, "now")
	shows(t, tt, "now")
	hides(t, tt, "now ago")
}

func TestSinceText(t *testing.T) {
	now := time.Date(2026, 10, 24, 9, 0, 0, 0, time.UTC)
	for at, want := range map[time.Time]string{
		time.Date(2500, 1, 1, 0, 0, 0, 0, time.UTC):   "in 473y",
		time.Date(1500, 1, 1, 0, 0, 0, 0, time.UTC):   "526y ago",
		time.Date(2025, 10, 25, 9, 0, 0, 0, time.UTC): "11mo ago",
		time.Date(2025, 10, 24, 9, 0, 0, 0, time.UTC): "1y ago",
		now.Add(30 * time.Second):                     "now",
		now.Add(-3 * time.Hour):                       "3h ago",
	} {
		if got := sinceText(now, at); got != want {
			t.Errorf("sinceText(%v) = %q, want %q", at, got, want)
		}
	}
}

func TestPackageCard(t *testing.T) {
	copied := 0
	tt := open(t, 500, 300, func() {
		PackageCard(Package{Name: "github.com/egoist/mygo", Version: "v0.5.5", Downloads: 12400, License: "MIT"},
			PackageCardOptions{OnCopy: func() { copied++ }})
	})
	shows(t, tt, "12.4k downloads")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Copy install")
	if tt.Clipboard() != "go get github.com/egoist/mygo@v0.5.5" || copied != 1 {
		t.Fatalf("clipboard %q copied %d", tt.Clipboard(), copied)
	}
	uitest.Cues(t, before, sound.Pop)
	rejects(t, `code: PackageCard "x" needs a name, a version and downloads`, func() { PackageCard(Package{Name: "x", Downloads: 1}, PackageCardOptions{}) })
	custom := open(t, 500, 300, func() {
		PackageCard(Package{Name: "pkg", Version: "1.0", Downloads: 5}, PackageCardOptions{Install: "install %s@%s"})
	})
	shows(t, custom, "install pkg@1.0")
}

func newHistory(lines ...REPLLine) *ui.Signal[[]REPLLine] {
	return ui.NewSignalFunc(lines, slices.Equal[[]REPLLine])
}

func TestREPLStaleDraft(t *testing.T) {
	history, draft := newHistory(), ui.NewSignal("")
	tt := open(t, 500, 400, func() { REPL("REPL", history, draft, REPLOptions{}) })
	uitest.Click(t, tt, "1 + 2 * 3")
	tt.Type("2+2")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := history.Peek(); len(got) != 1 || got[0].In != "2+2" || got[0].Out != "4" {
		t.Fatalf("typed input discarded: %v", got)
	}
}

func TestREPL(t *testing.T) {
	history, draft := newHistory(REPLLine{In: "1+1", Out: "2"}), ui.NewSignal("")
	changed := 0
	tt := open(t, 500, 400, func() { REPL("REPL", history, draft, REPLOptions{}).OnChange(func() { changed++ }) })
	shows(t, tt, "> 1+1", "= 2")
	enter := func(tt *ui.Tester, src string) {
		uitest.Click(t, tt, "1 + 2 * 3")
		tt.Type(src)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
	}
	before := uitest.Baseline()
	enter(tt, "2*(3+4)")
	if got := history.Peek(); len(got) != 2 || got[1].Out != "14" || changed != 2 {
		t.Fatalf("history %v changed %d", got, changed)
	}
	uitest.Cues(t, before, sound.Send)
	for i, step := range []REPLLine{{"1/0", "error: division by zero", true}, {"1.2.3+1", `error: bad number "1.2.3"`, true}, {"0.0000001*2", "2e-07", false}} {
		enter(tt, step.In)
		if got := history.Peek(); len(got) != 3+i || got[2+i] != step {
			t.Fatalf("history %v, want %v last", got, step)
		}
	}
	uitest.Rests(t, tt, "repl")
	outside(t, tt, &changed, func() { draft.Set("8/2") })
	uitest.Click(t, tt, "Run")
	if got := history.Peek(); len(got) != 6 || got[5].Out != "4" || draft.Peek() != "" {
		t.Errorf("history %v draft %q after Run", got, draft.Peek())
	}
	rejects(t, `code: REPL "x" needs a label and bound values`, func() { REPL("x", nil, draft, REPLOptions{}) })

	custom := open(t, 500, 400, func() {
		REPL("REPL", newHistory(), ui.NewSignal(""), REPLOptions{FormatError: func(error) string { return "Erreur personnalisee" }})
	})
	enter(custom, "1/0")
	shows(t, custom, "Erreur personnalisee")
}

func TestBreadcrumbKeepsIdentityAcrossPaths(t *testing.T) {
	parts := ui.NewSignalFunc([]PathPart{{"a", "billing"}, {"b", "internal"}, {"c", "invoice"}}, slices.Equal[[]PathPart])
	at := ui.NewSignal("c")
	tt := open(t, 500, 200, func() { Breadcrumb("Path", parts, at) })
	swapUnderPress(tt, uitest.Find(t, tt, "internal"), func() { parts.Set([]PathPart{{"a", "billing"}, {"c", "invoice"}, {"d", "close.go"}}) })
	if at.Peek() != "c" {
		t.Errorf("a new crumb under the pointer fired: at %q", at.Peek())
	}
}

func TestBreadcrumbBoundsLongParts(t *testing.T) {
	long := strings.Repeat("segment", 20)
	tt := open(t, 340, 300, func() { Breadcrumb("Path", []PathPart{{"a", long}, {"b", "x.go"}}, ui.NewSignal("a")) })
	if r := uitest.Find(t, tt, long); r.X+r.W > 330 {
		t.Errorf("crumb runs to %v past its 330 box", r.X+r.W)
	}
}
