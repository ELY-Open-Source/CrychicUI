package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	cardBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Start), s.NoShrink(true), s.Gap(12), s.Padding(12))
	cardLook = s.Of(snappy, s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
		s.Hover(s.BorderColor(s.Palette.BorderStrong)),
		s.Checked(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.06))))
	copyBase = s.Of(s.Direction(s.Vertical), s.Gap(2))
)

// CheckCard is a selectable card with animated border and check.
func CheckCard(title, body string, checked *ui.Signal[bool]) ui.Element {
	if checked == nil || title == "" {
		panic("choice: " + who("CheckCard", title) + " needs a title and state")
	}
	root := ui.CheckboxBase(checked).Label(title).Group().BaseStyle(cardBase).Style(cardLook, s.Radius(kit.Radius(1)))
	root.Children(func() {
		cardCopy(title, body, bold)
		box(checked.Get, nil)
	})
	return edited(root, sound.Toggle, func() { kit.Log("CheckCard", "toggled", "on", checked.Peek()) })
}

// cardCopy is a title over an optional muted body.
func cardCopy(title, body string, look ...s.Attr) {
	ui.Column().BaseStyle(copyBase).Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		ui.Text(title).Style(look...)
		if body != "" {
			kit.Muted(body)
		}
	})
}
