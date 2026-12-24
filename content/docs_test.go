package content

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestArticleMetaFits(t *testing.T) {
	o := ArticleOptions{Author: "Aleksandra Papadopoulos", Role: "Senior ceramicist and kiln technician at Riverbend Clay",
		Date: time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC), Minutes: 7, Read: "Approximate reading time: about %d minutes"}
	tt := uitest.Open(t, within(320, func() { Article("Cone 6", []string{"A slow cool grows crystals."}, o) }), 320, 600)
	uitest.Settles(t, tt, "arrival")
	// Card padding is 24 DIPs.
	for _, s := range []string{o.Role, "Oct 14, 2026", "Approximate reading time: about 7 minutes"} {
		inside(t, s, uitest.Find(t, tt, s), 0, 320-24)
	}
	panics(t, `content: Article "Cone 6" has a blank paragraph`, func() { Article("Cone 6", []string{" "}, ArticleOptions{Author: "Maya"}) })
	panics(t, `content: Article "Cone 6" needs an author, paragraphs and 0 to 600 minutes`, func() { Article("Cone 6", []string{"x"}, ArticleOptions{}) })
}

func outline() []Heading {
	return []Heading{{ID: "overview", Title: "Overview"}, {ID: "install", Title: "Install"}, {ID: "sign-in", Title: "Sign in", Depth: 1},
		{ID: "book", Title: "Book a kiln"}, {ID: "webhooks", Title: "Webhooks"}}
}

