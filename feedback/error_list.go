package feedback

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FormError is a message and the field it is about.
type FormError struct {
	// ID stays the same for the life of an error.
	ID, Message string
	Field       ui.Element
}

// ErrorListOptions tune an ErrorList.
type ErrorListOptions struct {
	// Title follows; "Fix these fields" when nil or empty.
	Title func() string
}

var (
	errorsBase = s.Of(s.Gap(4), s.Padding(12))
	errorsLook = s.Of(filled, s.Background(s.Palette.Danger.Alpha(0.06)), s.BorderWidth(1), s.BorderColor(s.Palette.Danger.Alpha(0.3)))
	errorBase  = s.Of(across, s.Gap(8), s.Padding(4, 8))
	errorLook  = s.Of(s.NoShrink(true), eased, s.Hover(s.TextColor(s.Palette.Danger)))
)

func errorID(e FormError) string { return e.ID }

// ErrorList lists field errors; a click focuses the field.
func ErrorList[V ui.ListValue[FormError]](errors V, o ErrorListOptions) ui.Element {
	needed("ErrorList", "", "errors", errors)
	all := tabled(errors, "feedback: ErrorList", errorID, func(list []FormError) {
		for _, e := range list {
			if e.Message == "" || e.Field == (ui.Element{}) {
				panic("feedback: ErrorList errors need a message and a field")
			}
		}
	})
	if len(all.Peek().ids) == 0 {
		panic("feedback: ErrorList needs errors")
	}
	title := func() string {
		if o.Title != nil {
			if t := o.Title(); t != "" {
				return t
			}
		}
		return "Fix these fields"
	}
	root := ui.Column().BaseStyle(errorsBase).Style(errorsLook, s.Radius(kit.Radius(1))).Role(ui.RoleStatus).Label(title)
	return kit.Arrive(root, kit.From{Y: -6, Fade: 1}, 0).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8), s.MarginBottom(4)).Children(func() {
			glyph("circle-alert").Style(s.TextColor(s.Palette.Danger))
			ui.Text(title).Style(bold)
		})
		rows(all, func(id string, now *ui.Memo[FormError]) {
			message := func() string { return now.Get().Message }
			b := ui.ButtonBase().BaseStyle(errorBase).
				Style(errorLook, s.Radius(kit.Radius(1)), s.TextColor(mix(s.Palette.Text, s.Palette.Danger, 0.4))).Label(message)
			kit.OnClick(b, sound.Tap, func() {
				now.Peek().Field.Focus()
				kit.Log("ErrorList", "focused", "index", slices.Index(all.Peek().ids, id))
			}).Children(func() {
				glyph("arrow-right")
				ui.Text(message).Style(s.Underline(true))
			})
		})
	})
}
