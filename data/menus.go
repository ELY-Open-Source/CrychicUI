package data

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	menuBase = s.Of(s.Width(192), s.Padding(4))
	menuLook = s.Of(edge, s.Background(s.Palette.Background), s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: kit.Shade(0.16)}))
	itemBase = s.Of(across, s.Gap(8), s.Padding(6, 10))
	itemLook = s.Of(filled, s.Focused(s.Background(s.Palette.SurfaceHover)))
	below    = ui.Placement{Side: ui.SideBottom, Offset: 4}
)

func actionID(a Action) string { return a.ID }

// actionsValid checks actions have labels and known icons.
func actionsValid(component string, actions []Action) {
	if len(actions) == 0 {
		panic(fmt.Sprintf("data: %s needs actions", component))
	}
	for _, a := range actions {
		if a.Label == "" {
			panic(fmt.Sprintf("data: %s actions need labels", component))
		}
		icon.Must(a.Icon)
	}
	withIDs("data: "+component, actions, actionID)
	kit.Unique(actions, actionID, "data: "+component)
}

// menu opens a panel of actions under trigger b.
func menu(root, b ui.Element, component, label string, actions func() []Action, open *ui.Signal[bool], pick func(id string)) {
	// The menu drives shown; open's own changes stay silent.
	shown := mirror(open.Get)
	ui.Watch(shown.Get, func(on, _ bool) {
		if on == open.Peek() {
			return
		}
		open.Set(on)
		root.SetChanged()
		if on {
			sound.Play(sound.Open)
		}
		kit.Log(component, "toggled", "open", on)
	})
	m := b.MenuBase(shown)
	m.Popup(func(panel ui.Element) {
		panel.BaseStyle(menuBase).Style(menuLook, rounded(1)).Label(label)
		kit.Arrive(panel, kit.From{Scale: 0.95, Fade: 1}, 0)
		for _, a := range ui.Untrack(actions) {
			kit.Press(m.Item().BaseStyle(itemBase).Style(itemLook, rounded(1)).Label(a.Label).FocusRing(false).OnClick(func() {
				pick(a.ID)
			})).Children(func() {
				glyph(a.Icon)
				ui.Text(a.Label)
			})
		}
	}, below)
}
