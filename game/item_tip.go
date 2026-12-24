package game

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stat is one stat; Delta compares with worn gear.
type Stat struct {
	ID, Name     string
	Value, Delta int
}

// ItemDetail is an item with stats; Text, Level optional.
type ItemDetail struct {
	Name, Kind, Icon, Text string
	Rarity                 Rarity
	Level                  int
	Stats                  []Stat
}

// ItemTipOptions word the card; Rarities names Common to Legendary.
type ItemTipOptions struct {
	Level    string
	Rarities [5]string
}

// ItemTip is an item card with its stats.
func ItemTip(item func() ItemDetail, o ItemTipOptions) ui.Element {
	const bad = "game: ItemTip %q needs a name, icon, kind and a level of at least 0"
	if item == nil {
		panic(fmt.Sprintf(bad, ""))
	}
	id := func(k Stat) string { return k.ID }
	now := ui.NewMemoFunc(func() ItemDetail {
		it := item()
		if it.Name == "" || it.Icon == "" || it.Kind == "" || it.Level < 0 {
			panic(fmt.Sprintf(bad, it.Name))
		}
		validRarity("ItemTip", it.Name, it.Rarity)
		unique("ItemTip", names(it.Stats, func(k Stat) string { return k.Name }))
		kit.Unique(it.Stats, id, fmt.Sprintf("game: ItemTip %q", it.Name))
		return it
	}, nil)
	def(&o.Level, "Requires level %d")
	for i, name := range [...]string{"Common", "Uncommon", "Rare", "Epic", "Legendary"} {
		def(&o.Rarities[i], name)
	}
	of := rarityInks()
	ink := func() s.Color { return of(now.Get().Rarity) }
	name := func() string { return now.Get().Name }
	root := card(s.Gap(12), s.Padding(16)).Style(s.BorderColor(func() s.Color { return ink().Alpha(0.55) })).
		Role(ui.RoleGroup).Label(name)
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(12)).Style(filled).Children(func() {
			turnIn(tile(func() string { return now.Get().Icon }, ink, 12), 0.7, -10, 0)
			ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
				ui.Text(name).Style(rem(0.95), bold, filled, s.TextColor(ink))
				ui.Box().BaseStyle(across, s.Gap(6)).Children(func() {
					ui.Text(func() string { return o.Rarities[now.Get().Rarity] }).Style(rem(0.72), bold, kept, s.TextColor(ink))
					ui.Box().BaseStyle(s.Size(3)).Style(kept, pill, s.Background(s.Palette.TextMuted.Alpha(0.6)))
					kit.Muted(func() string { return now.Get().Kind }).Style(rem(0.72), s.MinWidth(0), s.SingleLine(true))
				})
			})
		})
		ui.Show(func() bool { return len(now.Get().Stats) > 0 }, func() {
			ui.Column().BaseStyle(s.Gap(4), s.Padding(10, 0)).Style(filled, s.BorderWidth(1, 0, 1, 0), s.BorderColor(s.Palette.Border)).
				Children(func() {
					arrive := kit.Stagger()
					rows(func() []Stat { return now.Get().Stats }, id, func(_ string, _ func() int, stat func() Stat) {
						arrive(tipStat(stat))
					})
				})
		})
		ui.Show(func() bool { return now.Get().Text != "" }, func() {
			kit.Muted(func() string { return now.Get().Text }).Style(rem(0.78), filled)
		})
		ui.Show(func() bool { return now.Get().Level > 0 }, func() {
			kit.Muted(func() string { return fmt.Sprintf(o.Level, now.Get().Level) }).Style(rem(0.7), bold)
		})
	})
}

// tipStat is a stat with its change, if any.
func tipStat(stat func() Stat) ui.Element {
	return ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
		kit.Muted(func() string { return stat().Name }).Style(rem(0.78), restLine)
		kit.Numeric(func() string { return fmt.Sprint(stat().Value) }).Style(rem(0.82), bold, kept)
		ui.Show(func() bool { return stat().Delta != 0 }, func() {
			kit.Chip(func() string { return fmt.Sprintf("%+d", stat().Delta) },
				either(func() bool { return stat().Delta < 0 }, s.Palette.Danger, s.Palette.Success))
		})
	})
}
