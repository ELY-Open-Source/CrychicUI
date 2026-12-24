package chat

import (
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCodeMessage(t *testing.T) {
	code := "fmt.Println(\"hi\")"
	copied := 0
	tt := open(t, func() { CodeMessage("go", code, CodeMessageOptions{OnCopy: func() { copied++ }}) }, 500, 300)
	uitest.Settles(t, tt, "code")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Copy")
	if copied != 1 || tt.Clipboard() != code {
		t.Errorf("copied %d clipboard %q", copied, tt.Clipboard())
	}
	uitest.Cues(t, before, sound.Pop)
	rejects(t, "chat: CodeMessage needs code", func() { CodeMessage("go", "", CodeMessageOptions{}) })
}

func said(text string) func() Message { return fixed(Message{Sender: "Ana", Text: text, At: now}) }

func markdownView(text string) func() {
	return func() { MarkdownMessage(said(text), MarkdownMessageOptions{}) }
}

func TestMarkdownMessage(t *testing.T) {
	m := ui.NewSignal(Message{Sender: "Ana", Text: "**Bold** and `code`", At: now})
	tt := open(t, func() { MarkdownMessage(m.Get, MarkdownMessageOptions{}) }, 500, 300)
	uitest.Settles(t, tt, "markdown")
	joined := strings.Join(tt.Texts(), " ")
	if !strings.Contains(joined, "Bold") || !strings.Contains(joined, "code") || strings.Contains(joined, "**") {
		t.Errorf("texts %q", joined)
	}
	m.Set(Message{Sender: "Ana", Text: "*New* text", At: now})
	tt.Frame()
	if joined = strings.Join(tt.Texts(), " "); !strings.Contains(joined, "New text") {
		t.Errorf("texts %q after a change", joined)
	}
	fenced := open(t, markdownView("```go\nfmt.Println(1)\n```"), 500, 300)
	uitest.Settles(t, fenced, "fenced")
	recent := uitest.Baseline()
	uitest.Click(t, fenced, "Copy")
	if fenced.Clipboard() != "fmt.Println(1)\n" {
		t.Errorf("clipboard %q", fenced.Clipboard())
	}
	uitest.Cues(t, recent, sound.Pop)
	rejects(t, "chat: MarkdownMessage messages need a sender, text and a time", func() {
		MarkdownMessage(fixed(Message{Sender: "a"}), MarkdownMessageOptions{})
	})
}

func TestMarkdownLinks(t *testing.T) {
	linked := open(t, markdownView("[Read docs](https://example.com/docs)"), 500, 300)
	uitest.Settles(t, linked, "linked")
	again := uitest.Baseline()
	linked.ClickAt(uitest.Find(t, linked, "Read docs").Center())
	if got := linked.OpenedURLs(); len(got) != 1 || got[0] != "https://example.com/docs" {
		t.Errorf("opened %v", got)
	}
	uitest.Cues(t, again, sound.Open)
	hd := open(t, markdownView("# See [Read docs](https://example.com/docs)"), 500, 300)
	uitest.Settles(t, hd, "heading")
	fourth := uitest.Baseline()
	r := uitest.Find(t, hd, "See Read docs")
	hd.ClickAt(ui.Point{X: r.X + r.W*0.8, Y: r.Y + r.H/2})
	if got := hd.OpenedURLs(); len(got) != 1 {
		t.Errorf("heading link opened %v", got)
	}
	uitest.Cues(t, fourth, sound.Open)
	var routes []string
	app := open(t, func() {
		MarkdownMessage(said("[Inbox](/inbox)\n\n[Bad](javascript:x)\n\n[Out](//example.com)"),
			MarkdownMessageOptions{OnRoute: func(path string) { routes = append(routes, path) }})
	}, 500, 300)
	uitest.Settles(t, app, "app paths")
	fifth := uitest.Baseline()
	for _, name := range []string{"Inbox", "Bad", "Out"} {
		r := uitest.Find(t, app, name)
		app.ClickAt(ui.Point{X: r.X + 6, Y: r.Y + r.H/2})
	}
	if len(routes) != 1 || routes[0] != "/inbox" || len(app.OpenedURLs()) != 0 {
		t.Errorf("routes %q, opened %q", routes, app.OpenedURLs())
	}
	uitest.Cues(t, fifth, sound.Open)
}

// scrolled shows a message in a short scroll area.
func scrolled(t *testing.T, src string) (*ui.Tester, *ui.ScrollState) {
	t.Helper()
	st := ui.NewScrollState()
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(10)).Children(func() {
			ui.ScrollView().Style(s.Height(150)).TrackScroll(st).Children(markdownView(src))
		})
	}, 400, 300)
	uitest.Settles(t, tt, "message")
	return tt, st
}

func TestMarkdownAnchors(t *testing.T) {
	filler := strings.Repeat("A filler paragraph.\n\n", 20)
	tt, st := scrolled(t, "[Jump to target](#target)\n\n"+filler+"# Target\n")
	before := uitest.Baseline()
	tt.ClickAt(uitest.Find(t, tt, "Jump to target").Center())
	tt.Advance(time.Second)
	if st.Y() <= 0 {
		t.Errorf("anchor did not scroll: Y %v of %v", st.Y(), st.MaxY())
	}
	uitest.Cues(t, before, sound.Open)
	_, st = scrolled(t, "[Jump to target](#target)\n\nBeginning.\n\n"+filler+"# !!!\n\nDestination.\n")
	if st.Y() != 0 {
		t.Errorf("empty slug scrolled without a click: Y %v", st.Y())
	}
	tt, st = scrolled(t, "Go [Jump](#target) now.\n\n# Target\n\n"+filler+filler+"# Target\n")
	line := uitest.Find(t, tt, "Go Jump now.")
	again := uitest.Baseline()
	tt.ClickAt(ui.Point{X: line.X + 30, Y: line.Y + line.H/2})
	tt.Advance(time.Second)
	uitest.Cues(t, again, sound.Open)
	// MyGo scrolls the first heading to the top.
	if first := uitest.Find(t, tt, "Target"); first.Y < 10 || first.Y > 34 {
		t.Errorf("duplicate headings: first at %v, scrolled %v of %v", first.Y, st.Y(), st.MaxY())
	}
}
