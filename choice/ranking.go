package choice

import (
	"slices"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type rankDrag struct {
	of   *int
	item string
}

var (
	rankBase = s.Of(line, s.Gap(8), s.Padding(8, 12))
	rankLook = s.Of(ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Position: true}), s.Cursor(s.CursorGrab),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.06)}))
)

// Ranking is rows dragged or Alt-arrowed into order.
func Ranking(label string, items *ui.Signal[[]string]) ui.Element {
	if label == "" || items == nil {
		panic("choice: Ranking needs a label and items")
	}
	read, of := options("Ranking", items), new(int)
	root := ui.Column().Label(label).BaseStyle(s.Gap(6)).Style(s.Width(s.Fill))
	move := func(item string, to int) {
		now := items.Peek()
		from := slices.Index(now, item)
		to = min(len(now)-1, max(0, to))
		if from == to {
			return
		}
		items.Set(slices.Insert(slices.Delete(slices.Clone(now), from, from+1), to, item))
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("Ranking", "moved", "from", from, "to", to)
	}
	return root.Children(func() {
		ui.For(read, same, func(item string) {
			over, lifted := ui.NewSignal(false), ui.NewSignal(false)
			at := func() int { return slices.Index(items.Peek(), item) }
			row := ui.Row().Focusable().Label(item).BaseStyle(rankBase).Style(rankLook, s.Radius(kit.Radius(1)),
				s.When(over, s.BorderColor(s.Palette.Accent)), s.When(lifted, s.Opacity(0.4)))
			row.Drag(rankDrag{of, item}).OnDragging(lifted.Set)
			row.OnDragOver(func(d rankDrag, in bool) { over.Set(in && d.of == of && d.item != item) })
			row.OnDrop(func(d rankDrag, _ ui.Point) {
				if d.of == of {
					move(d.item, at())
				}
			})
			row.OnShortcut(ui.Alt, ui.KeyUp, func() { move(item, at()-1) }).OnShortcut(ui.Alt, ui.KeyDown, func() { move(item, at()+1) })
			row.Children(func() {
				ui.Icon(icon.Must("grip-vertical")).Style(small, s.TextColor(s.Palette.TextMuted))
				kit.Numeric(func() string { return strconv.Itoa(slices.Index(read(), item) + 1) }).
					BaseStyle(s.MinWidth(16)).Style(s.TextColor(s.Palette.TextMuted))
				ui.Text(item).Style(s.Grow(1))
			})
		})
	})
}
