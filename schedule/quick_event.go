package schedule

import (
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuickEventOptions are the quick event labels.
type QuickEventOptions struct{ Placeholder, Create, Hint, Added string }

var (
	fieldBase = s.Of(across, s.Gap(8), s.Padding(4, 4, 4, 12))
	plusBase  = s.Of(across, s.Justify(s.Center), s.Gap(4), s.Padding(6, 12))
	hintBase  = s.Of(across, s.Gap(6))
)

// QuickEvent enters a one-line event; cue Pop.
func QuickEvent(title *ui.Signal[string], created *ui.Signal[bool], o QuickEventOptions) ui.Element {
	if title == nil || created == nil {
		panic("schedule: QuickEvent needs title and state")
	}
	def(&o.Placeholder, "Event title")
	def(&o.Create, "Create")
	def(&o.Hint, "Press Enter to add it to your calendar")
	def(&o.Added, "Added to calendar")
	blank := func() bool { return strings.TrimSpace(title.Get()) == "" }
	root := card(s.Gap(8), s.Padding(12))
	return root.Children(func() {
		var in *ui.TextInputElement
		var create ui.Element
		add := func() {
			runes := utf8.RuneCountInString(title.Peek())
			created.Set(true)
			root.SetChanged()
			if blank() && create.Focused() {
				in.Focus() // Create turns off under the focus
			}
			sound.Play(sound.Pop)
			kit.Log("QuickEvent", "created", "runes", runes)
		}
		field := ui.Box().BaseStyle(fieldBase)
		field.Children(func() {
			glyph("calendar-plus", 16).Style(s.TextColor(s.Palette.TextMuted))
			in = ui.TextInputBase(title).Placeholder(o.Placeholder).OnTextKey(func(k ui.TextKey) bool {
				if k.Key != ui.KeyEnter || strings.TrimSpace(k.Text()) == "" {
					return false
				}
				add()
				return true
			}).OnChange(func() {
				created.Set(false)
				root.SetChanged()
			})
			in.Label(o.Placeholder).Style(flexible)
			create = ui.ButtonBase().BaseStyle(plusBase).Label(o.Create).Disabled(blank)
			kit.Press(create).Style(primary, kept, s.Radius(kit.Radius(1))).OnClick(add).Children(func() {
				glyph("plus", 14)
				ui.Text(o.Create).Style(bold, kept)
			})
		})
		field.Style(filled, eased, s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(pick(in.Focused, s.Palette.Accent, s.Palette.Border)))
		ui.DynamicOn(created.Get, func(on bool) {
			mark, text, ink := "corner-down-left", o.Hint, s.Palette.TextMuted
			if on {
				mark, text, ink = "circle-check", o.Added, s.Palette.Success
			}
			line := ui.Box().BaseStyle(hintBase).Style(filled, s.TextColor(ink))
			kit.Arrive(line, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
				glyph(mark, 12)
				ui.Text(text).Style(rem(0.75), restLine)
			})
		})
	})
}
