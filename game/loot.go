package game

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LootOptions word the chest; Count takes an item count.
type LootOptions struct{ Open, Count string }

// Loot is a chest that opens to items; cue Pop.
func Loot[L ui.ListValue[Item]](items L, opened *ui.Signal[bool], o LootOptions) ui.Element {
	def(&o.Open, "Open chest")
	bad := fmt.Sprintf("game: Loot %q needs a state and 1 to 8 items", o.Open)
	read, id := kit.List[Item](items), func(it Item) string { return it.ID }
	if opened == nil || read == nil {
		panic(bad)
	}
	now := checked(read, id, fmt.Sprintf("game: Loot %q", o.Open), func(all []Item) {
		if len(all) == 0 || len(all) > 8 {
			panic(bad)
		}
		for _, it := range all {
			validRarity("Loot", it.Name, it.Rarity)
			if it.Icon == "" || it.Count < 1 {
				panic(fmt.Sprintf("game: Loot %q needs an icon and a count of at least 1", it.Name))
			}
		}
		unique("Loot", names(all, func(it Item) string { return it.Name }))
	})
	def(&o.Count, "× %d")
	of := rarityInks()
	ink := func() s.Color {
		best := Common
		for _, it := range now.Get() {
			best = max(best, it.Rarity)
		}
		return of(best)
	}
	root := card(stageBase).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.DynamicOn(opened.Get, func(open bool) {
			chest := ui.Box().BaseStyle(centered, s.Size(80)).Style(kept, s.Radius(kit.Radius(1.5)), s.TextColor(ink),
				s.Background(func() s.Color { return ink().Alpha(0.12) }))
			mark := "package"
			if open {
				mark = "package-open"
				turnIn(chest, 1.25, -8, 0.7)
			}
			chest.Children(func() { glyph(mark, 40) })
		})
		ui.Show(opened, func() {
			ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(8), s.Justify(s.Center)).Children(func() {
				rows(now.Get, id, func(_ string, at func() int, item func() Item) {
					kit.Arrive(lootCell(item, func() s.Color { return of(item().Rarity) }, o.Count), kit.From{Y: -40, Scale: 0.4, Fade: 1},
						150*time.Millisecond+time.Duration(ui.Untrack(at))*110*time.Millisecond)
				})
			})
		}, func() {
			action(o.Open, "key-round", func() {
				opened.Set(true)
				root.SetChanged()
				sound.Play(sound.Pop)
				kit.Log("Loot", "opened", "items", len(now.Peek()))
			})
		})
	})
}

// lootCell is an item framed in its grade's ink.
func lootCell(item func() Item, ink func() s.Color, count string) ui.Element {
	cell := ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center), s.Padding(8), s.Width(80)).Style(s.Radius(kit.Radius(1)), s.BorderWidth(1),
		s.BorderColor(func() s.Color { return ink().Alpha(0.6) }), s.Background(func() s.Color { return ink().Alpha(0.08) }))
	return cell.Children(func() {
		glyph(func() string { return item().Icon }, 22).Style(s.TextColor(ink))
		ui.Text(func() string { return item().Name }).Style(rem(0.68), bold, fullLine, s.TextAlign(s.Center))
		ui.Show(func() bool { return item().Count > 1 }, func() {
			kit.Muted(func() string { return fmt.Sprintf(count, item().Count) }).Style(mono, rem(0.62), kept)
		})
	})
}
