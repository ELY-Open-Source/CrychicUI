package gallery

import (
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/content"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var contentEntries = []Entry{
	{ID: 1431, Name: "Article", Category: "content", Summary: "Title, byline, body.", Demo: demoContentArticle},
	{ID: 1432, Name: "DocTOC", Category: "content", Summary: "Page outline with scroll marker; cue Select.", Demo: demoContentDocTOC},
	{ID: 1433, Name: "DocSidebar", Category: "content", Summary: "Doc sections tree; cue Select.", Demo: demoContentDocSidebar},
	{ID: 1434, Name: "Admonition", Category: "content", Summary: "Note, tip, warning blocks.", Demo: demoContentAdmonition},
	{ID: 1435, Name: "DocSteps", Category: "content", Summary: "Numbered steps with lines.", Demo: demoContentDocSteps},
	{ID: 1436, Name: "DocCodeTabs", Category: "content", Summary: "Language tabs for code; cue Select.", Demo: demoContentDocCodeTabs},
	{ID: 1437, Name: "APIRow", Category: "content", Summary: "Method, path, description.", Demo: demoContentAPIRow},
	{ID: 1438, Name: "PropTable", Category: "content", Summary: "Props with types and defaults.", Demo: demoContentPropTable},
	{ID: 1439, Name: "Markdown", Category: "content", Summary: "Styled markdown view.", Demo: demoContentMarkdown},
	{ID: 1440, Name: "Footnotes", Category: "content", Summary: "Notes list with back links; cue Tap.", Demo: demoContentFootnotes},
	{ID: 1441, Name: "Glossary", Category: "content", Summary: "Terms by letter.", Demo: demoContentGlossary},
	{ID: 1442, Name: "DocSearch", Category: "content", Summary: "Search with grouped results; cue Select.", Demo: demoContentDocSearch},
	{ID: 1443, Name: "PrevNext", Category: "content", Summary: "Previous and next pages; cue Tap.", Demo: demoContentPrevNext},
}

func init() { register(contentEntries...) }

// docDay is a date in October 2026.
func docDay(d int) time.Time { return time.Date(2026, 10, d, 9, 0, 0, 0, time.UTC) }

func demoContentArticle(log func(string)) {
	ui.Column().Style(s.Width(480)).Children(func() {
		content.Article("Firing schedules for cone 6 glazes", []string{
			"A slow cool after peak temperature grows crystals in matte glazes and keeps glossy ones clear.",
			"Start with the default schedule, log what comes out of the kiln, and adjust the hold in ten-minute steps.",
		}, content.ArticleOptions{Author: "Priya Nair", Role: "Ceramicist", Tag: "Guides", Cover: productShots()[5], Date: docDay(14), Minutes: 7})
	})
}

func demoContentDocTOC(log func(string)) {
	active := ui.NewSignal("overview")
	items := []content.Heading{
		{ID: "overview", Title: "Overview"}, {ID: "install", Title: "Install the CLI"}, {ID: "authenticate", Title: "Authenticate", Depth: 1},
		{ID: "book", Title: "Book a kiln"}, {ID: "webhooks", Title: "Webhooks"}, {ID: "retries", Title: "Retries", Depth: 1},
	}
	ui.Column().Style(s.Width(320)).Children(func() {
		content.DocTOC(items, active, content.DocTOCOptions{}).OnChange(func() {
			log(fmt.Sprintf("active %d", slices.IndexFunc(items, func(h content.Heading) bool { return h.ID == active.Peek() })))
		})
	})
}

func demoContentDocSidebar(log func(string)) {
	current, was := ui.NewSignal("quickstart"), "quickstart"
	sections := []content.DocSection{
		{ID: "start", Title: "Getting started", Icon: "rocket", Pages: []content.Page{{ID: "introduction", Title: "Introduction"},
			{ID: "quickstart", Title: "Quickstart"}, {ID: "setup", Title: "Studio setup"}}},
		{ID: "kilns", Title: "Kilns", Icon: "flame", Pages: []content.Page{{ID: "book", Title: "Book a kiln"},
			{ID: "logs", Title: "Firing logs"}, {ID: "shelves", Title: "Shelf maps"}}},
		{ID: "api", Title: "API", Icon: "code", Pages: []content.Page{{ID: "authentication", Title: "Authentication"},
			{ID: "webhooks", Title: "Webhooks"}, {ID: "limits", Title: "Rate limits"}}},
	}
	ui.Column().Style(s.Width(320)).Children(func() {
		content.DocSidebar(sections, current).OnChange(func() {
			if current.Peek() == was {
				log("section toggled")
				return
			}
			was = current.Peek()
			for _, d := range sections {
				for _, p := range d.Pages {
					if p.ID == was {
						log("page " + p.Title)
					}
				}
			}
		})
	})
}

