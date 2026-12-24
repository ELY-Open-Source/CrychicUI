package content

import (
	"bytes"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDocTOCMarkerStaysInside(t *testing.T) {
	items, active := list(outline()...), ui.NewSignal("webhooks")
	tt := open(t, func() { DocTOC(items, active, DocTOCOptions{}) }, 400, 400)
	accents := func(from, to int) (n int) {
		img := tt.Image()
		for y := from; y < to && y < img.Bounds().Dy(); y++ {
			for x := 8; x < 16; x++ {
				p := img.RGBAAt(x, y)
				if int(p.B) > int(p.R)+60 && int(p.B) > int(p.G)+30 {
					n++
				}
			}
		}
		return n
	}
	if at := uitest.Find(t, tt, "Webhooks"); accents(int(at.Y), int(at.Y+at.H)) == 0 {
		t.Fatal("no marker beside the active heading")
	}
	active.Set("install")
	items.Set(outline()[:2])
	tt.Frame()
	tt.Advance(16 * time.Millisecond)
	r := uitest.Find(t, tt, "Install")
	if n := accents(int(r.Y+r.H)+2, int(r.Y+r.H)+150); n > 0 {
		t.Errorf("marker paints %d pixels below the outline", n)
	}
	uitest.Settles(t, tt, "the marker")
	if at := uitest.Find(t, tt, "Install"); accents(int(at.Y), int(at.Y+at.H)) == 0 {
		t.Error("the marker did not follow the signal")
	}
}

func TestMarkdownBodyKeepsFocus(t *testing.T) {
	title := ui.NewSignal("")
	tt := open(t, func() { Markdown("```go\nvar a = 1\n```", MarkdownOptions{Title: title.Get}) }, 480, 400)
	uitest.Click(t, tt, "Copy")
	if !tt.Focused("Copy code") {
		t.Fatal("the code copy button did not take the focus")
	}
	title.Set("README.md")
	tt.Frame()
	shows(t, tt, "README.md")
	if !tt.Focused("Copy code") {
		t.Error("the code copy button lost focus when the bar appeared")
	}
	panics(t, `content: Markdown "README.md" needs text`, func() { Markdown(" ", MarkdownOptions{Title: fixed("README.md")}) })
}

func TestDocCodeTabsCopyFollowsSample(t *testing.T) {
	samples := []CodeSample{{ID: "go", Name: "Go", Lang: "go", Code: "var a = 1"}, {ID: "js", Name: "JS", Lang: "javascript", Code: "let a = 1"}}
	tt := open(t, func() { DocCodeTabs(samples, ui.NewSignal("go"), DocCodeTabsOptions{}) }, 520, 300)
	uitest.Click(t, tt, "Copy code")
	uitest.Click(t, tt, "JS")
	tt.Advance(300 * time.Millisecond)
	b := uitest.Find(t, tt, "Copy code")
	now := pixels(tt, b)
	tt.Advance(3 * time.Second)
	if !bytes.Equal(now, pixels(tt, b)) {
		t.Error("the button still shows Go's copy check over JS")
	}
}

func TestCompoundCopyFits(t *testing.T) {
	tt := uitest.Open(t, within(320, func() {
		ReadingTime(1611, ReadingTimeOptions{Progress: fixed(0.4), Read: "Approximate reading time %d minutes", Left: "About %d minutes still to go"})
	}), 480, 200)
	uitest.Rests(t, tt, "the texts")
	// A 480 window, so overflow past 320 is not clipped.
	inside(t, "read", uitest.Find(t, tt, "Approximate reading time 8 minutes"), 0, 320)
	inside(t, "left", uitest.Find(t, tt, "About 5 minutes still to go"), 0, 320)
	o := WasHelpfulOptions{Yes: "Yes, it answered my question", No: "No, something is missing here"}
	tt = uitest.Open(t, within(320, func() { WasHelpful(ui.NewSignal(Unrated), o) }), 480, 400)
	uitest.Settles(t, tt, "arrival")
	// Card padding is 16 DIPs.
	inside(t, "yes", uitest.Find(t, tt, o.Yes), 0, 320-16)
	inside(t, "no", uitest.Find(t, tt, o.No), 0, 320-16)
}

func TestAnotherSpacing(t *testing.T) {
	var c *ui.Context
	tt := uitest.Open(t, uitest.Padded(func() {
		c = ui.Current()
		ui.Column().Style(s.Width(400)).Children(func() {
			DocTOC(outline(), ui.NewSignal("overview"), DocTOCOptions{})
			Admonition(Tip, "Load by cone", "Group pieces.", AdmonitionOptions{})
			DocSidebar(sections(), ui.NewSignal("quick"))
		})
	}), 460, 900)
	uitest.Settles(t, tt, "arrival")
	// Places are taken from the texts, which keep their size.
	gaps := func() [3]float32 {
		at := func(name string) ui.Rect { return uitest.Find(t, tt, name) }
		return [3]float32{at("Install").Y - at("Overview").Y, at("Install").H, at("Kilns").Y - at("Quickstart").Y}
	}
	was := gaps()
	th := *c.Theme()
	th.Spacing = 6
	c.SetTheme(&th)
	tt.Frame()
	uitest.Rests(t, tt, "the new spacing")
	now := gaps()
	if was[0] != 28 || now[0] != 42 || was[1] != 28 || now[1] != 42 || now[2] <= was[2] {
		t.Errorf("at spacing 4 %v, at 6 %v", was, now)
	}
}

func TestHoverLightsEdgeAndFill(t *testing.T) {
	pages := []Page{{"a", "One"}, {"b", "Two"}}
	tt := uitest.Open(t, within(480, func() { PrevNext(pages, ui.NewSignal("a"), PrevNextOptions{}) }), 480, 200)
	uitest.Rests(t, tt, "the links")
	var r ui.Rect
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == "Two" {
			r = a.Bounds
		}
	}
	edge := ui.Rect{X: r.X + r.W/2, Y: r.Y, W: 4, H: 1}
	fill := ui.Rect{X: r.X + r.W/3, Y: r.Y + 4, W: 4, H: 4}
	before := [2][]byte{pixels(tt, edge), pixels(tt, fill)}
	if err := tt.Hover("Two"); err != nil {
		t.Fatal(err)
	}
	uitest.Rests(t, tt, "the hover")
	if bytes.Equal(before[0], pixels(tt, edge)) || bytes.Equal(before[1], pixels(tt, fill)) {
		t.Error("hover must light both edge and fill")
	}
}

