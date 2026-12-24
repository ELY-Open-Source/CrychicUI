package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	tileBase = s.Of(stacked, s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Size(96, 80))
	tileLook = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
		s.Hover(s.BorderColor(s.Palette.BorderStrong)),
		s.Checked(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.06))))
	badgeBase = s.Of(center, s.Size(20, 20))
	badgeLook = s.Of(round, s.Attach(s.AnchorTopRight, s.AnchorTopRight), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
)

// Tile is a labeled Lucide icon tile.
type Tile struct{ ID, Label, Icon string }

func tileID(it Tile) string { return it.ID }

// OptionTiles is icon tiles choosing several; checks pop in.
func OptionTiles[V ui.ListValue[Tile]](label string, tiles V, selected *ui.Signal[[]string]) ui.Element {
	items := entries("OptionTiles", kit.List[Tile](tiles), tileID, func(it Tile) string { return it.Label }, func(it Tile) { icon.Must(it.Icon) })
	subset("OptionTiles", func() []string {
		var ids []string
		for _, it := range items() {
			ids = append(ids, it.ID)
		}
		return ids
	}, selected)
	if label == "" {
		panic("choice: OptionTiles needs a label")
	}
	root := ui.Row().Label(label).FocusGroup(ui.Horizontal).BaseStyle(across, s.Wrap(true), s.Gap(12))
	return root.Children(func() {
		ui.For(items, tileID, func(it Tile) {
			on, in := holds(selected, it.ID), kit.Space(1.5)
			b := toggled(ui.RoleToggleButton, on, func() {
				selected.Set(flip(selected.Peek(), it.ID))
				root.SetChanged()
				kit.Log("OptionTiles", "toggled", "count", len(selected.Peek()))
			}).Label(it.Label).BaseStyle(tileBase).Style(tileLook, s.Radius(corner(0, 2)))
			kit.Press(b).Children(func() {
				ui.Icon(icon.Must(it.Icon)).Style(small, quickly, s.TextColor(s.Palette.Text), s.When(on, s.TextColor(s.Palette.Accent)))
				ui.Text(it.Label).Style(s.FontSize(kit.Rem(0.85)))
				ui.Box().BaseStyle(badgeBase).Style(badgeLook, s.Top(in), s.Right(in), pops(on)).Children(func() {
					ui.Icon(icon.Must("check")).Style(small)
				})
			})
		})
	})
}

// pops scales and fades an element in while on holds.
func pops(on func() bool) s.Attr {
	k := follow(on, ui.Bouncy)
	return s.Of(s.Scale(func() float32 { return max(k.Get(), 0) }), s.Opacity(func() float32 { return min(max(k.Get(), 0), 1) }))
}
