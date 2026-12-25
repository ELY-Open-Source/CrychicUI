package game

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Item is one inventory item; blank Name means empty.
type Item struct {
	ID, Name, Icon string
	Count          int
	Rarity         Rarity
}

// InventoryOptions word the grid; Slot takes name and count.
type InventoryOptions struct {
	Title, Empty, Slot, Used string
	Columns                  int
}

type slotDrag struct {
	grid *int
	from int
}

// Inventory swaps slots by drag or Alt+arrows; cue Drop.
func Inventory(slots *ui.Signal[[]Item], o InventoryOptions) ui.Element {
	def(&o.Title, "Inventory")
	bad := fmt.Sprintf("game: Inventory %q needs slots", o.Title)
	if slots == nil || o.Columns < 0 {
		panic(bad)
	}
	now := ui.NewMemoFunc(func() []Item {
		all := slots.Get()
		if len(all) == 0 {
			panic(bad)
		}
		for i, it := range all {
			if it.Name == "" {
				continue
			}
			validRarity("Inventory", it.Name, it.Rarity)
			if it.Icon == "" || it.Count < 1 {
				panic(fmt.Sprintf("game: Inventory %q slot %d needs an icon and a count of at least 1", it.Name, i))
			}
		}
		return all
	}, nil)
	def(&o.Empty, "Empty slot %d")
	def(&o.Slot, "%s × %d")
	def(&o.Used, "%d / %d")
	if o.Columns == 0 {
		o.Columns = 5
	}
	grid, root := new(int), card().Role(ui.RoleGroup).Label(o.Title)
	swap := func(from, to int) {
		all := slices.Clone(slots.Peek())
		all[from], all[to] = all[to], all[from]
		slots.Set(all)
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("Inventory", "moved", "from", from, "to", to)
	}
	// focus is the slot's number with the focus, zero none.
	focus, c := ui.NewSignal(0), ui.Current()
	// shift swaps the item of slot i by slots away.
	shift := func(i, by int) {
		if to := i + by; to >= 0 && to < len(slots.Peek()) && slots.Peek()[i].Name != "" {
			swap(i, to)
			focus.Set(to + 1)
		}
	}
	return root.Children(func() {
		kit.CardHead("backpack", o.Title, func() {
			kit.Chip(func() string {
				used := 0
				for _, it := range now.Get() {
					if it.Name != "" {
						used++
					}
				}
				return fmt.Sprintf(o.Used, used, len(now.Get()))
			}, s.Palette.Accent)
		})
		ui.Box().BaseStyle(s.Columns(s.Repeat(o.Columns, s.Fr(1))), s.Gap(8), s.Padding(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			places(always(0), func() int { return len(now.Get()) }, func(i int) {
				item := func() Item {
					if all := now.Get(); i < len(all) {
						return all[i]
					}
					return Item{}
				}
				slot := inventorySlot(item, func() string {
					switch it := item(); {
					case it.Name == "":
						return fmt.Sprintf(o.Empty, i+1)
					case it.Count > 1:
						return fmt.Sprintf(o.Slot, it.Name, it.Count)
					default:
						return it.Name
					}
				})
				side := func(by int) func() {
					return func() {
						step := by
						if c.Direction() == ui.RightToLeft {
							step = -by
						}
						if col := i%o.Columns + step; col >= 0 && col < o.Columns {
							shift(i, step)
						}
					}
				}
				slot.FocusBind(focus, i+1).OnShortcut(ui.Alt, ui.KeyLeft, side(-1)).OnShortcut(ui.Alt, ui.KeyRight, side(1)).
					OnShortcut(ui.Alt, ui.KeyUp, func() { shift(i, -o.Columns) }).
					OnShortcut(ui.Alt, ui.KeyDown, func() { shift(i, o.Columns) })
				slot.DragFrom(func() any {
					if slots.Peek()[i].Name == "" {
						return nil
					}
					return slotDrag{grid, i}
				}).OnDrop(func(d slotDrag, _ ui.Point) {
					if d.grid == grid && d.from != i {
						swap(d.from, i)
					}
				})
				arrive(slot)
			})
		})
	})
}

// inventorySlot is one square with its item, if any.
func inventorySlot(item func() Item, label func() string) ui.Element {
	of, over := rarityInks(), ui.NewSignal(false)
	has := func() bool { return item().Name != "" }
	ink := func() s.Color {
		if has() {
			return of(item().Rarity)
		}
		return s.Palette.Border
	}
	slot := ui.Box().Style(centered, s.AspectRatio(1), eased, s.Radius(kit.Radius(1)), s.BorderWidth(1),
		s.When(has, s.Cursor(s.CursorGrab)),
		s.BorderColor(func() s.Color {
			if over.Get() {
				return s.Palette.Accent
			}
			return ink().Alpha(0.6)
		}),
		s.Background(func() s.Color {
			switch {
			case over.Get():
				return s.Palette.Accent.Alpha(0.2)
			case has():
				return ink().Alpha(0.12)
			}
			return s.Palette.SurfaceHover.Alpha(0.5)
		})).Focusable().Label(label)
	slot.OnDragOver(func(_ slotDrag, in bool) { over.Set(in) })
	type kind struct{ id, name string }
	return slot.Children(func() {
		ui.DynamicOn(func() kind { return kind{item().ID, item().Name} }, func(k kind) {
			if k.name == "" {
				return
			}
			icon := ui.Untrack(item).Icon
			kit.Arrive(glyph(func() string {
				// A slot emptied keeps its icon as it goes.
				if has() {
					icon = item().Icon
				}
				return icon
			}, 22).Style(s.TextColor(ink)), kit.From{Scale: 0.6, Fade: 1}, 0)
			ui.Show(func() bool { return item().Count > 1 }, func() {
				ui.Box().Style(placed, s.Right(kit.Space(1)), s.Bottom(kit.Space(0.5))).Children(func() {
					kit.Numeric(func() string { return fmt.Sprint(item().Count) }).Style(mono, rem(0.62), bold, kept)
				})
			})
		})
	})
}
