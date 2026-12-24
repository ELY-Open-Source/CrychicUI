package account

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	panelBase = s.Of(s.Gap(2), s.Padding(4))
	panelLook = s.Of(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: kit.Shade(0.16)}))
	itemBase = s.Of(row, s.Gap(8), s.Padding(6, 8))
	// itemLook lights the row under the pointer or keys.
	itemLook = s.Of(filled, s.Background(s.Palette.SurfaceHover.Alpha(0)), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Focused(s.Background(s.Palette.SurfaceHover)))
	openLook = s.Of(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)))
)

// menu is a menu button's parts; opening it plays Open.
func menu(component string) (*ui.MenuParts, *ui.Signal[bool]) {
	open := ui.NewSignal(false)
	ui.Watch(open.Get, func(on, _ bool) {
		if on {
			sound.Play(sound.Open)
			kit.Log(component, "opened")
		}
	})
	return ui.MenuBase(open), open
}

// menuPanel styles a panel that scales in from x.
func menuPanel(panel ui.Element, base s.Attr, x float32) {
	panel.BaseStyle(panelBase, base).Style(panelLook, rounded(1), s.Origin(x, 0))
	kit.Arrive(panel, kit.From{Scale: 0.95, Fade: 1}, 0)
}

// menuRows scrolls the items past height.
func menuRows(height float32, items func()) {
	ui.Column().BaseStyle(s.Gap(2), s.MaxHeight(height)).Style(filled, s.Overflow(s.Scroll)).Children(items)
}

// choiceItem is a menu row whose check shows the choice.
func choiceItem(m *ui.MenuParts, label func() string, on func() bool, lead func(), pick func()) {
	item := kit.Press(m.Item().BaseStyle(itemBase).Role(ui.RoleMenuItemRadio).Label(label).Checked(on).Style(itemLook, rounded(1)))
	item.OnClick(pick).Children(func() {
		lead()
		ui.Text(label).Style(size(0.85), s.Grow(1), single)
		glyph("check", 14).Style(s.TextColor(s.Palette.Accent), s.Opacity(func() float32 { return unit(on()) }))
	})
}

// chevron turns over while open.
func chevron(dip float32, open *ui.Signal[bool]) {
	glyph("chevron-down", dip).Style(muted, eased, s.When(open, s.Rotate(180)))
}
