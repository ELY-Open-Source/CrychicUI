package mail

import (
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SignatureOptions word the card, the field and the preview.
type SignatureOptions struct{ Title, Placeholder, Preview, Empty string }

var (
	signLook = s.Of(filled, eased, s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.FocusWithin(s.BorderColor(s.Palette.Accent)))
	signBack = s.Of(filled, s.Background(s.Palette.SurfaceHover.Alpha(0.6)), s.BorderColor(s.Palette.Accent.Alpha(0.5)))
)

// Signature edits a signature with live preview.
func Signature(value *ui.Signal[string], o SignatureOptions) ui.Element {
	if value == nil {
		panic("mail: Signature needs text")
	}
	def(&o.Title, "Email signature")
	def(&o.Placeholder, "Signature")
	def(&o.Preview, "Preview")
	def(&o.Empty, "No signature")
	root := card()
	return root.Children(func() {
		kit.CardHead("pen-line", o.Title, nil)
		ui.Column().BaseStyle(s.Gap(10), s.Padding(12)).Style(filled).Children(func() {
			ui.Column().BaseStyle(s.Padding(8, 10)).Style(signLook, s.Radius(kit.Radius(1))).Children(func() {
				ui.TextAreaBase(value).Lines(3, 6).Placeholder(o.Placeholder).OnChange(func() {
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("Signature", "edited", "runes", utf8.RuneCountInString(value.Peek()))
				}).Label(o.Placeholder).Style(s.FontSize(kit.Rem(0.85)), filled)
			})
			quiet(o.Preview, 0.7, bold)
			edge := kit.Space(0.5)
			ui.Column().BaseStyle(s.Gap(2), s.Padding(10, 12)).Style(signBack, s.Radius(kit.Radius(1)),
				s.Dynamic(func() s.Attr { return s.BorderWidth(0, 0, 0, edge()) })).Children(func() { signed(value, o.Empty) })
		})
	})
}

type signedLine struct {
	at   int
	text string
}

// signed shows the signature's lines, the first in bold.
func signed(value *ui.Signal[string], empty string) {
	ui.Show(func() bool { return strings.TrimSpace(value.Get()) == "" }, func() { quiet(empty, 0.8) })
	ui.For(func() []signedLine {
		var lines []signedLine
		for i, line := range strings.Split(strings.TrimSpace(value.Get()), "\n") {
			if line != "" {
				lines = append(lines, signedLine{i, line})
			}
		}
		return lines
	}, func(l signedLine) int { return l.at }, func(l signedLine) {
		look := muted
		if l.at == 0 {
			look = bold
		}
		text(l.text, 0.8, filled, look)
	})
}
