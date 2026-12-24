package project

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RetroCard is one note of a retrospective.
type RetroCard struct{ ID, Text string }

// RetroColumn is one retrospective column.
type RetroColumn struct {
	ID, Title string
	Cards     []RetroCard
}

// RetroOptions word the add button and a new card.
type RetroOptions struct{ Add, NewCard string }

var retroLooks = [...]struct {
	glyph string
	ink   s.Color
}{{"thumbs-up", s.Palette.Success}, {"wrench", s.Palette.Warning}, {"rocket", s.Palette.Accent}}

// Retro shows went-well, improve, and actions columns; cue Pop.
func Retro(columns *ui.Signal[[]RetroColumn], o RetroOptions) ui.Element {
	const bad = "project: Retro needs columns"
	if columns == nil {
		panic(bad)
	}
	id, cardID := func(col RetroColumn) string { return col.ID }, func(card RetroCard) string { return card.ID }
	now := ui.NewMemoFunc(func() []RetroColumn {
		all := columns.Get()
		if len(all) == 0 {
			panic(bad)
		}
		titles := make([]string, len(all))
		for i, col := range all {
			titles[i] = col.Title
			for _, card := range col.Cards {
				if card.Text == "" {
					panic(fmt.Sprintf("project: Retro column %q has an empty card", col.Title))
				}
			}
			kit.Unique(col.Cards, cardID, fmt.Sprintf("project: Retro %q", col.Title))
		}
		unique("Retro", titles)
		kit.Unique(all, id, "project: Retro")
		return all
	}, nil)
	def(&o.Add, "Add card")
	def(&o.NewCard, "New card")
	root := ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8)).Style(filled).Role(ui.RoleGroup)
	place := func(all []RetroColumn, k string) int {
		return slices.IndexFunc(all, func(col RetroColumn) bool { return col.ID == k })
	}
	add := func(k string) {
		all := slices.Clone(columns.Peek())
		i := place(all, k)
		cards := all[i].Cards
		fresh := freshID("card", func(id string) bool {
			return slices.ContainsFunc(cards, func(card RetroCard) bool { return card.ID == id })
		})
		all[i].Cards = append(slices.Clip(cards), RetroCard{ID: fresh, Text: o.NewCard})
		columns.Set(all)
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("Retro", "added", "column", i, "cards", len(all[i].Cards))
	}
	return root.Children(func() {
		rows(now.Get, id, func(k string, column func() RetroColumn) {
			look := func() int { return max(0, place(now.Get(), k)) % len(retroLooks) }
			ink := func() s.Color { return retroLooks[look()].ink }
			zone := ui.Column().BaseStyle(s.Gap(8), s.Padding(8)).Style(flexible, s.Basis(0), s.Radius(kit.Radius(1)),
				s.Background(func() s.Color { return ink().Alpha(0.07) }))
			kit.Arrive(zone, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
				ui.Box().BaseStyle(across, s.Gap(6), s.Padding(0, 2)).Style(filled).Children(func() {
					glyph(func() string { return retroLooks[look()].glyph }, 14).Style(s.TextColor(ink))
					ui.Text(func() string { return column().Title }).Style(rem(0.8), bold, restLine)
					kit.Chip(func() string { return fmt.Sprint(len(column().Cards)) }, ink)
				})
				ui.Column().BaseStyle(s.Gap(6)).Style(filled).Children(func() {
					arrive := kit.Stagger()
					rows(func() []RetroCard { return column().Cards }, cardID, func(_ string, card func() RetroCard) {
						arrive(ui.Text(func() string { return card().Text }).BaseStyle(s.Padding(8)).Style(rem(0.78), filled,
							s.Radius(kit.Radius(1)), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: kit.Shade(0.05)})))
					})
				})
				kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(6), s.Padding(6)).Style(filled, s.Radius(kit.Radius(1)), muted,
					s.Dynamic(func() s.Attr { return s.Hover(s.Background(ink().Alpha(0.12)), s.TextColor(ink())) }))).
					Label(o.Add).OnClick(func() { add(k) }).Children(func() {
					glyph("plus", 14)
					ui.Text(o.Add).Style(rem(0.75), kept)
				})
			})
		})
	})
}