func demoContentAdmonition(log func(string)) {
	ui.Column().Style(s.Width(480), s.Gap(12)).Children(func() {
		content.Admonition(content.Note, "", "Bookings lock 24 hours before a firing starts.", content.AdmonitionOptions{})
		content.Admonition(content.Tip, "Load by cone", "Group pieces by cone so one firing serves the whole shelf.", content.AdmonitionOptions{})
		content.Admonition(content.Warning, "", "Unwaxed feet fuse to the shelf. Check every piece before loading.", content.AdmonitionOptions{})
		content.Admonition(content.Danger, "Never open a hot kiln", "Wait until the controller reads below 150°F.", content.AdmonitionOptions{})
	})
}

func demoContentDocSteps(log func(string)) {
	ui.Column().Style(s.Width(480)).Children(func() {
		content.DocSteps([]content.DocStep{
			{ID: "install", Title: "Install the CLI", Text: "brew install glaze, or download it from the releases page."},
			{ID: "sign-in", Title: "Sign in", Text: "glaze login opens your browser and stores a token."},
			{ID: "studio", Title: "Pick a studio", Text: "glaze use riverbend sets the studio for later commands."},
			{ID: "book", Title: "Book your first firing", Text: "glaze book kiln-2 --cone 6 --date friday"},
		})
	})
}

func demoContentDocCodeTabs(log func(string)) {
	picked := ui.NewSignal("curl")
	samples := []content.CodeSample{
		{ID: "curl", Name: "cURL", Lang: "bash", Code: "curl -X POST https://api.glaze.studio/v1/kilns/kiln-2/bookings \\\n  -H \"Authorization: Bearer $GLAZE_TOKEN\" \\\n  -d cone=6 -d date=2026-10-30"},
		{ID: "go", Name: "Go", Lang: "go", Code: "b, err := client.Bookings.Create(ctx, glaze.Booking{\n\tKiln: \"kiln-2\",\n\tCone: \"6\",\n})\nif err != nil {\n\treturn err\n}"},
		{ID: "javascript", Name: "JavaScript", Lang: "javascript", Code: "const booking = await glaze.bookings.create({\n  kiln: \"kiln-2\",\n  cone: \"6\",\n});"},
	}
	ui.Column().Style(s.Width(520)).Children(func() {
		content.DocCodeTabs(samples, picked, content.DocCodeTabsOptions{OnCopy: func() { log("copied") }}).OnChange(func() {
			log(fmt.Sprintf("tab %d", slices.IndexFunc(samples, func(c content.CodeSample) bool { return c.ID == picked.Peek() })))
		})
	})
}

func demoContentAPIRow(log func(string)) {
	ui.Column().Style(s.Width(520), s.Gap(8)).Children(func() {
		content.APIRow("GET", "/v1/kilns", "List the studio's kilns and their next free slot.", content.APIRowOptions{})
		content.APIRow("POST", "/v1/kilns/{id}/bookings", "Book shelf space in a firing.", content.APIRowOptions{})
		content.APIRow("PATCH", "/v1/bookings/{id}", "Change a booking's cone or shelf count.", content.APIRowOptions{})
		content.APIRow("DELETE", "/v1/bookings/{id}", "Cancel a booking before it locks.", content.APIRowOptions{})
		content.APIRow("GET", "/v1/shelves", "Use /v1/kilns/{id}/shelves.", content.APIRowOptions{Deprecated: true})
	})
}

func demoContentPropTable(log func(string)) {
	ui.Column().Style(s.Width(480)).Children(func() {
		content.PropTable([]content.Prop{
			{ID: "kiln", Name: "kiln", Type: "string", Text: "The kiln to book, as kiln-2.", Required: true},
			{ID: "cone", Name: "cone", Type: "string", Default: "\"6\"", Text: "Target cone of the firing."},
			{ID: "date", Name: "date", Type: "time.Time", Text: "The firing's start; it locks a day before.", Required: true},
			{ID: "shelves", Name: "shelves", Type: "int", Default: "1", Text: "Shelves to hold, 1 to 4."},
			{ID: "notify", Name: "notify", Type: "bool", Default: "true", Text: "Text the member when the kiln cools."},
		}, content.PropTableOptions{Title: "BookingRequest"})
	})
}

