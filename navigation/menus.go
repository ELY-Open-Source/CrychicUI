package navigation

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	panelBase = s.Of(upward, s.Padding(8), s.Gap(2))
	panelLook = s.Of(s.Background(s.Palette.Background), framed,
		s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: kit.Shade(0.18)}))
	bodyBase = s.Of(upward, s.Gap(2))
	itemLook = s.Of(fill, clear, s.Hover(lit), s.Focused(lit))
	itemFace = s.Of(across, s.Gap(8))
	markBox  = s.Of(center, s.Size(16, 16))
	turned   = s.Rotate(180)
)

// dropdown is a menu button reporting the user's moves.
func dropdown(component string, open *ui.Signal[bool]) *ui.MenuParts {
	// Its own signal tells the user's moves from the app's.
	shown := ui.NewSignal(open.Peek())
	m := ui.MenuBase(shown)
	ui.Watch(open.Get, func(on, _ bool) { shown.Set(on) })
	ui.Watch(shown.Get, func(on, _ bool) {
		if on == open.Peek() {
			return
		}
		open.Set(on)
		moved(m.Trigger, component, on)
	})
	return m
}

// moved reports a menu the user opened or closed.
func moved(root ui.Element, component string, on bool) {
	if on {
		sound.Play(sound.Open)
	}
	root.SetChanged()
	kit.Log(component, "open", on)
}

// popup makes m's panel arrive, with body width units wide.
func popup(m *ui.MenuParts, width float32, body func()) {
	r, w := kit.Radius(1), kit.Space(width)
	m.Popup(func(panel ui.Element) {
		panel.BaseStyle(panelBase).Style(panelLook, s.Radius(r))
		in := ui.Column().BaseStyle(bodyBase)
		if width > 0 {
			in.Style(s.Width(w))
		}
		kit.Arrive(in, kit.From{Scale: 0.96, Fade: 1}, 0).Children(body)
	})
}

// menuRow styles an item of m; choosing it runs onPick.
func menuRow(item ui.Element, label string, cue sound.Cue, onPick func()) ui.Element {
	item.Label(label).BaseStyle(rowPad).Style(itemLook, s.Radius(kit.Radius(1)))
	return kit.OnClick(kit.Press(item), cue, onPick)
}

// linkRow is a menu item showing label.
func linkRow(m *ui.MenuParts, label string, onPick func()) {
	menuRow(m.Item(), label, sound.Tap, onPick).Children(func() { ui.Text(label).Style(single, fill) })
}

// checked is a menu item with a popping check.
func checked(m *ui.MenuParts, label string, on func() bool, cue sound.Cue, lead, onPick func()) {
	menuRow(m.Item(), label, cue, onPick).Role(ui.RoleMenuItemRadio).Checked(on).Children(func() {
		ui.Row().BaseStyle(itemFace).Style(fill).Children(func() {
			if lead != nil {
				lead()
			}
			ui.Text(label).Style(single, s.Grow(1))
			ui.Box().BaseStyle(markBox).Children(func() {
				ui.Show(on, func() { kit.Arrive(glyph("check").Style(accent), kit.From{Scale: 0.5, Fade: 1}, 0) })
			})
		})
	})
}

// opening styles a trigger tinted while open or hovered.
func opening(trigger ui.Element, label string, open func() bool) ui.Element {
	return kit.Press(trigger.Label(label).Style(start, hovers, s.When(open, lit), s.Radius(kit.Radius(1))))
}

// chevron points up while open.
func chevron(open func() bool) { glyph("chevron-down").Style(snappy, s.When(open, turned)) }

var openerBase = s.Of(line, s.Gap(4), s.Padding(6, 10))

// opener is a menu trigger whose chevron turns while open.
func opener(trigger ui.Element, label string, open func() bool, link bool) {
	trigger.BaseStyle(openerBase)
	if link {
		kit.Press(trigger.Label(label).Style(start, accent, s.Radius(kit.Radius(1))))
	} else {
		opening(trigger, label, open)
	}
	trigger.Children(func() {
		ui.Text(label).Style(single)
		chevron(open)
	})
}
