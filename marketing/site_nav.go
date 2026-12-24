package marketing

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NavLink is one page of a SiteNav.
type NavLink struct{ ID, Label string }

// SiteNavOptions word the bar; Menu labels the narrow menu button.
type SiteNavOptions struct{ Menu string }

var (
	navBase      = s.Of(across, s.Gap(12), s.Padding(10, 16))
	navLinkBase  = s.Of(s.Direction(s.Vertical), s.Align(s.Center), s.Gap(3), s.Padding(4, 8))
	navLinkLook  = s.Of(kept, snappy, muted, s.Hover(s.TextColor(s.Palette.Text), s.Background(s.Palette.SurfaceHover)), s.Checked(s.TextColor(s.Palette.Text)))
	navPanelBase = s.Of(s.MinWidth(192), s.Padding(4), s.Gap(2))
	navPanelLook = s.Of(edged, s.Origin(1, 0), s.Background(s.Palette.Background), s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: kit.Shade(0.16)}))
	navItemBase  = s.Of(across, s.Gap(8), s.Padding(6, 8))
)

// navFit is how a bar's parts share its width.
type navFit struct {
	compact       bool
	brand, action float32
}

// siteNav is a bar's links, active link and menu.
type siteNav struct {
	root   ui.Element
	links  []NavLink
	active *ui.Signal[string]
	open   *ui.Signal[bool]
}

// SiteNav folds its links into a menu; cue Open.
func SiteNav(brand string, links []NavLink, active *ui.Signal[string], act string, onAct func(), o SiteNavOptions) ui.Element {
	bad := fmt.Sprintf("marketing: SiteNav %q needs links, an action and an active link among them", brand)
	if blank(brand) || blank(act) || len(links) == 0 || active == nil || onAct == nil {
		panic(bad)
	}
	id := func(l NavLink) string { return l.ID }
	ui.Effect(func() {
		if at := active.Get(); at != "" && !slices.Contains(column(links, id), at) {
			panic(bad)
		}
	})
	distinct("SiteNav", brand, links, func(l NavLink) string { return l.Label }, id)
	def(&o.Menu, "Menu")
	root := ui.Box().BaseStyle(navBase).Style(filled, edged, s.Radius(kit.Radius(1.5)), s.Background(s.Palette.Background)).Role(ui.RoleToolbar)
	n := siteNav{root, links, active, ui.NewSignal(false)}
	fit := n.fit(brand, act)
	compact := func() bool { return fit.Get().compact }
	ui.Watch(compact, func(on, _ bool) {
		if !on {
			n.open.Set(false)
		}
	})
	return kit.Arrive(root, kit.From{Y: -8, Fade: 1}, 0).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8)).Style(kept).Children(func() {
			tile("sparkles", s.Palette.Accent, 8)
			say(brand, 0.95, bold, kept, line, s.MaxWidth(func() float32 { return fit.Get().brand }))
		})
		ui.Box().BaseStyle(across, s.Gap(4), s.Justify(s.Center)).Style(flexible).Children(func() {
			ui.Show(func() bool { return !compact() }, n.bar)
		})
		b := action(act, "", true, 60).Style(s.MaxWidth(func() float32 { return fit.Get().action }))
		kit.OnClick(b, sound.Tap, func() {
			kit.Log("SiteNav", "action")
			onAct()
		})
		menu := arrow(o.Menu, "menu").Expanded(n.open).Hidden(func() bool { return !compact() })
		menu.OnClick(func() {
			on := !n.open.Peek()
			n.open.Set(on)
			if on {
				sound.Play(sound.Open)
			}
			kit.Log("SiteNav", "menu", "open", on)
		})
		ui.PopoverBase(menu, n.open, n.panel, ui.Placement{Offset: 4})
	})
}

// fit measures the texts and folds links that lack room.
func (n siteNav) fit(brand, act string) *ui.Memo[navFit] {
	c, size := ui.Current(), n.root.Size()
	return ui.NewMemo(func() navFit {
		t, w := c.Theme(), size.Get().Width
		bold := func(text string, rem float32) float32 {
			return c.ShapeText(text, s.Of(s.FontSize(t.Rem(rem)), s.FontWeight(s.Bold)), 0).Width
		}
		need := float32(len(n.links)-1) * t.Space(1)
		for _, l := range n.links {
			need += bold(l.Label, 0.82) + 2*t.Space(2)
		}
		mark, pad := t.Space(10), 2*t.Space(4)
		brandText, actText := min(bold(brand, 0.95), t.Space(40)), min(bold(act, 0.84), t.Space(60))
		// Room left for links beside brand, action, padding and gaps.
		room := w - pad - 2 - mark - brandText - actText - pad - 2*t.Space(3)
		f := navFit{compact: w > 0 && room < need, brand: t.Space(40), action: t.Space(60) + pad}
		if !f.compact {
			return f
		}
		// Brand and action share what Menu leaves.
		if free := w - pad - 2 - 3*t.Space(3) - t.Space(9) - mark - pad; brandText+actText > free {
			label := max(t.Space(6), min(actText, max(free-brandText, free/2)))
			f.action, f.brand = label+pad, max(t.Space(6), free-label)
		}
		return f
	})
}

func (n siteNav) pick(i int) {
	id := n.links[i].ID
	n.open.Set(false)
	if n.active.Peek() == id {
		return
	}
	n.active.Set(id)
	n.root.SetChanged()
	sound.Play(sound.Tap)
	kit.Log("SiteNav", "picked", "index", i)
}

// bar shows the links, the active one underlined.
func (n siteNav) bar() {
	for i, l := range n.links {
		on := func() bool { return n.active.Get() == l.ID }
		ui.ButtonBase().BaseStyle(navLinkBase).Style(navLinkLook, s.Radius(kit.Radius(1))).Label(l.Label).Checked(on).
			OnClick(func() { n.pick(i) }).Children(func() {
			say(l.Label, 0.82, bold, kept, s.NoWrap(true))
			ui.Box().BaseStyle(s.Height(2)).Style(pill, s.Background(s.Palette.Accent), widening(0, 5, on))
		})
	}
}

// panel lists the links in the menu.
func (n siteNav) panel(panel ui.Element) {
	panel.BaseStyle(navPanelBase).Style(navPanelLook, s.Radius(kit.Radius(1)))
	kit.Arrive(panel, kit.From{Scale: 0.95, Fade: 1}, 0)
	ui.ScrollView().Style(filled, s.MaxHeight(kit.Space(72)), s.Gap(kit.Space(0.5))).Children(func() {
		for i, l := range n.links {
			on := func() bool { return n.active.Get() == l.ID }
			item := kit.Press(ui.ButtonBase().BaseStyle(navItemBase).Style(filled, kept, picked, s.Radius(kit.Radius(1)),
				s.Hover(s.Background(s.Palette.SurfaceHover))).Label(l.Label).Checked(on))
			item.OnClick(func() { n.pick(i) }).Children(func() {
				say(l.Label, 0.85, bold, restLine)
				glyph("check", 14).Style(accented, s.Opacity(0), s.When(on, s.Opacity(1)))
			})
		}
	})
}
