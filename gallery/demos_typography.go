package gallery

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var typographyEntries = []Entry{
	{51, "Display", "typography", "Hero text at 3 rem, fading up.", demoDisplay},
	{52, "Heading", "typography", "Six leveled heading sizes and roles.", demoHeading},
	{53, "Title", "typography", "Bold title with cross-fading changes.", demoTitle},
	{54, "Subtitle", "typography", "Muted subtitle with cross-fading changes.", demoSubtitle},
	{55, "Lead", "typography", "Large introductory text fading in.", demoLead},
	{56, "Paragraph", "typography", "Wrapping body text with cross-fading changes.", demoParagraph},
	{57, "Caption", "typography", "Small muted text with cross-fading changes.", demoCaption},
	{58, "Overline", "typography", "Uppercase spaced label with cross-fading changes.", demoOverline},
	{59, "Eyebrow", "typography", "Accent label sliding above a heading.", demoEyebrow},
	{60, "Label", "typography", "Medium label with an optional required mark.", demoLabel},
	{61, "InlineCode", "typography", "Monospace text on a surface pill.", demoInlineCode},
	{62, "Kbd", "typography", "Key cap pressing when its key matches.", demoKbd},
	{63, "KeyCombo", "typography", "Key caps pressing in sequence on a match.", demoKeyCombo},
	{64, "Blockquote", "typography", "Quote beside a growing accent bar.", demoBlockquote},
	{65, "PullQuote", "typography", "Large centered quote fading up.", demoPullQuote},
	{66, "Highlight", "typography", "Text with a marker sweeping behind it.", demoHighlight},
	{67, "Mark", "typography", "Search-match highlight fading in.", demoMark},
	{68, "Abbr", "typography", "Dotted abbreviation with a full-term tooltip.", demoAbbr},
	{69, "Truncate", "typography", "One ellipsized line with a full-text tooltip.", demoTruncate},
	{70, "Clamp", "typography", "Line clamp with a springy More and Less toggle.", demoClamp},
}

func init() { register(typographyEntries...) }

func demoDisplay(log func(string)) {
	typography.Display("Build native interfaces")
}

func demoHeading(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		typography.Heading("Second-level heading", 2)
		typography.Heading("Fourth-level heading", 4)
	})
}

func demoTitle(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("revisions", 1, log)
		typography.Title(func() string { return fmt.Sprintf("Release %d", n.Get()) })
	})
}

func demoSubtitle(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("subtitles", 1, log)
		typography.Subtitle(func() string { return fmt.Sprintf("Subtitle revision %d", n.Get()) })
	})
}

func demoLead(log func(string)) {
	typography.Lead("A clear introduction to the component library.")
}

func demoParagraph(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("paragraphs", 1, log)
		typography.Paragraph(func() string {
			return fmt.Sprintf("Paragraph revision %d wraps when its room runs out.", n.Get())
		})
	})
}

func demoCaption(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("captions", 1, log)
		typography.Caption(func() string { return fmt.Sprintf("Caption revision %d", n.Get()) })
	})
}

func demoOverline(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("overlines", 1, log)
		typography.Overline(func() string { return fmt.Sprintf("Collection %d", n.Get()) })
	})
}

func demoEyebrow(log func(string)) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		typography.Eyebrow("COMPONENTS")
		typography.Heading("Typography", 2)
	})
}

func demoLabel(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		typography.Label("Display name", typography.LabelOptions{})
		typography.Label("Email address", typography.LabelOptions{Required: true})
	})
}

func demoInlineCode(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("commands", 1, log)
		typography.InlineCode(func() string { return fmt.Sprintf("go test ./... # %d", n.Get()) })
	})
}

func demoKbd(log func(string)) {
	matched := ui.NewSignal(false)
	ui.Shortcut(0, ui.KeyS, func() {
		log("S pressed")
		matched.Set(true)
		ui.Flush() // the cap sees the match before it ends
		matched.Set(false)
	})
	ui.Row().Style(s.Gap(12)).Children(func() {
		ui.Text("Press S")
		typography.Kbd("S", matched)
	})
}

func demoKeyCombo(log func(string)) {
	matched := ui.NewSignal(false)
	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		log("combo matched")
		matched.Set(true)
		ui.Flush() // the caps see the match before it ends
		matched.Set(false)
	})
	ui.Row().Style(s.Gap(12)).Children(func() {
		ui.Text("Press the modifier and K")
		typography.KeyCombo([]string{"Ctrl / ⌘", "K"}, matched)
	})
}

func demoBlockquote(log func(string)) {
	typography.Blockquote("The best interface is the one that stays out of the way.")
}

func demoPullQuote(log func(string)) {
	typography.PullQuote("Make it simple. Make it work.", "The Crychic team")
}

func demoHighlight(log func(string)) {
	typography.Highlight("Remember this sentence")
}

func demoMark(log func(string)) {
	typography.Mark("search match")
}

func demoAbbr(log func(string)) {
	typography.Abbr("API", "Application Programming Interface")
}

func demoTruncate(log func(string)) {
	ui.Column().Style(s.Width(220)).Children(func() {
		typography.Truncate("A very long component title that cannot fit on one line")
	})
}

func demoClamp(log func(string)) {
	open := ui.NewSignal(false)
	text := strings.Repeat("Long-form details wrap across lines and stay readable. ", 12)
	typography.Clamp(text, 3, open, typography.ClampOptions{}).OnChange(func() {
		log(fmt.Sprintf("open: %v", open.Peek()))
	})
}
