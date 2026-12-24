package form

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	centered    = s.Of(across, s.Justify(s.Center), s.NoShrink(true))
	primaryLook = s.Of(s.TextColor(s.Palette.AccentText), s.Background(s.Palette.Accent),
		s.Hover(s.Background(s.Palette.AccentHover)), s.Pressed(s.Background(s.Palette.AccentPressed)))
	plainLook = s.Of(s.Background(s.Palette.Surface.Alpha(0)), s.Hover(s.Background(s.Palette.Surface)))
	crossLook = s.Of(s.TextColor(s.Palette.TextMuted), s.Hover(s.TextColor(s.Palette.Danger)))
)

// press is a named button that shrinks while held.
func press[L ui.StringValue](label L, base ...s.Attr) ui.Element {
	return kit.Press(ui.ButtonBase().Label(label).BaseStyle(base...).Style(s.Radius(kit.Radius(1))))
}

// primary is an accent button.
func primary[L ui.StringValue](label L) ui.Element {
	return press(label, centered, s.Padding(6, 14)).Style(primaryLook).Children(func() { ui.Text(label).Style(single) })
}

// plain is a quiet button.
func plain[L ui.StringValue](label L, cue sound.Cue, fn func()) ui.Element {
	b := press(label, centered, s.Padding(6, 12)).Style(plainLook)
	return kit.OnClick(b, cue, fn).Children(func() { ui.Text(label).Style(single) })
}

// cross is a remove button.
func cross[L ui.StringValue](label L, fn func()) ui.Element {
	b := press(label, centered, s.Size(32, 32)).Style(crossLook)
	return kit.OnClick(b, sound.Delete, fn).Children(func() { ui.Icon(icon.Must("x")).Style(small) })
}

// submits is a primary button that waits for valid input.
func submits(label string, cue sound.Cue, in ui.Element, valid func() bool, send func()) ui.Element {
	b := primary(label).Disabled(func() bool { return !valid() })
	return kit.OnClick(b, cue, func() {
		send()
		handOn(b, in, valid)
	})
}

// handOn moves the focus to in as b turns off.
func handOn(b, in ui.Element, valid func() bool) {
	if b.Focused() && !ui.Untrack(valid) {
		in.Focus()
	}
}
