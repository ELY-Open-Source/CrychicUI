package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tone is a message's kind.
type Tone uint8

// The four tones.
const (
	ToneInfo Tone = iota
	ToneSuccess
	ToneWarning
	ToneDanger
)

var alertBase = s.Of(atTop, s.Gap(12), s.Padding(12))

// alertBox is a tinted box: tone icon, title, body.
func alertBox(tone Tone, title, body func() string, end func()) ui.Element {
	if ui.Untrack(title) == "" && ui.Untrack(body) == "" {
		panic("feedback: an alert needs a title or a body")
	}
	col, mark := look(tone)
	root := ui.Box().BaseStyle(alertBase).Style(filled, s.Radius(kit.Radius(1)), s.Background(col.Alpha(0.08)),
		s.BorderWidth(1), s.BorderColor(col.Alpha(0.3))).Role(ui.RoleStatus).Label(title)
	return root.Children(func() {
		toneIcon(mark, col)
		ui.Column().BaseStyle(s.Gap(4)).Style(s.Grow(1)).Children(func() {
			ui.Text(title).Style(bold).Hidden(func() bool { return title() == "" })
			ui.Text(body).Style(s.TextColor(mix(s.Palette.Text, col, 0.2))).Hidden(func() bool { return body() == "" })
		})
		if end != nil {
			end()
		}
	})
}

// toneIcon is a tone's icon beside the first line.
func toneIcon(mark string, col s.Color) {
	glyph(mark).Style(atStart, s.TextColor(col), s.MarginTop(kit.Space(0.5)))
}

// Alert is a tinted message box that slides in.
func Alert[T, B ui.StringValue](tone Tone, title T, body B) ui.Element {
	needed("Alert", "", "title", title)
	needed("Alert", ui.Untrack(words(title)), "body", body)
	return kit.Arrive(alertBox(tone, words(title), words(body), nil), kit.From{Y: -6, Fade: 1}, 0)
}
