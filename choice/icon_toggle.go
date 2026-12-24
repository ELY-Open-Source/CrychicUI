package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	iconBase = s.Of(center, s.Size(32, 32))
	iconLook = s.Of(s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Checked(s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent)))
)

// iconToggle is a toggle whose icon swaps and lifts.
func iconToggle(component, label, off, on string, value *ui.Signal[bool], lift float32) ui.Element {
	if label == "" || value == nil {
		panic("choice: " + component + " needs a label and state")
	}
	glyphs := [2]*ui.SVG{icon.Must(off), icon.Must(on)}
	b := ui.ToggleBase(value).Label(label).BaseStyle(iconBase).Style(iconLook, s.Radius(kit.Radius(1)))
	kit.Press(b).Children(func() {
		ui.Icon(func() *ui.SVG { return glyphs[int(unit(value.Get()))] }).ContentTransition(ui.ContentTransition{}).
			Style(small, bouncy, s.When(value, s.Y(-lift)))
	})
	return edited(b, sound.Toggle, func() { kit.Log(component, "toggled", "on", value.Peek()) })
}

// IconToggle is a pressable icon that swaps when toggled.
func IconToggle(label, offIcon, onIcon string, on *ui.Signal[bool]) ui.Element {
	return iconToggle("IconToggle", label, offIcon, onIcon, on, 0)
}
