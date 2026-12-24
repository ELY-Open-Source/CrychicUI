package gallery

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/content"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var contentEntries2 = []Entry{
	{ID: 1444, Name: "EditLink", Category: "content", Summary: "Edit this page link; cue Tap.", Demo: demoContentEditLink},
	{ID: 1445, Name: "WasHelpful", Category: "content", Summary: "Yes and no feedback; cue Pop.", Demo: demoContentWasHelpful},
	{ID: 1446, Name: "DocCrumbs", Category: "content", Summary: "Doc path.", Demo: demoContentDocCrumbs},
	{ID: 1447, Name: "VersionSelect", Category: "content", Summary: "Docs version select; cue Select.", Demo: demoContentVersionSelect},
	{ID: 1448, Name: "LinkCard", Category: "content", Summary: "Link card with description; cue Tap.", Demo: demoContentLinkCard},
	{ID: 1449, Name: "CaptionedImage", Category: "content", Summary: "Image with caption.", Demo: demoContentCaptionedImage},
	{ID: 1450, Name: "Embed", Category: "content", Summary: "Embedded box with title.", Demo: demoContentEmbed},
	{ID: 1451, Name: "ReadingTime", Category: "content", Summary: "Minutes to read.", Demo: demoContentReadingTime},
	{ID: 1452, Name: "StickyNote", Category: "content", Summary: "Note with tilt.", Demo: demoContentStickyNote},
	{ID: 1453, Name: "Quote", Category: "content", Summary: "Quote with source.", Demo: demoContentQuote},
	{ID: 1454, Name: "StoryTimeline", Category: "content", Summary: "Dated story beats.", Demo: demoContentStoryTimeline},
	{ID: 1455, Name: "PrintBar", Category: "content", Summary: "Print and share actions; cue Tap.", Demo: demoContentPrintBar},
}

func init() { register(contentEntries2...) }

func demoContentEditLink(log func(string)) {
	ui.Column().Style(s.Width(480)).Children(func() {
		content.EditLink("https://github.com/glaze-studio/docs/edit/main/kilns/booking.md", docDay(20),
			content.EditLinkOptions{OnOpen: func() { log("edit opened") }})
	})
}

func demoContentWasHelpful(log func(string)) {
	vote := ui.NewSignal(content.Unrated)
	ui.Column().Style(s.Width(480)).Children(func() {
		content.WasHelpful(vote, content.WasHelpfulOptions{}).OnChange(func() { log(fmt.Sprintf("vote %d", vote.Peek())) })
	})
}

func demoContentDocCrumbs(log func(string)) {
	ui.Column().Style(s.Width(480)).Children(func() {
		content.DocCrumbs([]string{"Docs", "API reference", "Webhooks", "Retries"})
	})
}

func demoContentVersionSelect(log func(string)) {
	current, was := ui.NewSignal("3.2"), "3.2"
	ui.Column().Style(s.Width(360), s.Height(300)).Children(func() {
		content.VersionSelect([]content.DocVersion{
			{ID: "3.2", Name: "v3.2", Note: "Current release", Latest: true},
			{ID: "3.1", Name: "v3.1", Note: "Supported until March"},
			{ID: "3.0", Name: "v3.0"},
			{ID: "2.9", Name: "v2.9", Note: "Legacy API"},
		}, current, content.VersionSelectOptions{}).OnChange(func() {
			if current.Peek() == was {
				log("menu open")
				return
			}
			was = current.Peek()
			log("version v" + was)
		})
	})
}

func demoContentLinkCard(log func(string)) {
	ui.Column().Style(s.Width(480), s.Gap(10)).Children(func() {
		content.LinkCard("Glaze API reference", "Every endpoint, with examples in cURL, Go and JavaScript.",
			"https://docs.glaze.studio/api", content.LinkCardOptions{Icon: "book-open", OnOpen: func() { log("opened api") }})
		content.LinkCard("Community forum", "Ask other studios how they run firings and classes.",
			"https://forum.glaze.studio", content.LinkCardOptions{Icon: "message-square", OnOpen: func() { log("opened forum") }})
	})
}

