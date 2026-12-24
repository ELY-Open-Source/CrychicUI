package desktop

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	shortcutBase = s.Of(middle, s.Width(88), s.Padding(6))
	// A selected icon does not light on hover.
	shortcutLook = s.Of(eased, hovers(s.Palette.Border, 0.4), s.Checked(s.Background(s.Palette.Border.Alpha(0))))
	pillLook     = s.Of(eased, center, s.MaxLines(2), s.Background(s.Palette.Accent.Alpha(0)), s.TextColor(s.Palette.Text))
	pillOn       = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
)

// DesktopIcon selects on click; opening bumps opened; cue Open.
func DesktopIcon(name, mark string, selected *ui.Signal[bool], opened *ui.Signal[int]) ui.Element {
	bad := fmt.Sprintf("desktop: DesktopIcon %q needs an icon, a selection and an open count of 0 or more", name)
	if blank(name) || mark == "" || selected == nil || opened == nil {
		panic(bad)
	}
	ui.Effect(func() {
		if opened.Get() < 0 {
			panic(bad)
		}
	})
	b := ui.ButtonBase().BaseStyle(shortcutBase).Label(name).Checked(selected).Style(shortcutLook, rounded(1))
	kit.Arrive(b, kit.From{Scale: 0.85, Fade: 1}, 0)
	open := func() {
		if opened.Peek() == math.MaxInt {
			return
		}
		selected.Set(true)
		opened.Set(opened.Peek() + 1)
		b.SetChanged()
		sound.Play(sound.Open)
		kit.Log("DesktopIcon", "opened")
	}
	b.OnClick(func() {
		if selected.Peek() {
			return
		}
		selected.Set(true)
		b.SetChanged()
		sound.Play(sound.Select)
		kit.Log("DesktopIcon", "selected")
	}).OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
			open()
		}
	}).OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyEnter || k.Mods != 0 || !selected.Peek() {
			return false
		}
		open()
		return true
	})
	return b.Children(func() {
		ui.Column().BaseStyle(centered, s.Gap(4)).Children(func() {
			tile(mark, s.Palette.Accent, 12).Style(rounded(1.5), eased, s.BorderWidth(2), s.BorderColor(s.Palette.Accent.Alpha(0)),
				s.When(selected, s.BorderColor(s.Palette.Accent)))
			ui.Text(name).BaseStyle(s.MaxWidth(76), s.Padding(0, 4)).Style(rem(0.74), pillLook, rounded(0.5), s.When(selected, pillOn))
		})
	})
}
