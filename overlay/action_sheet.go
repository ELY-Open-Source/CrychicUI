package overlay

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ActionSheetOptions tune an ActionSheet.
type ActionSheetOptions struct {
	Cancel string
	// OnAction runs with the ID of the item chosen.
	OnAction func(id string)
	// OnClose runs as the user closes it without choosing.
	OnClose func()
}

// ActionSheet is a bottom list of actions with Cancel.
func ActionSheet(title string, actions []MenuItem, chosen *ui.Signal[string], open *ui.Signal[bool], o ActionSheetOptions) {
	items("ActionSheet", title, actions, chosen)
	if open == nil {
		panic("overlay: ActionSheet needs open")
	}
	def(&o.Cancel, "Cancel")
	moved(open.Get, "ActionSheet")
	side(open, o.OnClose, title, bottom, rising, func() {
		row := func(label string, base s.Attr, fn func()) ui.Element {
			return kit.Press(ui.ButtonBase().BaseStyle(base, s.Gap(8), s.Padding(12)).Label(label)).
				Style(filled, hovered, s.Radius(kit.Radius(1))).OnClick(fn)
		}
		kit.Muted(title).Style(s.FontSize(kit.Rem(0.8)), s.AlignSelf(s.Center))
		ui.Column().BaseStyle(s.Gap(2)).Style(filled).FocusGroup(ui.Vertical).Children(func() {
			for i, a := range actions {
				row(a.Label, line, func() {
					chosen.Set(a.ID)
					open.Set(false)
					sound.Play(sound.Select)
					kit.Log("ActionSheet", "chose", "index", i)
					tell(o.OnAction, a.ID)
				}).Children(func() {
					if a.Icon != "" {
						glyph(a.Icon)
					}
					ui.Text(a.Label).Style(growing, single)
				})
			}
		})
		row(o.Cancel, centered, func() {
			closer(open, o.OnClose)()
			sound.Play(sound.Close)
		}).Style(s.Background(s.Palette.SurfaceHover)).Children(func() { ui.Text(o.Cancel).Style(bold) })
	})
}
