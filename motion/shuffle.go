package motion

import (
	"math/rand/v2"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShuffleOptions tune a Shuffle.
type ShuffleOptions struct {
	// Label names the shuffle button; "Shuffle" when empty.
	Label string
}

var sliding = moving(ui.Snappy, nil)

// Shuffle slides items to a new order on its button.
func Shuffle[V ui.ListValue[Item]](items V, o ShuffleOptions) ui.Element {
	if empty[Item](items) {
		panic("motion: Shuffle needs items")
	}
	if o.Label == "" {
		o.Label = "Shuffle"
	}
	read, order := list[Item]("Shuffle", items), ui.NewSignalFunc[[]int](nil, nil)
	all := follow("Shuffle", func() []Item {
		rows := read()
		distinct("Shuffle", rows)
		return rows
	}, itemID)
	ui.Watch(func() int { return len(all.Get().keys) }, func(n, _ int) { order.Set(identity(n)) })
	// A fixed seed: captures of a window must repeat.
	chance := rand.New(rand.NewPCG(1, 2))
	root := ui.Column().BaseStyle(s.Gap(12), s.Align(s.Start))
	return root.Children(func() {
		kit.OnClick(ui.Button(o.Label), sound.Swipe, func() {
			n := len(order.Peek())
			if n < 2 {
				return
			}
			next := chance.Perm(n)
			if slices.Equal(next, order.Peek()) {
				next = append(next[1:], next[0])
			}
			order.Set(next)
			root.SetChanged()
			kit.Log("Shuffle", "shuffled", "count", n)
		})
		ui.Column().BaseStyle(s.Gap(6)).Children(func() {
			ui.For(func() []string {
				ids, at := all.Get().keys, order.Get()
				if len(at) != len(ids) {
					return ids
				}
				rows := make([]string, len(ids))
				for i, from := range at {
					rows[i] = ids[from]
				}
				return rows
			}, same[string], func(id string) {
				at := find(all, id)
				ui.Box().BaseStyle(chipBase).Style(chipLook, sliding, s.Radius(kit.Radius(1))).Children(func() {
					ui.Text(func() string { return at().item.Text })
				})
			})
		})
	})
}
