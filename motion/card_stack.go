package motion

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CardStackOptions tune a CardStack.
type CardStackOptions struct {
	// Empty shows once every card is gone; "No more cards".
	Empty string
}

// CardStack stacks cards; drag one away and top counts it.
func CardStack[T any, K comparable, V ui.ListValue[T]](cards V, key func(T) K, top *ui.Signal[int], card func(T), o CardStackOptions) ui.Element {
	const want = "motion: CardStack needs n ≥ 0, a top from 0 to n and a card"
	if top == nil || card == nil {
		panic(want)
	}
	if o.Empty == "" {
		o.Empty = "No more cards"
	}
	all, away, drop := follow("CardStack", list[T]("CardStack", cards), key), kit.Space(120), kit.Space(2)
	left := func() []K {
		keys, gone := all.Get().keys, top.Get()
		if gone < 0 || gone > len(keys) {
			panic(want)
		}
		return keys[gone:]
	}
	// A key dismissal hands the focus to the next card.
	handOn := false
	root := ui.Box().Role(ui.RoleList).Style(piled)
	return root.Children(func() {
		ui.Show(func() bool { return len(left()) == 0 }, func() { kit.Muted(o.Empty).BaseStyle(s.Padding(16)) })
		ui.For(func() []K {
			// The top card comes last, over the others.
			pile := slices.Clone(left())
			pile = pile[:min(3, len(pile))]
			slices.Reverse(pile)
			return pile
		}, same[K], func(k K) {
			at, drag, shown := find(all, k), ui.NewSignal(ui.Point{}), ui.NewSignal(ui.Point{})
			depth := ui.AnimateTo(func() float32 { return float32(at().index - top.Get()) }, ui.Snappy)
			// Only the top card has room to move.
			bounds := &ui.Rect{}
			ui.Watch(func() bool { return at().index == top.Get() }, func(first, _ bool) {
				*bounds = ui.Rect{}
				if first {
					*bounds = ui.Rect{X: -1e6, W: 2e6}
				}
				drag.Set(ui.Point{})
			})
			// A key's card counts once faded, before it settles.
			keyed := false
			var c ui.Element
			dismiss := func() {
				i := top.Peek()
				if at().index != i {
					return
				}
				// Only a card still focused hands the focus on.
				handOn = keyed && c.Focused() && len(left()) > 1
				keyed = false
				top.Set(i + 1)
				drag.Set(ui.Point{})
				root.SetChanged()
				sound.Play(sound.Swipe)
				kit.Log("CardStack", "dismissed", "index", i)
			}
			ui.Watch(func() bool {
				faded := abs(shown.Get().X) >= 0.9*away()
				return keyed && faded
			}, func(faded, _ bool) {
				if faded {
					dismiss()
				}
			})
			c = kit.Card().BaseStyle(s.Padding(16)).Style(cell,
				ui.LiveOpacity(func() float32 { return 1 - min(abs(shown.Get().X)/away(), 1) }),
				ui.LivePose(func() s.Transform {
					return s.Transform{Scale: 1 - 0.05*depth.Get(), Y: depth.Get() * drop(), Rotate: 12 * shown.Get().X / away()}
				})).
				Draggable(drag, ui.DraggableOptions{
					Axis: s.Horizontal, Bounds: bounds, Rigid: true, Animation: ui.Snappy, Shown: shown,
					Snap: func(p ui.Point) ui.Point {
						far := ui.Untrack(away)
						switch {
						case p.X > far/4:
							return ui.Point{X: far}
						case p.X < -far/4:
							return ui.Point{X: -far}
						}
						return ui.Point{}
					},
					OnSettle: func(p ui.Point) {
						if p.X != 0 {
							dismiss()
						}
					},
				})
			c.Role(ui.RoleListItem).OnKey(func(e ui.KeyEvent) bool {
				if e.Mods != 0 || e.Key != ui.KeyLeft && e.Key != ui.KeyRight || !c.Focused() || at().index != top.Peek() {
					return false
				}
				if !e.Repeat {
					far := away()
					if e.Key == ui.KeyLeft {
						far = -far
					}
					keyed = true
					drag.Set(ui.Point{X: far})
				}
				return true
			}).Children(inner(at, key, card))
			// Only the top card is a Tab stop.
			ui.Watch(func() bool { return at().index == top.Get() }, func(first, was bool) {
				if first || was {
					c.TabStop(first)
				}
				if first && handOn {
					handOn = false
					c.Focus()
				}
			})
		})
	})
}
