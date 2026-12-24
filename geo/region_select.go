package geo

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Country is a country and its regions.
type Country struct {
	ID, Name string
	Regions  []string
}

// RegionSelectOptions word the two pickers.
type RegionSelectOptions struct{ Country, Region string }

var (
	menuBase = s.Of(s.MinWidth(224), s.Padding(4))
	menuLook = s.Of(edge, s.Background(s.Palette.Background), s.Origin(0, 0),
		s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: kit.Shade(0.16)}))
	regionLook = s.Of(pill, edge, plain, s.TextColor(s.Palette.Text), s.Checked(s.Background(s.Palette.Accent),
		s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
)

// RegionSelect picks a country's ID, then a region; cue Select.
func RegionSelect[V ui.ListValue[Country]](countries V, country, region *ui.Signal[string], o RegionSelectOptions) ui.Element {
	def(&o.Country, "Country")
	def(&o.Region, "Region")
	list := listed(countries, func(k Country) string { return k.ID }, fmt.Sprintf("geo: RegionSelect %q", o.Country), func(all []Country) {
		for _, k := range all {
			if len(k.Regions) == 0 {
				panic(fmt.Sprintf("geo: RegionSelect country %q needs regions", k.Name))
			}
			unique("RegionSelect", k.Regions)
		}
		unique("RegionSelect", column(all, func(k Country) string { return k.Name }))
	})
	bad := fmt.Sprintf("geo: RegionSelect %q needs a listed country and a region", o.Country)
	if country == nil || region == nil {
		panic(bad)
	}
	now := checked(func() Country {
		i := list.index(country.Get())
		if i < 0 {
			panic(bad)
		}
		k := list.all.Get()[i]
		if at := region.Get(); at != "" && !slices.Contains(k.Regions, at) {
			panic(fmt.Sprintf("geo: RegionSelect region %q is not in %q", at, k.Name))
		}
		return k
	})
	root := card(s.Gap(12), s.Padding(16))
	return root.Children(func() {
		caption := func(text string) { kit.Muted(text).Style(rem(0.72), bold, filled, single) }
		caption(o.Country)
		countryMenu(o.Country, list, now, func(id string) {
			// The old region would not be in the new country.
			region.Set("")
			country.Set(id)
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("RegionSelect", "country", "index", list.index(id))
		})
		caption(o.Region)
		ui.DynamicOn(country.Get, func(id string) {
			own := list.follow(id)
			regions := func() []string { return own().Regions }
			ui.Box().BaseStyle(row, s.Gap(6)).Style(filled, s.Wrap(true)).Role(ui.RoleRadioGroup).Label(o.Region).Children(func() {
				arrive := kit.Stagger()
				ui.For(regions, func(name string) string { return name }, func(name string) {
					b := kit.Press(ui.ButtonBase().BaseStyle(row, s.Padding(4, 12)).Style(regionLook).
						Label(name).Role(ui.RoleRadio).Checked(func() bool { return region.Get() == name }))
					b.OnClick(func() {
						if region.Peek() == name {
							return
						}
						region.Set(name)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("RegionSelect", "region", "index", slices.Index(now.Peek().Regions, name))
					})
					arrive(b).Children(func() { capped(ui.Text(name), 48).Style(rem(0.78), bold) })
				})
			})
		})
	})
}

// countryMenu is the button and menu of countries.
func countryMenu(label string, list roster[Country], now *ui.Memo[Country], choose func(id string)) {
	open := ui.NewSignal(false)
	ui.Watch(open.Get, func(on, _ bool) {
		if on {
			sound.Play(sound.Open)
			kit.Log("RegionSelect", "opened")
		}
	})
	name := func() string { return now.Get().Name }
	m := ui.MenuBase(open)
	kit.Press(m.Trigger.BaseStyle(row, s.Gap(8), s.Padding(8, 12)).Label(name).
		Style(filled, round(1), edge, plain, s.When(open, s.Background(s.Palette.SurfaceHover)))).Children(func() {
		glyph("globe", 16).Style(accent)
		ui.Text(name).ContentTransition(ui.ContentTransition{}).Style(rem(0.86), bold, rest, s.SingleLine(true))
		glyph("chevron-down", 14).Style(muted, eased, s.When(open, s.Rotate(180)))
	})
	m.Popup(func(panel ui.Element) {
		panel.BaseStyle(menuBase).Style(menuLook, round(1)).Label(label)
		kit.Arrive(panel, kit.From{Scale: 0.95, Fade: 1}, 0)
		ui.Column().BaseStyle(listBase, s.MaxHeight(256)).Style(filled, s.Overflow(s.Scroll)).Children(func() {
			list.each(list.ids, func(id string, country func() Country) {
				on := func() bool { return now.Get().ID == id }
				name := func() string { return country().Name }
				item := m.Item().BaseStyle(row, s.Gap(8), s.Padding(6, 8)).Label(name).Role(ui.RoleMenuItemRadio).Checked(on)
				kit.Press(item.FocusRing(false).Style(filled, kept, round(1), lit, s.Focused(s.Background(s.Palette.SurfaceHover))))
				item.OnClick(func() {
					if now.Peek().ID != id {
						choose(id)
					}
				}).Children(func() {
					ui.Text(name).Style(rem(0.84), rest, s.SingleLine(true))
					ui.Show(on, func() { glyph("check", 14).Style(accent) })
				})
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Offset: 4})
}
