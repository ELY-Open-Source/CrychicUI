package desktop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UnifiedToolbarOptions word the toolbar.
type UnifiedToolbarOptions struct {
	// Subtitle follows; nil or empty shows none.
	Subtitle                   func() string
	Placeholder, Back, Forward string
}

var (
	toolbarSearch = s.Of(across, s.MinWidth(80), s.Gap(6), s.Padding(5, 8))
	toolbarFrame  = s.Of(s.Shrink(1), paper, framed, s.BorderColor(s.Palette.Border))
)

// UnifiedToolbar has nav, a title and search; cue Tap.
func UnifiedToolbar[T ui.StringValue](title T, query *ui.Signal[string], onBack, onForward func(), o UnifiedToolbarOptions) ui.Element {
	def(&o.Placeholder, "Search")
	def(&o.Back, "Back")
	def(&o.Forward, "Forward")
	name, subtitle := words(title), optional(o.Subtitle)
	if first := ui.Untrack(name); blank(first) || query == nil {
		panic(fmt.Sprintf("desktop: UnifiedToolbar %q needs a title and a query", first))
	}
	needs("UnifiedToolbar", "onBack", onBack)
	needs("UnifiedToolbar", "onForward", onForward)
	nav := func(label, mark string, press func()) {
		b := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Padding(4)).Label(label).Style(rounded(1), triggerLook))
		kit.OnClick(b, sound.Tap, func() {
			kit.Log("UnifiedToolbar", "nav", "to", label)
			press()
		}).Children(func() { glyph(mark, 16).Style(muted) })
	}
	root := ui.Box().BaseStyle(titleBase).Style(filled, bar, under).Role(ui.RoleToolbar)
	return kit.Arrive(root, kit.From{Y: -4, Fade: 1}, 0).Children(func() {
		lights(always(true))
		ui.Row().Style(kept).Children(func() {
			nav(o.Back, "chevron-left", onBack)
			nav(o.Forward, "chevron-right", onForward)
		})
		ui.Column().Style(rest).Children(func() {
			ui.Text(name).Style(rem(0.86), bold, fullLine)
			kit.Muted(subtitle).Style(rem(0.7), fullLine).Hidden(func() bool { return subtitle() == "" })
		})
		ui.Box().BaseStyle(toolbarSearch).Style(toolbarFrame, rounded(1), s.Basis(kit.Space(44))).Children(func() {
			glyph("search", 14).Style(muted)
			search(root, "UnifiedToolbar", o.Placeholder, query, 0.8)
		})
	})
}
