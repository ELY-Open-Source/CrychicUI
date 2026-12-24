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

// Address is a street line and its city.
type Address struct{ ID, Line, City string }

// AddressLookupOptions word the lookup; Join formats line and city.
type AddressLookupOptions struct{ Placeholder, Empty, Join string }

// AddressLookup suggests addresses as you type; chosen holds an ID.
func AddressLookup[V ui.ListValue[Address]](query *ui.Signal[string], addresses V, chosen *ui.Signal[string], o AddressLookupOptions) ui.Element {
	def(&o.Placeholder, "Start typing an address")
	def(&o.Empty, "No matching addresses")
	def(&o.Join, "%s, %s")
	full := func(a Address) string { return fmt.Sprintf(o.Join, a.Line, a.City) }
	bad := fmt.Sprintf("geo: AddressLookup %q needs a query and a listed chosen address", o.Placeholder)
	if query == nil || chosen == nil {
		panic(bad)
	}
	list := listed(addresses, func(a Address) string { return a.ID }, fmt.Sprintf("geo: AddressLookup %q", o.Placeholder), func(all []Address) {
		for _, a := range all {
			if strings.TrimSpace(a.Line) == "" || strings.TrimSpace(a.City) == "" {
				panic(fmt.Sprintf("geo: AddressLookup address %q needs a line and a city", a.Line))
			}
		}
		unique("AddressLookup", column(all, full))
	})
	pick := checked(func() string {
		id := chosen.Get()
		if id == "" {
			return ""
		}
		i := list.index(id)
		if i < 0 {
			panic(bad)
		}
		return full(list.all.Get()[i])
	})
	asked := func() string { return strings.TrimSpace(query.Get()) }
	hits := ui.NewMemoFunc(func() []string {
		q := asked()
		if q == "" || pick.Get() != "" {
			return nil
		}
		var ids []string
		for _, a := range list.all.Get() {
			line, _ := kit.IndexFold(a.Line, q)
			city, _ := kit.IndexFold(a.City, q)
			if (line >= 0 || city >= 0) && len(ids) < 5 {
				ids = append(ids, a.ID)
			}
		}
		return ids
	}, slices.Equal)
	root := card(s.Gap(8), s.Padding(12))
	return root.Children(func() {
		field("house", o.Placeholder, query, round(1)).OnChange(func() {
			// Editing away from the pick clears it.
			if chosen.Peek() != "" && query.Peek() != pick.Peek() {
				chosen.Set("")
			}
			root.SetChanged()
			kit.Log("AddressLookup", "query", "runes", utf8.RuneCountInString(query.Peek()))
		})
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			ui.Show(func() bool { return pick.Get() != "" }, func() {
				line := ui.Box().BaseStyle(row, s.Gap(8), s.Padding(8)).Style(filled, round(1), s.Background(s.Palette.Success.Alpha(0.1)))
				kit.Arrive(line, kit.From{Y: -4, Fade: 1}, 0).Children(func() {
					glyph("circle-check", 16).Style(s.TextColor(s.Palette.Success))
					ui.Text(pick).Style(rem(0.8), bold, rest)
				})
			})
			arrive := kit.Stagger()
			list.each(hits.Get, func(id string, address func() Address) {
				b := kit.Press(ui.ButtonBase().BaseStyle(pickBase).Style(filled, round(1), lit).
					Label(func() string { return full(address()) }))
				b.OnClick(func() {
					query.Set(full(address()))
					chosen.Set(id)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("AddressLookup", "chose", "index", list.index(id))
				})
				arrive(b).Children(func() {
					glyph("map-pin", 16).Style(accent)
					ui.Column().BaseStyle(s.Gap(1)).Style(rest).Children(func() {
						marking(func() string { return address().Line }, asked).Style(rem(0.84))
						kit.Muted(func() string { return address().City }).Style(rem(0.72), filled, single)
					})
				})
			})
			ui.Show(func() bool { return asked() != "" && pick.Get() == "" && len(hits.Get()) == 0 }, func() {
				ui.Box().BaseStyle(row, s.Gap(8), s.Padding(12, 8)).Style(filled).Children(func() {
					glyph("search-x", 16).Style(muted)
					kit.Muted(o.Empty).Style(rem(0.8), rest)
				})
			})
		})
	})
}