func TestDocSidebarFoldsByKey(t *testing.T) {
	changes := new(int)
	tt := open(t, func() { changes = edits(DocSidebar(sections(), ui.NewSignal("quick"))) }, 400, 500)
	// Every header and shown page is a tab stop.
	for _, name := range []string{"Getting started", "Introduction", "Quickstart", "Kilns"} {
		tt.Key(0, ui.KeyTab)
		if !tt.Focused(name) {
			t.Fatalf("Tab did not reach %q", name)
		}
	}
	tt.Key(0, ui.KeyEnter)
	uitest.Settles(t, tt, "the fold")
	shows(t, tt, "Firing logs")
	changed(t, changes, 1)
	tt.Key(0, ui.KeyEnter)
	uitest.Settles(t, tt, "the fold back")
	lacks(t, tt, "Firing logs")
	changed(t, changes, 2)
}

func TestFollowedListsEmpty(t *testing.T) {
	heads, active := list(outline()...), ui.NewSignal("book")
	tree, page := list(sections()...), ui.NewSignal("quick")
	names, current := list(versions()...), ui.NewSignal("32")
	tt := open(t, func() {
		DocTOC(heads, active, DocTOCOptions{})
		DocSidebar(tree, page)
		VersionSelect(names, current, VersionSelectOptions{})
	}, 400, 700)
	heads.Set(nil)
	tree.Set(nil)
	names.Set(nil)
	tt.Frame()
	uitest.Rests(t, tt, "the empty lists")
	tt.Image()
	lacks(t, tt, "Overview", "Getting started", "Quickstart")
	shows(t, tt, "On this page", "v3.2")
	heads.Set(outline())
	tree.Set(sections())
	names.Set(versions())
	tt.Frame()
	uitest.Rests(t, tt, "the lists back")
	shows(t, tt, "Overview", "Getting started", "Quickstart", "v3.2")
	checked(t, tt, "Book a kiln", true)
	panics(t, `content: DocTOC "On this page" needs headings and an active one`, func() { DocTOC(list[Heading](), active, DocTOCOptions{}) })
	panics(t, "content: DocSidebar needs sections and a current page among them", func() { DocSidebar(list[DocSection](), page) })
	panics(t, `content: VersionSelect "Docs version" needs a current version and at most one latest`, func() {
		VersionSelect([]DocVersion{}, current, VersionSelectOptions{})
	})
}
