package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToastCardOptions tune a ToastCard.
type ToastCardOptions struct {
	// Action labels an optional action button.
	Action string
	// OnAction runs as the user clicks Action.
	OnAction func()
	// Close names the close button; "Close" when empty.
	Close string
}

var (
	toastBase = s.Of(atTop, s.Gap(12), s.Width(360), s.Padding(12))
	toastLook = s.Of(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: kit.Shade(0.18)}))
)

// toastFace styles a toast card's surface.
func toastFace(e ui.Element) ui.Element {
	return e.BaseStyle(toastBase).Style(toastLook, s.Radius(rounder()))
}

// toastBody is a toast's icon, title and description.
func toastBody(tone Tone, title, body string) {
	col, mark := look(tone)
	toneIcon(mark, col)
	ui.Column().BaseStyle(s.Gap(4)).Style(s.Grow(1)).Children(func() {
		ui.Text(title).Style(bold)
		if body != "" {
			kit.Muted(body)
		}
	})
}

// ToastCard is one toast: icon, title, body, action and close.
func ToastCard(tone Tone, title, body string, onClose func(), o ToastCardOptions) ui.Element {
	if title == "" {
		panic("feedback: ToastCard needs a title")
	}
	needed("ToastCard", title, "onClose", onClose)
	def(&o.Close, "Close")
	root := toastFace(ui.Box()).Role(ui.RoleStatus).Label(title)
	return kit.Arrive(root, kit.From{X: 24, Fade: 1}, 0).Children(func() {
		toastBody(tone, title, body)
		ui.Column().BaseStyle(s.Gap(8)).Style(s.Align(s.End)).Children(func() {
			closer(o.Close, func() {
				kit.Log("ToastCard", "closed")
				onClose()
			})
			if o.Action != "" {
				button(o.Action, false, func() {
					kit.Log("ToastCard", "action")
					if o.OnAction != nil {
						o.OnAction()
					}
				})
			}
		})
	})
}
