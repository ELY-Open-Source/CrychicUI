package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	triggerBase = s.Of(line, s.Justify(s.SpaceBetween), s.MinWidth(140), s.Gap(8), s.Padding(6, 12))
	triggerLook = s.Of(quickly, s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)))
	chevronLook = s.Of(small, snappy, s.TextColor(s.Palette.TextMuted))

	panelBase = s.Padding(4)
	panelLook = s.Of(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: kit.Shade(0.18)}))

	hot       = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
	entryBase = s.Of(line, s.Gap(8), s.Padding(6, 10))
	entryLook = s.Of(quickly, s.TextColor(s.Palette.Text))

	// MyGo ignores the margin of a popup's panel.
	under = ui.Placement{Side: ui.SideBottom, Offset: 4}
)

// trigger styles a button that opens a popup below it.
func trigger(b ui.Element, open func() bool, content func()) ui.Element {
	return b.BaseStyle(triggerBase).Style(triggerLook, s.Radius(kit.Radius(1))).Children(func() {
		content()
		ui.Icon(icon.Must("chevron-down")).Style(chevronLook, s.When(open, s.Rotate(180)))
	})
}

// panel styles root's popup panel, which scales in.
func panel(p, root ui.Element) ui.Element {
	size := root.Size()
	p.BaseStyle(panelBase).Style(panelLook, s.Radius(corner(0, 2)), s.MinWidth(func() float32 { return size.Get().Width }))
	return kit.Arrive(p, kit.From{Y: -4, Scale: 0.96, Fade: 1}, 0)
}

// optionList bounds a popup's options and scrolls the rest.
func optionList(rows func(list ui.Element)) {
	list := ui.Column().BaseStyle(s.MaxHeight(288)).Style(s.Width(s.Fill), s.Overflow(s.Scroll))
	list.Children(func() { rows(list) })
}

// entry styles a popup row whose check pops in.
func entry(item ui.Element, label string, chosen func() bool) ui.Element {
	return item.Label(label).BaseStyle(entryBase).Style(entryLook, s.Radius(kit.Radius(1))).Children(func() {
		ui.Text(label).Style(single, s.Grow(1))
		ui.Icon(icon.Must("check")).Style(small, pops(chosen))
	})
}

// picks are a select's options, shown under labels.
type picks struct {
	sel      *ui.SelectParts[string]
	list     ui.Element
	selected *ui.Signal[string]
}

// option is the row choosing value.
func (p picks) option(value, label string) ui.Element {
	row := entry(p.sel.Item(value), label, func() bool { return p.selected.Get() == value })
	if p.selected.Peek() == value {
		p.scrollTo(row)
	}
	// MyGo's hover also takes rows that scroll under the pointer.
	row.OnHover(func(bool) {}).OnPointerMove(func(float32, float32) {
		if !row.Focused() {
			row.Focus(ui.FocusOptions{NoRing: true, PreventScroll: true})
		}
	})
	return row.FocusRing(false).Style(s.Focused(hot))
}

// scrollTo shows row, the choice, once it is laid out.
func (p picks) scrollTo(row ui.Element) {
	// ScrollIntoView falls short while the panel scales in.
	size := row.Size()
	ui.Watch(func() bool { return size.Get().Height > 0 }, func(laid, _ bool) {
		if laid {
			r, view := row.LayoutBounds(), p.list.LayoutBounds()
			p.list.ScrollTo(0, max(0, r.Y+r.H-view.Y-view.H))
		}
	})
}

// selectOne is a select whose popup scales in.
func selectOne(label string, selected *ui.Signal[string], shown func() string, changes, log func(), rows func(picks)) ui.Element {
	c, sel := ui.Current(), ui.SelectBase(selected)
	root := trigger(sel.Trigger.Label(label).Value(shown), sel.Open, func() { ui.Text(shown).Style(single) })
	sel.Popup(func(p ui.Element) {
		panel(p, root)
		// A hidden text names it, unseen by Find.
		p.LabelledBy(ui.Text(label).Hidden(true))
		optionList(func(list ui.Element) { rows(picks{sel, list, selected}) })
		// An option that goes with the highlight leaves no keys.
		ui.Effect(func() {
			changes()
			c.Post(func() {
				if sel.Open() && !c.FocusInOverlay() {
					p.Focus(ui.FocusOptions{NoRing: true})
				}
			})
		})
	}, under)
	return edited(root, sound.Select, log)
}