func demoContentCaptionedImage(log func(string)) {
	ui.Column().Style(s.Width(420)).Children(func() {
		content.CaptionedImage(productShots()[1], "Speckled stoneware mug after a cone 6 oxidation firing.",
			content.CaptionedImageOptions{Credit: "Photo: Daniel Okafor"})
	})
}

func demoContentEmbed(log func(string)) {
	ui.Column().Style(s.Width(480)).Children(func() {
		content.Embed("Kiln 2 · last firing", content.EmbedOptions{Icon: "flame", Host: "glaze.studio"}, func() {
			ui.Column().BaseStyle(s.Gap(8)).Style(s.Width(s.Fill)).Children(func() {
				for _, row := range [][2]string{{"Ramp", "108°F per hour"}, {"Peak", "2232°F, cone 6"}, {"Hold", "10 minutes"}, {"Cooled", "Fri 6:40 am"}} {
					ui.Row().Style(s.Width(s.Fill)).Children(func() {
						kit.Muted(row[0]).Style(s.FontSize(kit.Rem(0.82)), s.Grow(1))
						ui.Text(row[1]).Style(s.FontSize(kit.Rem(0.82)), s.FontWeight(s.Bold))
					})
				}
			})
		})
	})
}

func demoContentReadingTime(log func(string)) {
	ui.Column().Style(s.Width(360), s.Gap(10)).Children(func() {
		content.ReadingTime(1610, content.ReadingTimeOptions{})
		content.ReadingTime(1610, content.ReadingTimeOptions{Progress: func() float64 { return 0.4 }})
		content.ReadingTime(420, content.ReadingTimeOptions{Progress: func() float64 { return 0.9 }})
	})
}

func demoContentStickyNote(log func(string)) {
	ui.Row().Style(s.Width(520), s.Gap(8)).Children(func() {
		content.StickyNote("Wax every foot ring before glazing. Kiln 2 shelves are new.", content.StickyNoteOptions{Author: "Maya Chen"})
		content.StickyNote("Friday's cone 6 firing is full. Next one is Tuesday.", content.StickyNoteOptions{Author: "Daniel Okafor", Tint: 1, Tilt: 3})
	})
}

func demoContentQuote(log func(string)) {
	ui.Column().Style(s.Width(480)).Children(func() {
		content.Quote("We stopped double-booking the kiln the week we switched. Members love seeing when their pieces are ready.",
			"Priya Nair", content.QuoteOptions{Role: "Owner, Riverbend Clay Co.", Cite: "Glaze customer stories"})
	})
}

func demoContentStoryTimeline(log func(string)) {
	ui.Column().Style(s.Width(480)).Children(func() {
		d := func(m time.Month, day int) time.Time { return time.Date(2026, m, day, 9, 0, 0, 0, time.UTC) }
		content.StoryTimeline([]content.Beat{
			{ID: "thrown", Date: d(9, 2), Title: "Thrown on the wheel", Text: "Maya threw twelve mugs from speckled stoneware.", Icon: "hand"},
			{ID: "trimmed", Date: d(9, 9), Title: "Trimmed and handled", Text: "Leather hard, so the handles pulled clean.", Icon: "scissors"},
			{ID: "bisque", Date: d(9, 30), Title: "Bisque fired", Text: "Cone 04 in kiln 1, shared with the Tuesday class.", Icon: "flame"},
			{ID: "glazed", Date: d(10, 23), Title: "Glazed and fired", Text: "Cone 6 oxidation; the speckles came through.", Icon: "sparkles"},
		}, content.StoryTimelineOptions{Date: "Jan 2"})
	})
}

func demoContentPrintBar(log func(string)) {
	ui.Column().Style(s.Width(480)).Children(func() {
		content.PrintBar("https://docs.glaze.studio/kilns/booking", func() { log("print") },
			content.PrintBarOptions{OnCopy: func() { log("link copied") }})
	})
}
