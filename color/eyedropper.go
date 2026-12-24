package color

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var stripLook = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Cursor(s.CursorCrosshair))

// Eyedropper picks a color from a strip under the pointer.
func Eyedropper[V ui.ListValue[s.Color]](label string, colors V, value *ui.Signal[s.Color]) ui.Element {
	const need = "color: Eyedropper needs a label, colors and a color"
	list := followAll(colors)
	if label == "" || list == nil || len(list.Peek()) == 0 || value == nil {
		panic(need)
	}
	c := ui.Current()
	chosen, at, hover := follow(value), ui.NewSignal(0), ui.NewSignal(false)
	// spot is the cell under the pointer or the arrows.
	spot := func() (all []s.Color, i int) {
		if all = list.Get(); len(all) == 0 {
			panic(need)
		}
		return all, min(at.Get(), len(all)-1)
	}
	root := ui.Row().BaseStyle(row, s.Gap(12)).Style(start)
	return root.Children(func() {
		strip := kit.Press(ui.ButtonBase().BaseStyle(s.Size(256, 40)).Label(label)).Style(stripLook, s.NoShrink(true), s.Radius(kit.Radius(1)))
		move := func(by int) {
			all, i := spot()
			at.Set(max(0, min(i+by, len(all)-1)))
		}
		point := func(x float32) {
			n := len(list.Peek())
			at.Set(max(0, min(int(x/strip.LayoutBounds().W*float32(n)), n-1)))
		}
		strip.OnHover(hover.Set).OnPointerMove(func(x, _ float32) { point(x) })
		strip.OnPointer(func(ev ui.PointerEvent) {
			// A press dragged outside points at no color.
			box := strip.LayoutBounds()
			if ev.Kind != ui.PointerCancel && (ui.Rect{W: box.W, H: box.H}).Contains(ui.Point{X: ev.X, Y: ev.Y}) {
				point(ev.X)
			}
		})
		strip.OnKey(func(k ui.KeyEvent) bool {
			by := 1
			if k.Key == ui.KeyLeft {
				by = -1
			}
			if k.Mods != 0 || k.Key != ui.KeyLeft && k.Key != ui.KeyRight {
				return false
			}
			if c.Direction() == ui.RightToLeft {
				by = -by
			}
			move(by)
			return true
		})
		kit.OnClick(strip, sound.Pop, func() {
			all, i := spot()
			if chosen.Peek() == all[i] {
				return
			}
			value.Set(all[i])
			root.SetChanged()
			kit.Log("Eyedropper", "picked", "index", i)
		})
		hot := ui.NewMemo(func() bool { return strip.Focused() || hover.Get() })
		ui.Effect(func() {
			spot()
			hot.Get()
			strip.Repaint()
		})
		strip.Draw(func(p *ui.Painter, r ui.Rect) {
			all, radius := list.Peek(), p.Theme().Radius
			cell := r.W / float32(len(all))
			p.Clip(r, radius, func() {
				for k, col := range all {
					p.Fill(ui.Rect{X: r.X + float32(k)*cell, Y: r.Y, W: cell + 0.5, H: r.H}, col, 0)
				}
				if hot.Peek() {
					i := min(at.Peek(), len(all)-1)
					p.Border(ui.Rect{X: r.X + float32(i)*cell + 1, Y: r.Y + 1, W: cell - 2, H: r.H - 2}, s.Palette.Background, 2, radius/2)
				}
			})
		})
		swatch(func() s.Color {
			all, i := spot()
			return all[i]
		}, s.Size(48, 48)).Style(s.Radius(999), s.When(hot, s.Scale(1.1)), ui.Animate(&ui.Transition{Animation: ui.Bouncy}))
		swatch(chosen.Get, s.Size(24, 24))
	})
}
