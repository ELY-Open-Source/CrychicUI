package geo

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LocationSearchOptions word the search.
type LocationSearchOptions struct {
	Placeholder, Empty string
	// From follows and adds distances; nil shows none.
	From     func() Point
	Imperial bool
	Units    Units
}

// LocationSearch filters by name or address; picked is an ID.
func LocationSearch[V ui.ListValue[Place]](query *ui.Signal[string], places V, picked *ui.Signal[string], o LocationSearchOptions) ui.Element {
	def(&o.Placeholder, "Search places")
	def(&o.Empty, "No places found")
	o.Units.fill()
	list := listed(places, func(p Place) string { return p.ID }, fmt.Sprintf("geo: LocationSearch %q", o.Placeholder), func(all []Place) {
		for _, p := range all {
			checkPlace("LocationSearch", p)
		}
		unique("LocationSearch", column(all, func(p Place) string { return p.Name }))
	})
	if query == nil || picked == nil {
		panic("geo: LocationSearch needs a query and a picked place")
	}
	from := origin("LocationSearch", o.Placeholder, o.From)
	asked := func() string { return strings.TrimSpace(query.Get()) }
	hits := ui.NewMemoFunc(func() []string {
		q := asked()
		var ids []string
		for _, p := range list.all.Get() {
			name, _ := kit.IndexFold(p.Name, q)
			address, _ := kit.IndexFold(p.Address, q)
			if name >= 0 || address >= 0 {
				ids = append(ids, p.ID)
			}
		}
		return ids
	}, slices.Equal)
	root := card(s.Gap(12), s.Padding(12))
	return root.Children(func() {
		field("search", o.Placeholder, query, pill).OnChange(func() {
			root.SetChanged()
			kit.Log("LocationSearch", "query", "runes", utf8.RuneCountInString(query.Peek()))
		})
		ui.Column().BaseStyle(listBase).Style(filled).Role(ui.RoleList).Label(o.Placeholder).Children(func() {
			arrive := kit.Stagger()
			list.each(hits.Get, func(id string, place func() Place) {
				b := kit.Press(ui.ButtonBase().BaseStyle(pickBase).Style(filled, round(1), lit, chosen).
					Label(func() string { return place().Name }).Checked(func() bool { return picked.Get() == id }))
				b.OnClick(func() {
					if picked.Peek() == id {
						return
					}
					picked.Set(id)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("LocationSearch", "picked")
				})
				arrive(b).Children(func() {
					tile(func() string { return placeMark(place().Icon) }, always(s.Palette.Accent), 8)
					ui.Column().BaseStyle(s.Gap(1)).Style(rest).Children(func() {
						marking(func() string { return place().Name }, asked).Style(rem(0.84), bold)
						address := func() string { return place().Address }
						when(address, func() { marking(address, asked).Style(rem(0.74), muted) })
					})
					if from != nil {
						capped(kit.Muted(func() string { return span(haversine(from.Get(), place().At), o.Imperial, o.Units) }), 20).
							Style(rem(0.74))
					}
				})
			})
			ui.Show(func() bool { return len(hits.Get()) == 0 }, func() {
				ui.Column().BaseStyle(s.Gap(8), s.Align(s.Center), s.Padding(20, 0)).Style(filled).Children(func() {
					kit.Arrive(glyph("search-x", 24).Style(muted), kit.From{Scale: 0.7, Fade: 1}, 0)
					kit.Muted(o.Empty).Style(rem(0.84), filled, s.TextAlign(s.Center))
				})
			})
		})
	})
}

// origin follows a checked starting point; nil is none.
func origin(component, label string, from func() Point) *ui.Memo[Point] {
	if from == nil {
		return nil
	}
	return checked(func() Point {
		at := from()
		valid(component, label, at)
		return at
	})
}
