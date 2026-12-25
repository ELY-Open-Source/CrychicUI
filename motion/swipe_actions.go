package motion

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	actionBase = s.Of(s.Direction(s.Horizontal), centered, s.NoShrink(true), s.Width(80))
	actionLook = s.Of(s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover)))
)

// SwipeActions reveals actions when dragged aside; chosen gets an ID.
func SwipeActions(actions []Item, chosen *ui.Signal[string], content func()) ui.Element {
	if len(actions) == 0 || chosen == nil || content == nil {
		panic("motion: SwipeActions needs actions, a chosen pointer and content")
	}
	for _, a := range actions {
		if a.Text == "" {
			panic("motion: SwipeActions actions need labels")
		}
		identified("SwipeActions", a.ID)
	}
	kit.Unique(actions, itemID, "motion: SwipeActions")
	c, width, drag := ui.Current(), kit.Space(20*float32(len(actions))), ui.NewSignal(ui.Point{})
	// The drag reads bounds and open anew each time.
	shut, open, bounds := true, ui.Point{}, &ui.Rect{}
	ui.Watch(func() float32 {
		if c.Direction() == ui.RightToLeft {
			return width()
		}
		return -width()
	}, func(x, _ float32) {
		open, *bounds = ui.Point{X: x}, ui.Rect{X: min(x, 0), W: abs(x)}
		if !shut {
			drag.Set(open)
		}
	})
	root := ui.Box().Style(piled, s.Overflow(s.Clip), s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	return root.Children(func() {
		var buttons []ui.Element
		ui.Row().Style(cell, s.Justify(s.End), s.Align(s.Stretch)).Children(func() {
			for _, a := range actions {
				b := ui.ButtonBase().BaseStyle(actionBase).Style(actionLook).Label(a.Text)
				buttons = append(buttons, b)
				kit.OnClick(kit.Press(b), sound.Tap, func() {
					// The keyboard's action stays in view.
					if !b.FocusVisible() {
						shut = true
						drag.Set(ui.Point{})
					}
					if chosen.Peek() == a.ID {
						return
					}
					chosen.Set(a.ID)
					root.SetChanged()
					kit.Log("SwipeActions", "chose", "id", a.ID)
				}).Children(func() { ui.Text(a.Text) })
			}
		})
		// The row slides off the action the keyboard is on.
		ui.Watch(func() bool { return slices.ContainsFunc(buttons, ui.Element.FocusVisible) }, func(on, was bool) {
			if on && !was {
				shut = false
				drag.Set(open)
			}
		})
		ui.Watch(func() bool { return slices.ContainsFunc(buttons, ui.Element.Focused) }, func(on, was bool) {
			if was && !on {
				shut = true
				drag.Set(ui.Point{})
			}
		})
		ui.Box().Style(cell, s.Background(s.Palette.Background)).Draggable(drag, ui.DraggableOptions{
			Axis: s.Horizontal, Bounds: bounds, Animation: ui.Snappy,
			Snap: func(p ui.Point) ui.Point { return ui.Nearest(ui.Point{}, open)(p) },
			OnSettle: func(p ui.Point) {
				if at := p.X == 0; at != shut {
					shut = at
					sound.Play(sound.Swipe)
					kit.Log("SwipeActions", "swiped", "open", !at)
				}
			},
		}).Children(content)
	})
}
