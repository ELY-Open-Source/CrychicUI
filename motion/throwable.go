package motion

import (
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThrowableOptions tune a Throwable.
type ThrowableOptions struct {
	// Slots is how many places the tile can land; 3.
	Slots int
}

// Throwable is a tile thrown along slots, landing in one.
func Throwable(label string, slot *ui.Signal[int], o ThrowableOptions) ui.Element {
	if o.Slots == 0 {
		o.Slots = 3
	}
	const want = "motion: Throwable needs a label, two or more Slots and a slot among them"
	if label == "" || slot == nil || o.Slots < 2 {
		panic(want)
	}
	c, step, size, drag := ui.Current(), kit.Space(18), kit.Space(16), ui.NewSignal(ui.Point{})
	// pitch is the way to the next slot, signed.
	pitch, bounds := float32(0), &ui.Rect{}
	type aim struct {
		slot  int
		pitch float32
	}
	ui.Watch(func() aim {
		at := aim{slot.Get(), step()}
		if at.slot < 0 || at.slot >= o.Slots {
			panic(want)
		}
		if c.Direction() == ui.RightToLeft {
			at.pitch = -at.pitch
		}
		return at
	}, func(at, _ aim) {
		pitch = at.pitch
		span := pitch * float32(o.Slots-1)
		*bounds = ui.Rect{X: min(0, span), W: abs(span)}
		drag.Set(ui.Point{X: pitch * float32(at.slot)})
	})
	near := func(p ui.Point) int { return min(max(int(math.Round(float64(p.X/pitch))), 0), o.Slots-1) }
	place := func(i int) ui.Point { return ui.Point{X: pitch * float32(min(max(i, 0), o.Slots-1))} }
	root := ui.Box().BaseStyle(s.Height(64)).Style(s.Width(func() float32 { return step()*float32(o.Slots-1) + size() }))
	return root.Children(func() {
		for i := range o.Slots {
			ui.Box().BaseStyle(s.Size(64)).Style(over, s.Top(0), s.InsetStart(func() float32 { return step() * float32(i) }),
				s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		}
		tile := ui.ButtonBase().BaseStyle(s.Direction(s.Horizontal), centered, s.NoShrink(true), s.Size(64)).Label(label).
			Style(over, s.Top(0), s.InsetStart(0), s.Radius(kit.Radius(1)), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
		tile.OnKey(func(e ui.KeyEvent) bool {
			dir := 1
			if e.Key == ui.KeyLeft {
				dir = -1
			}
			if e.Mods != 0 || e.Key != ui.KeyLeft && e.Key != ui.KeyRight {
				return false
			}
			if pitch < 0 {
				dir = -dir
			}
			drag.Set(place(near(drag.Peek()) + dir))
			return true
		})
		kit.Press(tile).Draggable(drag, ui.DraggableOptions{
			Axis: s.Horizontal, Bounds: bounds, Animation: ui.Snappy,
			Snap: func(p ui.Point) ui.Point { return place(near(p)) },
			OnSettle: func(p ui.Point) {
				at := near(p)
				if at == slot.Peek() {
					return
				}
				slot.Set(at)
				root.SetChanged()
				sound.Play(sound.Drop)
				kit.Log("Throwable", "landed", "slot", at)
				// The caller may have set slot back.
				drag.Set(place(slot.Peek()))
			},
		}).Children(func() { ui.Text(label).Style(bold) })
	})
}
