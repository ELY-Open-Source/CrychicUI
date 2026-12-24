package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var typographyEntries2 = []Entry{
	{71, "ReadMore", "typography", "Clamped tail fading before a one-way expansion.", demoReadMore},
	{72, "Number", "typography", "Localized number with rolling digits.", demoNumber},
	{73, "Money", "typography", "Currency code and two decimals with rolling digits.", demoMoney},
	{74, "Percent", "typography", "Percent with sign coloring and rolling digits.", demoPercent},
	{75, "RelativeTime", "typography", "Relative time updating with the clock.", demoRelativeTime},
	{76, "Timestamp", "typography", "Localized date and time with a full tooltip.", demoTimestamp},
	{77, "Bytes", "typography", "Human byte size with rolling digits.", demoBytes},
	{78, "Duration", "typography", "Human duration with rolling digits.", demoDuration},
	{79, "BulletList", "typography", "Bulleted items staggering in.", demoBulletList},
	{80, "NumberedList", "typography", "Numbered items staggering in.", demoNumberedList},
	{81, "DefinitionList", "typography", "Terms and descriptions fading in.", demoDefinitionList},
	{82, "Prose", "typography", "Long-form paragraphs fading in.", demoProse},
	{83, "TextLink", "typography", "Link with an underline growing on hover.", demoTextLink},
	{84, "ExternalLink", "typography", "External link with a nudging arrow.", demoExternalLink},
	{85, "AnchorHeading", "typography", "Heading with a hover anchor to copy.", demoAnchorHeading},
	{86, "Footnote", "typography", "Superscript number opening a note.", demoFootnote},
	{87, "LoadingDots", "typography", "Loading label with cycling dots.", demoLoadingDots},
	{88, "DiffText", "typography", "Deleted and inserted text with changing fades.", demoDiffText},
	{89, "Monogram", "typography", "Name initials in a deterministic color circle.", demoMonogram},
	{90, "Ruby", "typography", "Annotation fading in over base text.", demoRuby},
}

func init() { register(typographyEntries2...) }

func demoReadMore(log func(string)) {
	open := ui.NewSignal(false)
	text := strings.Repeat("Long-form details wrap across lines and stay readable. ", 12)
	typography.ReadMore(text, 3, open, typography.ReadMoreOptions{}).OnChange(func() {
		log(fmt.Sprintf("open: %v", open.Peek()))
	})
}

func demoNumber(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("number", 1234, log)
		typography.Number(func() float64 { return float64(n.Get()) + 0.5 })
	})
}

func demoMoney(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("amount", 1234, log)
		typography.Money(func() float64 { return float64(n.Get()) + 0.5 }, "USD")
	})
}

func demoPercent(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("percent", 25, log)
		typography.Percent(func() float64 { return float64(n.Get()-50) / 100 })
	})
}

func demoRelativeTime(log func(string)) {
	when := ui.Current().Now().Add(-3 * time.Minute)
	typography.RelativeTime(func() time.Time { return when }, typography.RelativeTimeOptions{})
}

func demoTimestamp(log func(string)) {
	when := time.Date(2026, time.January, 5, 13, 7, 0, 0, time.UTC)
	typography.Timestamp(func() time.Time { return when })
}

func demoBytes(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("bytes", 1500, log)
		typography.Bytes(func() int64 { return int64(n.Get()) })
	})
}

func demoDuration(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("seconds", 64, log)
		typography.Duration(func() time.Duration { return time.Duration(n.Get()) * time.Second })
	})
}

func demoBulletList(log func(string)) {
	typography.BulletList([]typography.Item{
		{ID: "read", Text: "Read the requirement"},
		{ID: "build", Text: "Build the component"},
		{ID: "test", Text: "Run the tests"},
	})
}

func demoNumberedList(log func(string)) {
	typography.NumberedList([]typography.Item{
		{ID: "read", Text: "Read the requirement"},
		{ID: "build", Text: "Build the component"},
		{ID: "test", Text: "Run the tests"},
	})
}

func demoDefinitionList(log func(string)) {
	typography.DefinitionList([]typography.Definition{
		{ID: "native", Term: "Native", Description: "Drawn with the platform's own text and input."},
		{ID: "motion", Term: "Motion", Description: "Short movement with a clear state change."},
	})
}

func demoProse(log func(string)) {
	typography.Prose([]typography.Item{
		{ID: "theme", Text: "Components use the theme for color, spacing and type."},
		{ID: "motion", Text: "Motion explains a change without getting in the way."},
	})
}

func demoTextLink(log func(string)) {
	typography.TextLink("MyGo documentation", "https://mygo.egoist.dev/docs/ui", typography.TextLinkOptions{
		OnOpen: func() { log("open documentation") },
	})
}

func demoExternalLink(log func(string)) {
	typography.ExternalLink("CrychicUI repository", "https://github.com/ELY-Open-Source/CrychicUI", typography.ExternalLinkOptions{
		OnOpen: func() { log("open repository") },
	})
}

func demoAnchorHeading(log func(string)) {
	typography.AnchorHeading("Getting started", "getting-started", typography.AnchorHeadingOptions{
		OnCopy: func() { log("anchor copied") },
	})
}

func demoFootnote(log func(string)) {
	open := ui.NewSignal(false)
	typography.Footnote(1, "This note adds the supporting detail.", open).OnChange(func() {
		log(fmt.Sprintf("open: %v", open.Peek()))
	})
}

func demoLoadingDots(log func(string)) {
	typography.LoadingDots("Loading")
}

func demoDiffText(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("revision", 1, log)
		typography.DiffText("old text", func() string { return fmt.Sprintf("new text %d", n.Get()) })
	})
}

func demoMonogram(log func(string)) {
	typography.Monogram("Crychic UI")
}

func demoRuby(log func(string)) {
	typography.Ruby("東京", "とうきょう")
}