func TestDocTOCPicks(t *testing.T) {
	active, changes := ui.NewSignal("overview"), new(int)
	tt := open(t, func() { changes = edits(DocTOC(outline(), active, DocTOCOptions{})) }, 400, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Book a kiln")
	keeps(t, "active", active, "book")
	changed(t, changes, 1)
	uitest.Settles(t, tt, "the marker")
	uitest.Click(t, tt, "Book a kiln")
	uitest.Cues(t, before, sound.Select)
	changed(t, changes, 1)
	const bad = `content: DocTOC "On this page" needs headings and an active one`
	panics(t, `content: DocTOC heading "A" needs depth 0 to 2`, func() { DocTOC([]Heading{{ID: "a", Title: "A", Depth: 3}}, ui.NewSignal("a"), DocTOCOptions{}) })
	panics(t, bad, func() { DocTOC(outline(), ui.NewSignal("none"), DocTOCOptions{}) })
	panics(t, bad, func() { DocTOC([]Heading{}, ui.NewSignal(""), DocTOCOptions{}) })
	panics(t, bad, func() { DocTOC(outline(), nil, DocTOCOptions{}) })
	panics(t, `content: DocTOC item "A" is blank or repeated`, func() {
		DocTOC([]Heading{{ID: "a", Title: "A"}, {ID: "b", Title: "A"}}, ui.NewSignal("a"), DocTOCOptions{})
	})
	panics(t, `content: DocTOC item "a" is blank or repeated`, func() {
		DocTOC([]Heading{{ID: "a", Title: "A"}, {ID: "a", Title: "B"}}, ui.NewSignal("a"), DocTOCOptions{})
	})
	refuses(t, tt, bad, func() { active.Set("none") })
}

func TestDocTOCReorder(t *testing.T) {
	items, active := list(outline()...), ui.NewSignal("overview")
	tt := open(t, func() { DocTOC(items, active, DocTOCOptions{}) }, 400, 400)
	swapUnderPress(t, tt, "Book a kiln", func() {
		now := outline()
		now[3], now[4] = now[4], now[3]
		items.Set(now)
	})
	keeps(t, "a reorder under the pointer: active", active, "overview")
}

func sections() []DocSection {
	return []DocSection{
		{ID: "start", Title: "Getting started", Icon: "rocket", Pages: []Page{{"intro", "Introduction"}, {"quick", "Quickstart"}}},
		{ID: "kilns", Title: "Kilns", Icon: "flame", Pages: []Page{{"book", "Book a kiln"}, {"logs", "Firing logs"}}},
	}
}

func TestDocSidebarOpensAndPicks(t *testing.T) {
	current, changes := ui.NewSignal("quick"), new(int)
	tt := open(t, func() { changes = edits(DocSidebar(sections(), current)) }, 400, 500)
	if r, ok := tt.Find("Firing logs"); ok && r.H > 0 {
		t.Errorf("a closed section shows its pages: %v", r)
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Kilns")
	uitest.Settles(t, tt, "the fold")
	uitest.Click(t, tt, "Firing logs")
	uitest.Click(t, tt, "Firing logs")
	uitest.Cues(t, before, sound.Toggle, sound.Select)
	keeps(t, "current", current, "logs")
	// The fold and the pick each report.
	changed(t, changes, 2)
	const bad = "content: DocSidebar needs sections and a current page among them"
	panics(t, bad, func() { DocSidebar(sections(), ui.NewSignal("nope")) })
	panics(t, bad, func() { DocSidebar([]DocSection{}, ui.NewSignal("")) })
	panics(t, bad, func() { DocSidebar(sections(), nil) })
	panics(t, `content: DocSidebar section "X" needs an icon and pages`, func() { DocSidebar([]DocSection{{ID: "x", Title: "X", Icon: "flame"}}, ui.NewSignal("a")) })
	panics(t, `content: DocSidebar item "A" is blank or repeated`, func() {
		DocSidebar([]DocSection{{ID: "x", Title: "X", Icon: "flame", Pages: []Page{{"a", "A"}}}, {ID: "y", Title: "Y", Icon: "flame", Pages: []Page{{"b", "A"}}}},
			ui.NewSignal("a"))
	})
	refuses(t, tt, bad, func() { current.Set("nope") })
}

func TestDocSidebarFollows(t *testing.T) {
	current, items := ui.NewSignal("quick"), list(sections()...)
	tt := open(t, func() { DocSidebar(items, current) }, 400, 500)
	checked(t, tt, "Quickstart", true)
	redraws(t, tt, "the current page", uitest.Find(t, tt, "Introduction"), func() { current.Set("intro") })
	checked(t, tt, "Quickstart", false)
	checked(t, tt, "Introduction", true)
	next := sections()
	next[0].Title, next[0].Pages = "Basics", append(next[0].Pages, Page{"setup", "Studio setup"})
	items.Set(next)
	tt.Frame()
	uitest.Rests(t, tt, "the new page")
	shows(t, tt, "Basics", "Studio setup")
	a, b := uitest.Find(t, tt, "Introduction"), uitest.Find(t, tt, "Studio setup")
	if k := uitest.Find(t, tt, "Kilns"); b.Y <= a.Y || k.Y < b.Y+b.H {
		t.Errorf("pages at %v and %v, the next section at %v", a, b, k)
	}
}

func TestAdmonitionTitles(t *testing.T) {
	tt := open(t, func() {
		Admonition(Warning, "", "Wax the feet.", AdmonitionOptions{})
		Admonition(Tip, "", "Load by cone.", AdmonitionOptions{Kinds: [4]string{"", "Hint"}})
	}, 400, 400)
	shows(t, tt, "Warning", "Hint")
	panics(t, `content: Admonition "" needs a known kind and text`, func() { Admonition(9, "", "x", AdmonitionOptions{}) })
}

func TestDocStepsNumbers(t *testing.T) {
	tt := open(t, func() {
		DocSteps([]DocStep{{ID: "a", Title: "Install"}, {ID: "b", Title: "Sign in"}, {ID: "c", Title: "Book"}})
	}, 400, 400)
	shows(t, tt, "1", "2", "3")
	panics(t, "content: DocSteps needs 1 to 20 steps, got 0", func() { DocSteps(nil) })
	panics(t, "content: DocSteps needs 1 to 20 steps, got 21", func() { DocSteps(slices.Repeat([]DocStep{{Title: "Wedge"}}, 21)) })
	panics(t, "content: DocSteps step needs a title", func() { DocSteps([]DocStep{{Title: " "}}) })
	panics(t, `content: DocSteps item "a" is blank or repeated`, func() { DocSteps([]DocStep{{ID: "a", Title: "A"}, {ID: "a", Title: "B"}}) })
}

func samples() []CodeSample {
	return []CodeSample{{ID: "curl", Name: "cURL", Lang: "bash", Code: "curl -X POST /v1/bookings"},
		{ID: "go", Name: "Go", Lang: "go", Code: "client.Bookings.Create(ctx)"}}
}

func TestDocCodeTabsSwitchAndCopy(t *testing.T) {
	all, picked, changes, copies := samples(), ui.NewSignal("curl"), new(int), 0
	tt := open(t, func() {
		changes = edits(DocCodeTabs(all, picked, DocCodeTabsOptions{OnCopy: func() { copies++ }}))
	}, 520, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Go")
	uitest.Click(t, tt, "Go")
	uitest.Cues(t, before, sound.Select)
	uitest.Settles(t, tt, "the code")
	uitest.Click(t, tt, "Copy code")
	keeps(t, "picked", picked, "go")
	changed(t, changes, 1)
	if tt.Clipboard() != all[1].Code || copies != 1 {
		t.Errorf("copied %q, %d copies reported", tt.Clipboard(), copies)
	}
	picked.Set("curl")
	tt.Frame()
	uitest.Settles(t, tt, "the code set from outside")
	shows(t, tt, all[0].Code)
	lacks(t, tt, all[1].Code)
	changed(t, changes, 1)
	const bad = "content: DocCodeTabs needs samples and a picked one"
	panics(t, `content: DocCodeTabs item "cURL" is blank or repeated`, func() {
		DocCodeTabs([]CodeSample{all[0], all[0]}, ui.NewSignal("curl"), DocCodeTabsOptions{})
	})
	panics(t, bad, func() { DocCodeTabs(all, ui.NewSignal("none"), DocCodeTabsOptions{}) })
	panics(t, bad, func() { DocCodeTabs(nil, ui.NewSignal(""), DocCodeTabsOptions{}) })
	panics(t, `content: DocCodeTabs sample "Go" needs code`, func() { DocCodeTabs([]CodeSample{{Name: "Go"}}, ui.NewSignal(""), DocCodeTabsOptions{}) })
	refuses(t, tt, bad, func() { picked.Set("none") })
}

func TestAPIRowAndPropTable(t *testing.T) {
	tt := open(t, func() {
		APIRow("get", "/v1/shelves", "Old route.", APIRowOptions{Deprecated: true})
		PropTable([]Prop{{ID: "shelves", Name: "shelves", Type: "int", Default: "1"}, {ID: "kiln", Name: "kiln", Type: "string", Required: true}}, PropTableOptions{})
	}, 520, 600)
	shows(t, tt, "GET", "/v1/shelves", "Deprecated", "Default: 1", "Required", "2")
	panics(t, `content: APIRow "v1" needs a method and a path starting with /`, func() { APIRow("GET", "v1", "", APIRowOptions{}) })
	panics(t, `content: PropTable prop "a" needs a type`, func() { PropTable([]Prop{{Name: "a"}}, PropTableOptions{}) })
	panics(t, `content: PropTable item "a" is blank or repeated`, func() {
		PropTable([]Prop{{ID: "a", Name: "a", Type: "int"}, {ID: "b", Name: "a", Type: "int"}}, PropTableOptions{})
	})
}

func TestMarkdownRenders(t *testing.T) {
	src := ui.NewSignal("## Glaze CLI\n\nBook kilns.")
	tt := open(t, func() { Markdown(src, MarkdownOptions{Title: fixed("README.md")}) }, 480, 400)
	shows(t, tt, "README.md")
	if !tt.HasText("Glaze CLI") {
		t.Errorf("texts: %q", tt.Texts())
	}
	src.Set("## Kiln CLI")
	tt.Frame()
	if !tt.HasText("Kiln CLI") || tt.HasText("Book kilns.") {
		t.Errorf("new text shows as %q", tt.Texts())
	}
	panics(t, `content: Markdown "" needs text`, func() { Markdown("  ", MarkdownOptions{}) })
	refuses(t, tt, `content: Markdown "README.md" needs text`, func() { src.Set(" ") })
}

func TestFootnotesBackReportsEachClick(t *testing.T) {
	back, changes := ui.NewSignal(""), new(int)
	tt := open(t, func() {
		changes = edits(Footnotes([]Footnote{{"cone", "Cone 6 is 2232°F."}, {"oxidation", "Oxidation leaves speckles brown."}}, back, FootnotesOptions{}))
	}, 480, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Back to reference 2")
	uitest.Click(t, tt, "Back to reference 2")
	uitest.Cues(t, before, sound.Tap, sound.Tap)
	keeps(t, "back", back, "oxidation")
	changed(t, changes, 2)
	panics(t, `content: Footnotes "Notes" note 2 is blank`, func() { Footnotes([]Footnote{{"a", "a"}, {"b", ""}}, back, FootnotesOptions{}) })
	panics(t, `content: Footnotes "Notes" needs notes and a back index`, func() { Footnotes([]Footnote{{"a", "a"}}, nil, FootnotesOptions{}) })
}

func TestGlossaryGroupsByLetter(t *testing.T) {
	terms := []Term{{ID: "irmak", Word: "ırmak glaze", Meaning: "A Turkish river glaze."}, {ID: "iron", Word: "Iron red", Meaning: "A red from iron."},
		{ID: "irene", Word: "Irene's slip", Meaning: "A house slip."}, {ID: "3d", Word: "3D printing", Meaning: "Clay printed in layers."}}
	tt := open(t, func() { Glossary(terms, GlossaryOptions{}) }, 480, 800)
	n := 0
	for _, s := range tt.Texts() {
		if s == "I" {
			n++
		}
	}
	// One letter chip and one heading.
	if n != 2 || !tt.HasExactText("#") {
		t.Errorf("letter I shows %d times, texts %q", n, tt.Texts())
	}
	// As text ırmak follows zinc; its group is I.
	pair := []Term{{ID: "zinc", Word: "Zinc white", Meaning: "A matte glaze."}, {ID: "irmak", Word: "ırmak glaze", Meaning: "A river glaze."}}
	tt = open(t, func() { Glossary(pair, GlossaryOptions{}) }, 480, 600)
	if i, z := uitest.Find(t, tt, "ırmak glaze"), uitest.Find(t, tt, "Zinc white"); i.Y > z.Y {
		t.Errorf("group I sits below group Z: %v, %v", i, z)
	}
	panics(t, `content: Glossary term "Slip" needs a meaning`, func() { Glossary([]Term{{Word: "Slip"}}, GlossaryOptions{}) })
	panics(t, `content: Glossary item "Slip" is blank or repeated`, func() { Glossary([]Term{{"a", "Slip", "a"}, {"b", "Slip", "b"}}, GlossaryOptions{}) })
	panics(t, `content: Glossary "Glossary" needs terms`, func() { Glossary(nil, GlossaryOptions{}) })
}

func docPages() []DocPage {
	return []DocPage{{ID: "logs", Section: "Guides", Title: "Firing logs", Text: "Temperatures."},
		{ID: "hooks", Section: "API", Title: "Webhooks", Text: "A POST when a firing cools."}}
}

func TestDocSearchFiltersAndPicks(t *testing.T) {
	query, picked, changes := ui.NewSignal(""), ui.NewSignal(""), new(int)
	tt := open(t, func() { changes = edits(DocSearch(query, docPages(), picked, DocSearchOptions{})) }, 480, 500)
	uitest.Click(t, tt, "Search docs")
	tt.Type("hook")
	uitest.Rests(t, tt, "the hits")
	if tt.HasText("Firing logs") || !tt.HasText("Webhooks") {
		t.Errorf("query %q, texts %q", query.Peek(), tt.Texts())
	}
	changed(t, changes, 1)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Webhooks")
	uitest.Click(t, tt, "Webhooks")
	uitest.Cues(t, before, sound.Select)
	keeps(t, "picked", picked, "hooks")
	changed(t, changes, 2)
	uitest.Click(t, tt, "Search docs")
	tt.Type("zzz")
	uitest.Rests(t, tt, "no hits")
	shows(t, tt, "No pages match")
	panics(t, `content: DocSearch page "A" needs a section`, func() {
		DocSearch(ui.NewSignal(""), []DocPage{{Title: "A"}}, ui.NewSignal(""), DocSearchOptions{})
	})
	panics(t, "content: DocSearch needs a query and a picked page", func() { DocSearch(nil, docPages(), picked, DocSearchOptions{}) })
	panics(t, "content: DocSearch requires non-nil pages", func() {
		DocSearch(query, (func() []DocPage)(nil), picked, DocSearchOptions{})
	})
}

func TestDocSearchFollows(t *testing.T) {
	query, picked, pages := ui.NewSignal(""), ui.NewSignal(""), list(docPages()...)
	tt := open(t, func() { DocSearch(query, pages, picked, DocSearchOptions{}) }, 480, 500)
	redraws(t, tt, "the picked page", uitest.Find(t, tt, "Webhooks"), func() { picked.Set("hooks") })
	checked(t, tt, "Webhooks", true)
	query.Set("firing")
	tt.Frame()
	uitest.Rests(t, tt, "both hits")
	if !tt.HasText("Firing logs") || !tt.HasText("Webhooks") {
		t.Errorf("text and title both match: %q", tt.Texts())
	}
	pages.Set([]DocPage{{ID: "logs", Section: "Guides", Title: "Firing history"}})
	tt.Frame()
	uitest.Rests(t, tt, "the new pages")
	if !tt.HasText("Firing history") || tt.HasText("Webhooks") || tt.HasText("API") {
		t.Errorf("new pages show as %q", tt.Texts())
	}
}
