package data

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Action is an action's label and Lucide icon.
type Action struct{ ID, Label, Icon string }

// BulkBarOptions tune a BulkBar.
type BulkBarOptions struct {
	// Selected takes the count.
	Selected, Clear string
	// OnClear hears the clear button.
	OnClear func()
}

var (
	bulkLook = s.Of(snappy, s.Background(s.Palette.Inverse), s.TextColor(s.Palette.InverseText),
		s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: kit.Shade(0.2)}), s.Exit(s.Y(24), s.Opacity(0)))
	bulkLights = s.Hover(s.Background(s.Palette.InverseText.Alpha(0.12)))
)

// BulkBar slides up actions while count > 0.
func BulkBar(count func() int, actions []Action, act func(id string), o BulkBarOptions) ui.Element {
	actionsValid("BulkBar", actions)
	bad := "data: BulkBar needs a count and a choice"
	if count == nil || act == nil {
		panic(bad)
	}
	needs(bad, func() bool { return count() >= 0 })
	def(&o.Selected, "%d selected")
	def(&o.Clear, "Clear selection")
	return ui.Box().Style(filled).Children(func() {
		ui.Show(func() bool { return count() > 0 }, func() {
			bar := ui.Row().BaseStyle(across, s.Gap(8), s.Padding(8, 12)).Style(filled, bulkLook, rounded(1.5))
			// The bar on its way out keeps its last count.
			last := 0
			kit.Arrive(bar, kit.From{Y: 24, Fade: 1}, 0).Children(func() {
				kit.Numeric(func() string {
					if n := count(); n > 0 {
						last = n
					}
					return fmt.Sprintf(o.Selected, last)
				}).Style(bold, rest)
				for i, a := range actions {
					b := ui.ButtonBase().BaseStyle(centered, s.Gap(6), s.Padding(6, 10)).Label(a.Label)
					kit.OnClick(kit.Press(b).Style(rounded(1), bulkLights), sound.Tap, func() {
						kit.Log("BulkBar", "chose", "index", i, "count", ui.Untrack(count))
						act(a.ID)
					}).Children(func() {
						glyph(a.Icon)
						ui.Text(a.Label)
					})
				}
				kit.OnClick(square(o.Clear, 32, func() { glyph("x") }).Tooltip(o.Clear), sound.Tap, func() {
					kit.Log("BulkBar", "cleared")
					if o.OnClear != nil {
						o.OnClear()
					}
				})
			})
		})
	})
}
