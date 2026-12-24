package geo

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Store is a shop shown on the locator.
type Store struct {
	ID, Name, Address string
	At                Point
	Open              bool
}

// StoreLocatorOptions word the list.
type StoreLocatorOptions struct {
	Label, Open, Closed string
	// From follows and adds distances; nil shows none.
	From     func() Point
	Imperial bool
	Units    Units
}

// StoreLocator lists stores and centers its map on picked.
func StoreLocator[V ui.ListValue[Store]](stores V, picked *ui.Signal[string], o StoreLocatorOptions) ui.Element {
	def(&o.Label, "Stores")
	def(&o.Open, "Open")
	def(&o.Closed, "Closed")
	o.Units.fill()
	bad := fmt.Sprintf("geo: StoreLocator %q needs stores and a picked store", o.Label)
	if picked == nil {
		panic(bad)
	}
	list := listed(stores, func(k Store) string { return k.ID }, fmt.Sprintf("geo: StoreLocator %q", o.Label), func(all []Store) {
		if len(all) == 0 {
			panic(bad)
		}
		for _, k := range all {
			valid("StoreLocator", k.Name, k.At)
		}
		unique("StoreLocator", column(all, func(k Store) string { return k.Name }))
	})
	at := checked(func() int {
		i := list.index(picked.Get())
		if i < 0 && picked.Get() != "" {
			panic(fmt.Sprintf("geo: StoreLocator %q has no store %q", o.Label, picked.Get()))
		}
		return i
	})
	from := origin("StoreLocator", o.Label, o.From)
	root := card().Style(clip).Label(o.Label)
	return root.Children(func() {
		storeMap(o.Label, list.all, at, from)
		ui.Column().BaseStyle(listBase, s.Padding(8)).Style(filled).Role(ui.RoleList).Label(o.Label).Children(func() {
			arrive := kit.Stagger()
			list.each(list.ids, func(id string, store func() Store) {
				on := func() bool { return picked.Get() == id }
				b := kit.Press(ui.ButtonBase().BaseStyle(pickBase).Style(filled, round(1), lit, chosen).
					Label(func() string { return store().Name }).Checked(on))
				b.OnClick(func() {
					if picked.Peek() == id {
						return
					}
					picked.Set(id)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("StoreLocator", "picked", "index", list.index(id))
				})
				arrive(b).Children(func() { storeRow(store, on, from, o) })
			})
		})
	})
}

// storeRow is a store's mark, lines, distance and state.
func storeRow(store func() Store, on func() bool, from *ui.Memo[Point], o StoreLocatorOptions) {
	tile(always("store"), pick(on, s.Palette.Danger, s.Palette.Accent), 8)
	ui.Column().BaseStyle(s.Gap(1)).Style(rest).Children(func() {
		ui.Text(func() string { return store().Name }).Style(rem(0.84), bold, filled, single)
		address := func() string { return store().Address }
		when(address, func() { kit.Muted(address).Style(rem(0.74), filled, single) })
	})
	ui.Column().BaseStyle(s.Gap(1), s.Align(s.End)).Style(kept).Children(func() {
		if from != nil {
			capped(ui.Text(func() string { return span(haversine(from.Get(), store().At), o.Imperial, o.Units) }), 24).
				Style(rem(0.74), bold)
		}
		open := func() bool { return store().Open }
		capped(ui.Text(pick(open, o.Open, o.Closed)), 24).
			Style(rem(0.7), bold, s.TextColor(pick(open, s.Palette.Success, s.Palette.Danger)))
	})
}

// storeMap pans to the picked store.
func storeMap(name string, stores *ui.Memo[[]Store], at *ui.Memo[int], from *ui.Memo[Point]) {
	points := ui.NewMemoFunc(func() []Point {
		pts := column(stores.Get(), func(k Store) Point { return k.At })
		if from != nil {
			pts = append(pts, from.Get())
		}
		return pts
	}, nil)
	aim := func() Point {
		if i := at.Get(); i >= 0 {
			return stores.Get()[i].At
		}
		return middle(points.Get())
	}
	// shown is unwrapped, so the map pans the short way.
	shown := ui.Untrack(aim).Lng
	lat := ui.AnimateTo(func() float32 { return float32(aim().Lat) }, ui.Smooth)
	lng := ui.AnimateTo(func() float32 {
		shown += wrap(aim().Lng - shown)
		return float32(shown)
	}, ui.Smooth)
	m := ui.Box().BaseStyle(s.Height(176)).Style(filled).Role(ui.RoleImage).Label(name)
	m.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		// One step out keeps every store in view.
		_, zoom := fit(points.Peek(), r)
		zoom--
		center := Point{float64(lat.Peek()), wrap(float64(lng.Peek()))}
		terrain(p, r, t, center, zoom)
		if from != nil {
			x, y := project(center, from.Peek(), zoom, r)
			var halo, dot ui.Path
			p.FillPath(halo.Circle(x, y, t.Space(3)), t.Accent.Alpha(0.2))
			p.FillPath(dot.Circle(x, y, t.Space(1.5)), t.Accent)
		}
		all, on := stores.Peek(), at.Peek()
		for i, k := range all {
			if i != on {
				x, y := project(center, k.At, zoom, r)
				pin(p, x, y, t.Space(3), t.TextMuted, t.Background)
			}
		}
		if on >= 0 {
			x, y := project(center, all[on].At, zoom, r)
			pin(p, x, y, t.Space(4.5), t.Danger, t.Background)
		}
	}))
	repaint(m, points.Get)
	repaint(m, at.Get)
	repaint(m, func() float32 { return lat.Get() + lng.Get() })
}
