package game

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Hero is a character card's data; MaxMP 0 hides mana.
type Hero struct {
	Name, Class string
	Level       int
	HP, MaxHP   int
	MP, MaxMP   int
	Stats       []Stat
}

// CharacterOptions word the card; Points takes current and max.
type CharacterOptions struct{ Level, HP, MP, Points string }

// Character is a character card with level, points and stats.
func Character(hero func() Hero, o CharacterOptions) ui.Element {
	const bad = "game: Character %q needs a name, class, level and 0 <= mp <= max"
	if hero == nil {
		panic(fmt.Sprintf(bad, ""))
	}
	id := func(k Stat) string { return k.ID }
	now := ui.NewMemoFunc(func() Hero {
		h := hero()
		if h.Name == "" || h.Class == "" || h.Level < 1 || h.MaxMP < 0 || h.MP < 0 || h.MP > h.MaxMP {
			panic(fmt.Sprintf(bad, h.Name))
		}
		unique("Character", names(h.Stats, func(k Stat) string { return k.Name }))
		kit.Unique(h.Stats, id, fmt.Sprintf("game: Character %q", h.Name))
		return h
	}, nil)
	def(&o.Level, "Lv %d")
	def(&o.HP, "HP")
	def(&o.MP, "MP")
	def(&o.Points, "%d / %d")
	name := func() string { return now.Get().Name }
	root := card(s.Gap(12), s.Padding(16)).Role(ui.RoleGroup).Label(name)
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(12)).Style(filled).Children(func() {
			ui.Box().Style(kept).Children(func() {
				display.Avatar(name, nil).Style(s.Size(kit.Space(14)))
				ui.Box().BaseStyle(s.Padding(1, 6)).Style(placed, s.Right(kit.Space(-1)), s.Bottom(kit.Space(-1)), pill,
					s.Background(s.Palette.Warning), s.TextColor(s.Palette.Background)).Children(func() {
					ui.Text(func() string { return fmt.Sprintf(o.Level, now.Get().Level) }).Style(rem(0.62), bold, kept)
				})
			})
			ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
				ui.Text(name).Style(bold, fullLine)
				ui.Row().Children(func() { kit.Chip(func() string { return now.Get().Class }, s.Palette.Accent) })
			})
		})
		HealthBar(func() float64 { return float64(now.Get().HP) }, func() float64 { return float64(now.Get().MaxHP) },
			HealthBarOptions{Label: o.HP, Count: o.Points})
		ui.Show(func() bool { return now.Get().MaxMP > 0 }, func() { mana(now.Get, o.MP, o.Points) })
		ui.Show(func() bool { return len(now.Get().Stats) > 0 }, func() {
			grid := ui.Box().BaseStyle(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(8)).Style(filled)
			grid.Children(func() {
				arrive := kit.Stagger()
				rows(func() []Stat { return now.Get().Stats }, id, func(_ string, _ func() int, stat func() Stat) {
					arrive(ui.Column().BaseStyle(s.Gap(2), s.Padding(8)).Style(s.MinWidth(0), s.Radius(kit.Radius(1)),
						s.Background(s.Palette.SurfaceHover.Alpha(0.6)))).Children(func() {
						kit.Muted(func() string { return stat().Name }).Style(rem(0.65), bold, fullLine)
						kit.Numeric(func() string { return fmt.Sprint(stat().Value) }).Style(bold, kept)
					})
				})
			})
		})
	})
}

// mana is a labeled bar of a hero's MP.
func mana(hero func() Hero, label, points string) {
	ui.Column().BaseStyle(s.Gap(6)).Style(filled).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(6)).Style(filled).Children(func() {
			glyph("sparkles", 14).Style(inked(s.Palette.Accent))
			ui.Text(label).Style(rem(0.75), bold, restLine)
			kit.Numeric(func() string { return fmt.Sprintf(points, hero().MP, hero().MaxMP) }).Style(mono, rem(0.75), bold, kept)
		})
		meter(label, func() float64 { return float64(hero().MP) / float64(max(1, hero().MaxMP)) }, steady(s.Palette.Accent), 3.5)
	})
}
