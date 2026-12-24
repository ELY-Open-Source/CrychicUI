package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WidgetFrameOptions word the frame; Note sits by the title.
type WidgetFrameOptions struct {
	Menu, Refresh, Icon string
	// Note follows; nil or empty shows none.
	Note func() string
}

var (
	frameBase = s.Of(across, s.Gap(8), s.Padding(8, 8, 8, 12))
	menuBase  = s.Of(middle, s.Size(28))
)

// WidgetFrame frames a widget; menu refresh reloads it; cue Tap.
func WidgetFrame(title string, o WidgetFrameOptions, content func()) ui.Element {
	if title == "" || content == nil {
		panic(fmt.Sprintf("dashboard: WidgetFrame %q needs a title and content", title))
	}
	def(&o.Menu, "Widget actions")
	def(&o.Refresh, "Refresh")
	def(&o.Icon, "layout-dashboard")
	root, loads := card(), ui.NewSignal(0)
	refresh := func() {
		loads.Set(loads.Peek() + 1)
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("WidgetFrame", "refreshed", "loads", loads.Peek())
	}
	return root.Children(func() {
		ui.Box().BaseStyle(frameBase).Style(filled, s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			glyph(o.Icon, 14).Style(muted)
			ui.Text(title).Style(rem(0.85), bold, restLine)
			note(optional(o.Note), 0.7)
			roundButton(o.Menu, menuBase).Children(func() { glyph("ellipsis", 16) }).
				Menu(func(m *ui.Menu) { m.Item(o.Refresh).OnClick(refresh) })
		})
		ui.DynamicOn(loads.Get, func(int) {
			kit.Arrive(stack(tightBox), kit.From{Y: 4, Fade: 1}, 0).Children(content)
		})
	})
}
