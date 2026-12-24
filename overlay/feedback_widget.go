package overlay

import (
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FeedbackWidgetOptions tune a FeedbackWidget.
type FeedbackWidgetOptions struct {
	Label, Title, Placeholder, Send string
}

// FeedbackWidget is a round button opening a form.
func FeedbackWidget(text *ui.Signal[string], open *ui.Signal[bool], onSend func(), o FeedbackWidgetOptions) ui.Element {
	if text == nil || open == nil {
		panic("overlay: FeedbackWidget needs text and open")
	}
	nonNil("FeedbackWidget", "onSend", onSend)
	def(&o.Label, "Feedback")
	def(&o.Title, "Send feedback")
	def(&o.Placeholder, "What can we improve?")
	def(&o.Send, "Send")
	moved(open.Get, "FeedbackWidget", sound.Open)
	root := ui.Box().Style(s.AlignSelf(s.End))
	changed := func() { root.SetChanged() }
	return root.Children(func() {
		b := square(o.Label, 48).Style(round, shadow(4, 12, 0.2), inked(accent)).OnClick(func() {
			open.Set(!open.Peek())
			changed()
		}).Children(func() {
			swapping(func() string {
				if open.Get() {
					return "x"
				}
				return "message-square"
			})
		})
		ui.PopoverBase(b, bound(open, changed), func(panel ui.Element) {
			panel.Label(o.Title).BaseStyle(s.Width(320), s.Padding(16), s.Gap(12)).
				Style(raised, edged, s.Radius(kit.Radius(1.5)), s.Origin(1, 1))
			kit.Arrive(panel, kit.From{Scale: 0.92, Fade: 1}, 0)
			ui.Text(o.Title).Style(bold)
			ui.TextArea(text).Placeholder(o.Placeholder).Lines(3, 8).Label(o.Title).Style(filled).AutoFocus().OnChange(changed)
			ui.Box().BaseStyle(atEnd).Style(filled).Children(func() {
				primary(o.Send, accent, func() {
					open.Set(false)
					sound.Play(sound.Send)
					kit.Log("FeedbackWidget", "sent", "length", len(text.Peek()))
					onSend()
					changed()
				}).Disabled(func() bool { return strings.TrimSpace(text.Get()) == "" })
			})
		}, below(8))
	})
}
