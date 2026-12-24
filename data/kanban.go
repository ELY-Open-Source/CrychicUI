package data

import (
	"slices"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Lane is a titled column of cards.
type Lane struct {
	ID, Title string
	Cards     []string
}

func laneID(l Lane) string { return l.ID }

type kanbanDrag struct {
	of   *int
	card string
}

var (
	laneLook   = s.Of(snappy, s.Background(s.Palette.Accent.Alpha(0)))
	kanbanCard = s.Of(filled, raised, edge, s.Background(s.Palette.Background), s.Cursor(s.CursorGrab), s.Enter(s.Scale(0.96)))
)

// Kanban drags cards between lanes; Alt+arrows move them.
func Kanban(label string, lanes *ui.Signal[[]Lane]) ui.Element {
	name := who("Kanban", label)
	bad := name + " needs lanes"
	if label == "" || lanes == nil {
		panic(bad)
	}
	f := some(name, bad, lanes, laneID, func(all []Lane) {
		var cards []string
		for _, l := range all {
			cards = append(cards, l.Cards...)
		}
		unique("Kanban", label, all, func(l Lane) string { return l.Title })
		unique("Kanban", label, cards, same)
	})
	c, of, moved := ui.Current(), new(int), ""
	root := ui.Column().Style(filled).Role(ui.RoleGroup).Label(label)
	// place puts card before card at of a lane.
	place := func(card string, lane, at int) {
		next := slices.Clone(lanes.Peek())
		from := slices.IndexFunc(next, func(l Lane) bool { return slices.Contains(l.Cards, card) })
		if from < 0 {
			return
		}
		i := slices.Index(next[from].Cards, card)
		if from == lane && at > i {
			at--
		}
		next[from].Cards = slices.Delete(slices.Clone(next[from].Cards), i, i+1)
		at = min(max(at, 0), len(next[lane].Cards))
		if from == lane && at == i {
			return
		}
		next[lane].Cards = slices.Insert(slices.Clone(next[lane].Cards), at, card)
		lanes.Set(next)
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("Kanban", "moved", "lane", lane, "to", at)
	}
	cardRow := func(card, lane string, at func() int) {
		lifted := ui.NewSignal(false)
		slide := ui.Animate(&ui.Transition{Animation: ui.Snappy, Match: kanbanDrag{of, card}})
		b := ui.Box().BaseStyle(s.Padding(10, 12)).Style(kanbanCard, slide, rounded(1), s.When(lifted, s.Opacity(0.4))).
			Focusable().Label(card).Role(ui.RoleListItem)
		if moved == card {
			b.AutoFocus()
			moved = ""
		}
		b.Drag(kanbanDrag{of, card}).OnDragging(lifted.Set)
		b.OnDrop(func(d kanbanDrag, _ ui.Point) {
			if d.of == of {
				place(d.card, f.index(lane), ui.Untrack(at))
			}
		})
		// aside moves by lanes, mirrored right to left.
		aside := func(by int) {
			if ui.Untrack(c.Direction) == ui.RightToLeft {
				by = -by
			}
			if to := f.index(lane) + by; valid(to, len(lanes.Peek())) {
				moved = card
				place(card, to, ui.Untrack(at))
			}
		}
		b.OnShortcut(ui.Alt, ui.KeyUp, func() { place(card, f.index(lane), ui.Untrack(at)-1) }).
			OnShortcut(ui.Alt, ui.KeyDown, func() { place(card, f.index(lane), ui.Untrack(at)+2) }).
			OnShortcut(ui.Alt, ui.KeyLeft, func() { aside(-1) }).
			OnShortcut(ui.Alt, ui.KeyRight, func() { aside(1) }).
			Children(func() { ui.Text(card) })
	}
	ids := ui.NewMemoFunc(func() []string {
		var out []string
		for _, l := range f.all() {
			out = append(out, l.ID)
		}
		return out
	}, slices.Equal[[]string])
	return root.Children(func() {
		layout.Board(ids, same, func(id string) {
			var last Lane
			now := func() Lane {
				if i, ok := f.places()[id]; ok {
					last = f.all()[i]
				}
				return last
			}
			title := func() string { return now().Title }
			cards := func() []string { return now().Cards }
			ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
				ui.Text(title).Style(bold, rest)
				kit.Numeric(func() string { return strconv.Itoa(len(cards())) }).Style(muted)
			})
			over := ui.NewSignal(false)
			zone := ui.Column().BaseStyle(s.Gap(8), s.Padding(0, 0, 32, 0), s.MinHeight(64)).
				Style(filled, laneLook, rounded(1), s.When(over, s.Background(s.Palette.Accent.Alpha(0.08)))).Role(ui.RoleList).Label(title)
			zone.OnDragOver(func(d kanbanDrag, in bool) { over.Set(in && d.of == of) })
			zone.OnDrop(func(d kanbanDrag, _ ui.Point) {
				if d.of == of {
					place(d.card, f.index(id), len(ui.Untrack(cards)))
				}
			})
			zone.Children(func() {
				ui.For(cards, same, func(card string) {
					cardRow(card, id, func() int { return slices.Index(cards(), card) })
				})
			})
		})
	})
}
