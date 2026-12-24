package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	stateBase = s.Of(s.Align(s.Center), s.MaxWidth(400), s.Gap(8), s.Padding(24))
	discBase  = s.Of(centered, s.Size(48, 48), s.MarginBottom(4))
	midText   = s.TextAlign(s.Center)
)

// state is a centered icon, title, text and optional action.
func state(mark string, tint s.Color, title, text string, act func(), dress func(icon ui.Element)) ui.Element {
	if title == "" {
		panic("feedback: a state needs a title")
	}
	return stage(title, text, act, func() {
		ui.Box().BaseStyle(discBase).Style(s.Radius(999), s.Background(tint.Alpha(0.12)), s.TextColor(tint)).Children(func() {
			i := ui.Icon(icon.Must(mark)).Style(s.Size(kit.Space(6)))
			if dress != nil {
				dress(i)
			}
		})
	})
}

// stage rises in: picture, title, text and action.
func stage(title, text string, act, picture func()) ui.Element {
	root := ui.Column().BaseStyle(stateBase).Style(s.AlignSelf(s.Center)).Role(ui.RoleStatus).Label(title)
	return kit.Arrive(root, kit.From{Y: 12, Fade: 1}, 0).Children(func() {
		picture()
		ui.Text(title).Style(bold, s.FontSize(kit.Rem(1.15)), midText)
		if text != "" {
			kit.Muted(text).Style(midText)
		}
		if act != nil {
			act()
		}
	})
}

// action is a state's button, logged for component as event.
func action(component, event, label string, primary bool, fn func()) func() {
	if label == "" {
		return nil
	}
	return func() {
		button(label, primary, func() {
			kit.Log(component, event)
			fn()
		}).Style(s.MarginTop(kit.Space(2)))
	}
}

// EmptyState is icon, title, text and action rising in.
func EmptyState(glyph, title, text, label string, onAction func()) ui.Element {
	if label != "" {
		needed("EmptyState", title, "onAction", onAction)
	}
	return state(glyph, s.Palette.TextMuted, title, text, action("EmptyState", "action", label, true, onAction), nil)
}