func demoContentMarkdown(log func(string)) {
	ui.Column().Style(s.Width(480)).Children(func() {
		content.Markdown("## Glaze CLI\n\nBook kilns and read firing logs from your terminal.\n\n"+
			"- `glaze book` holds shelf space\n- `glaze logs` shows the last firing\n- `glaze members` lists who is waiting\n\n"+
			"> Bookings lock **24 hours** before a firing.\n\n```bash\nglaze book kiln-2 --cone 6\n```\n",
			content.MarkdownOptions{Title: func() string { return "README.md" }})
	})
}

func demoContentFootnotes(log func(string)) {
	back := ui.NewSignal("")
	notes := []content.Footnote{
		{ID: "cone", Text: "Cone 6 is about 2232°F at a heating rate of 108°F an hour."},
		{ID: "oxidation", Text: "Oxidation firings leave iron speckles brown; reduction turns them blue-grey."},
		{ID: "hold", Text: "Most studios hold for 10 minutes at peak; see Firing logs."},
	}
	ui.Column().Style(s.Width(480)).Children(func() {
		content.Footnotes(notes, back, content.FootnotesOptions{}).OnChange(func() {
			log(fmt.Sprintf("back %d", slices.IndexFunc(notes, func(n content.Footnote) bool { return n.ID == back.Peek() })))
		})
	})
}

func demoContentGlossary(log func(string)) {
	ui.Column().Style(s.Width(480)).Children(func() {
		content.Glossary([]content.Term{
			{ID: "greenware", Word: "Greenware", Meaning: "Clay that is shaped but not yet fired."},
			{ID: "bisque", Word: "Bisque", Meaning: "Ware after its first, low firing; porous and ready for glaze."},
			{ID: "cone", Word: "Cone", Meaning: "A ceramic pyramid that bends at a set heat; names firing temperatures."},
			{ID: "bone-dry", Word: "Bone dry", Meaning: "Clay with no water left to lose; ready for the bisque firing."},
			{ID: "wedging", Word: "Wedging", Meaning: "Kneading clay to drive out air before throwing."},
		}, content.GlossaryOptions{})
	})
}

func demoContentDocSearch(log func(string)) {
	query, picked, was := ui.NewSignal(""), ui.NewSignal(""), ""
	pages := []content.DocPage{
		{ID: "book", Section: "Guides", Title: "Book a kiln", Text: "Hold shelf space in a firing."},
		{ID: "logs", Section: "Guides", Title: "Firing logs", Text: "Read temperatures and holds from past firings."},
		{ID: "shelves", Section: "Guides", Title: "Shelf maps", Text: "See which member's work sits where."},
		{ID: "webhooks", Section: "API", Title: "Webhooks", Text: "Get a POST when a firing starts or cools."},
		{ID: "limits", Section: "API", Title: "Rate limits", Text: "1,000 requests an hour per token."},
	}
	ui.Column().Style(s.Width(480)).Children(func() {
		content.DocSearch(query, pages, picked, content.DocSearchOptions{}).OnChange(func() {
			if picked.Peek() == was {
				log(fmt.Sprintf("query %d runes", utf8.RuneCountInString(query.Peek())))
				return
			}
			was = picked.Peek()
			log("picked " + pages[slices.IndexFunc(pages, func(p content.DocPage) bool { return p.ID == was })].Title)
		})
	})
}

func demoContentPrevNext(log func(string)) {
	current := ui.NewSignal("setup")
	pages := []content.Page{{ID: "quickstart", Title: "Quickstart"}, {ID: "setup", Title: "Studio setup"}, {ID: "book", Title: "Book a kiln"},
		{ID: "logs", Title: "Firing logs"}}
	ui.Column().Style(s.Width(480)).Children(func() {
		content.PrevNext(pages, current, content.PrevNextOptions{}).OnChange(func() {
			log("page " + pages[slices.IndexFunc(pages, func(p content.Page) bool { return p.ID == current.Peek() })].Title)
		})
	})
}
