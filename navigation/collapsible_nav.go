package navigation

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CollapsibleNavOptions tune a CollapsibleNav.
type CollapsibleNavOptions struct {
	// Collapse and Expand name the toggle button.
	Collapse, Expand string
}

var (
	foldBase = s.Of(upward, s.Gap(2), s.Padding(8))
	foldLook = s.Of(s.Overflow(s.Clip), s.NoShrink(true))
)

// CollapsibleNav folds a side nav to icons.
func CollapsibleNav(label string, list []NavItem, active *ui.Signal[string], open *ui.Signal[bool], o CollapsibleNavOptions) ui.Element {
	items("CollapsibleNav", label, list, active)
	if open == nil {
		panic("navigation: CollapsibleNav needs an open state")
	}
	def(&o.Collapse, "Collapse")
	def(&o.Expand, "Expand")
	k, thin, wide := follow(open.Get, ui.Bouncy), kit.Space(16), kit.Space(56)
	pick := func(yes, no string) func() string {
		return func() string {
			if open.Get() {
				return yes
			}
			return no
		}
	}
	name, face := pick(o.Collapse, o.Expand), pick("panel-left-close", "panel-left-open")
	root := ui.Column().BaseStyle(foldBase).FocusGroup(ui.Vertical).Label(label).
		Style(foldLook, s.Width(func() float32 { return thin() + (wide()-thin())*k.Get() }))
	return root.Children(func() {
		b := ui.ButtonBase().Label(name).Tooltip(name).Expanded(open).BaseStyle(navBase).Style(fill, hovers, s.Radius(kit.Radius(1)))
		kit.OnClick(kit.Press(b), sound.Toggle, func() {
			open.Set(!open.Peek())
			root.SetChanged()
			kit.Log("CollapsibleNav", "toggled", "open", open.Peek())
		}).Children(func() {
			ui.Row().BaseStyle(navFace).Style(fill).Children(func() {
				ui.Icon(func() *ui.SVG { return icon.Must(face()) }).Style(small).ContentTransition(ui.ContentTransition{})
				ui.Text(name).Style(single, muted, ui.LiveOpacity(func() float32 { return share(k) }))
			})
		})
		navList(root, "CollapsibleNav", list, active, func() float32 { return 1 - k.Get() })
	})
}
