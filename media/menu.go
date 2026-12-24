package media

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	openerBase = s.Of(line, s.NoShrink(true), s.Gap(6), s.Padding(6, 12))
	openerLook = s.Of(s.AlignSelf(s.Start), pill, edged, hoverable)
	opened     = s.Background(s.Palette.SurfaceHover)
	panelBase  = s.Of(s.MinWidth(144), s.Padding(4))
	panelLook  = s.Of(s.Background(s.Palette.Background), edged, s.Origin(0, 0), s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: kit.Shade(0.16)}))
	itemBase   = s.Of(line, s.Gap(8), s.Padding(6, 10))
	itemLook   = s.Of(wide, hoverable, s.Focused(s.Background(s.Palette.SurfaceHover)))
)

// menu is a pill opening a list, checking one.
func menu[K comparable](component, label string, items func() []K, same func(K) K, name func(K) string, at *ui.Signal[K], open *ui.Signal[bool]) ui.Element {
	// shown differs from open by the user only.
	shown, pressed := ui.NewSignal(open.Peek()), false
	m := ui.MenuBase(shown)
	b := m.Trigger
	b.OnPointer(func(ev ui.PointerEvent) { pressed = pressed || ev.Kind == ui.PointerPress && ev.Button == 0 })
	ui.Watch(open.Get, func(on, _ bool) { shown.Set(on) })
	ui.Watch(shown.Get, func(on, _ bool) {
		byTrigger := pressed
		pressed = false
		if on == open.Peek() {
			return
		}
		open.Set(on)
		b.SetChanged()
		switch {
		case on:
			sound.Play(sound.Open)
		case byTrigger:
			sound.Play(sound.Close)
		default:
			kit.Log(component, "dismissed")
			return
		}
		kit.Log(component, "toggled", "open", on)
	})
	now := func() string { return name(at.Get()) }
	kit.Press(b.BaseStyle(openerBase).Label(func() string { return label + ": " + now() }).Tooltip(label)).
		Style(openerLook, s.When(open, opened)).Children(func() {
		ui.Text(now).ContentTransition(ui.ContentTransition{})
		ui.Icon(icon.Must("chevron-down")).Style(small, snappy, s.When(open, s.Rotate(180)))
	})
	m.Popup(func(panel ui.Element) {
		panel.BaseStyle(panelBase).Style(panelLook, s.Radius(kit.Radius(1))).Label(label)
		kit.Arrive(panel, kit.From{Scale: 0.95, Fade: 1}, 0)
		ui.For(items, same, func(k K) {
			on := func() bool { return at.Get() == k }
			item := kit.Press(m.RadioItem(at, k).BaseStyle(itemBase).Label(name(k))).FocusRing(false).Style(itemLook, s.Radius(kit.Radius(1)))
			if at.Peek() == k {
				item.AutoFocus()
			}
			item.OnClick(func() {
				open.Set(false)
				b.SetChanged()
				sound.Play(sound.Select)
				kit.Log(component, "chose", "index", place(items(), same, k))
			}).Children(func() {
				ui.Box().Style(small).Children(func() {
					ui.Show(on, func() {
						kit.Arrive(glyph("check").Style(s.TextColor(s.Palette.Accent)), kit.From{Scale: 0.4, Fade: 1}, 0)
					})
				})
				ui.Text(name(k)).Style(single)
			})
		})
	})
	return b
}
