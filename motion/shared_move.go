package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SharedMoveOptions tune a SharedMove.
type SharedMoveOptions struct {
	// Back labels the button closing the detail; "Back" when empty.
	Back string
}

// shared is one SharedMove item's flight identity.
type shared struct {
	of *int
	id string
}

var (
	flyBase = s.Of(s.Direction(s.Horizontal), centered, s.NoShrink(true), s.Padding(12))
	flyLook = s.Of(chipLook, s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Scale(0.97)))
)

// SharedMove flies item open into its detail; "" lists all.
func SharedMove[V ui.ListValue[Item]](items V, open *ui.Signal[string], detail func(id string), o SharedMoveOptions) ui.Element {
	const want = "motion: SharedMove needs items, an open index from -1 and a detail"
	if empty[Item](items) || open == nil || detail == nil {
		panic(want)
	}
	if o.Back == "" {
		o.Back = "Back"
	}
	read := list[Item]("SharedMove", items)
	all := follow("SharedMove", func() []Item {
		rows := read()
		for _, it := range rows {
			if it.Text == "" {
				panic("motion: SharedMove items need text")
			}
			identified("SharedMove", it.ID)
		}
		return rows
	}, itemID)
	root, of := ui.Column().BaseStyle(s.Gap(8)), new(int)
	turn := func(to, event, id string) {
		open.Set(to)
		root.SetChanged()
		kit.Log("SharedMove", event, "id", id)
	}
	return root.Children(func() {
		ui.DynamicOn(func() string {
			id := open.Get()
			if _, ok := all.Get().at[id]; id != "" && !ok {
				panic(want)
			}
			return id
		}, func(id string) {
			if id == "" {
				each(all, func(id string, at func() spot[Item]) {
					text := func() string { return at().item.Text }
					row := ui.ButtonBase().BaseStyle(flyBase).Label(text).
						Style(flyLook, moving(ui.Snappy, shared{of, id}), s.Radius(kit.Radius(1)))
					kit.OnClick(row, sound.Open, func() { turn(id, "opened", id) }).Children(func() { ui.Text(text) })
				})
				return
			}
			at := find(all, id)
			kit.Card().BaseStyle(s.Padding(16), s.Gap(12), s.Align(s.Start)).Style(moving(ui.Snappy, shared{of, id})).Children(func() {
				ui.Text(func() string { return at().item.Text }).Style(bold, s.FontSize(kit.Rem(1.25)))
				detail(id)
				kit.OnClick(ui.Button(o.Back), sound.Close, func() { turn("", "closed", id) })
			})
		})
	})
}
