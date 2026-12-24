package data

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tile is a label and Lucide icon.
type Tile struct{ ID, Label, Icon string }

// GridListOptions tune a GridList.
type GridListOptions struct {
	// Height of the list; zero gives the default.
	Height float32
}

// GridList is a ui.GridView of chosen tiles.
func GridList[V ui.ListValue[Tile]](label string, tiles V, chosen *ui.Signal[string], o GridListOptions) ui.Element {
	name := who("GridList", label)
	bad := name + " needs tiles and a choice or -1"
	if label == "" || chosen == nil {
		panic(bad)
	}
	f := some(name, bad, tiles, func(t Tile) string { return t.ID }, func(all []Tile) {
		for _, t := range all {
			if t.Label == "" {
				panic(name + " tiles need labels")
			}
			icon.Must(t.Icon)
		}
	})
	one(bad, f, chosen)
	wide, high := kit.Space(28), kit.Space(24)
	root := ui.Column().Style(filled, tall(o.Height))
	return root.Children(func() {
		g := ui.GridView(f.all, f.key, func(t Tile, r ui.ListRow) {
			ui.Column().BaseStyle(s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Style(filled, s.Height(s.Fill)).Children(func() {
				ui.Box().BaseStyle(centered, s.Size(40, 40)).Style(s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)),
					ui.LivePose(ui.AnimatedPose{Scale: ui.AnimateTo(func() float32 { return 1 + 0.12*unit(r.Selected()) }, ui.Bouncy)})).
					Children(func() { glyph(t.Icon).Style(s.TextColor(s.Palette.Accent)) })
				ui.Text(t.Label).Style(rem(0.8), single)
			})
		}).Select(chosen).ItemLabel(func(t Tile) string { return t.Label }).Label(label).Style(filled, s.Grow(1), s.Gap(kit.Space(1)))
		ui.Effect(func() { g.CellSize(wide(), high()) })
		g.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("GridList", "chose", "index", f.index(chosen.Peek()))
		})
	})
}
