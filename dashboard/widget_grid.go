package dashboard

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WidgetGridOptions word the grid; Hint sits under each title.
type WidgetGridOptions struct{ Hint string }

// widgetDrag is a title dragged out of one grid.
type widgetDrag struct {
	of    *int
	title string
}

var (
	widgetsBase = s.Of(halves, s.Gap(8))
	widgetBase  = s.Of(across, s.Gap(10), s.Padding(10))
	widgetLook  = s.Of(s.MinWidth(0), s.Cursor(s.CursorGrab),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Position: true}))
)

// WidgetGrid: two columns, dragged or Alt+arrows; cue Drop.
func WidgetGrid(titles *ui.Signal[[]string], o WidgetGridOptions) ui.Element {
	const bad = "dashboard: WidgetGrid needs widgets"
	if titles == nil {
		panic(bad)
	}
	def(&o.Hint, "Drag or Alt+arrows to reorder")
	same := func(title string) string { return title }
	list := listed(titles.Get, same, "dashboard: WidgetGrid", func(all []string) {
		if len(all) == 0 {
			panic(bad)
		}
		unique("WidgetGrid", all)
	})
	root, of := ui.Box().BaseStyle(widgetsBase).Style(filled).Role(ui.RoleGroup), new(int)
	move := func(title, onto string) {
		now := titles.Peek()
		from, to := slices.Index(now, title), slices.Index(now, onto)
		if from < 0 || to < 0 || from == to {
			return
		}
		titles.Set(slices.Insert(slices.Delete(slices.Clone(now), from, from+1), to, title))
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("WidgetGrid", "moved", "from", from, "to", to)
	}
	// step moves by places in the order, within it.
	step := func(title string, by int) {
		now := titles.Peek()
		if to := slices.Index(now, title) + by; to >= 0 && to < len(now) {
			move(title, now[to])
		}
	}
	// cards holds each title's card, to tell the columns apart.
	cards := map[string]ui.Element{}
	return root.Children(func() {
		arrive := kit.Stagger()
		list.each(func(title string, _ func() string, place func() int) {
			over, lifted := ui.NewSignal(false), ui.NewSignal(false)
			box := kit.Card().BaseStyle(widgetBase).Style(widgetLook, widgetFill(over.Get, lifted.Get)).Focusable().Label(title)
			box.Drag(widgetDrag{of, title}).OnDragging(lifted.Set)
			box.OnDragOver(func(d widgetDrag, in bool) { over.Set(in && d.of == of && d.title != title) })
			box.OnDrop(func(d widgetDrag, _ ui.Point) {
				if d.of == of {
					move(d.title, title)
				}
			})
			cards[title] = box
			// aside is one place, mirrored as the columns lie.
			aside := func(by int) {
				now := titles.Peek()
				// other is a card in the other column.
				i := slices.Index(now, title)
				other := i ^ 1
				if other == len(now) {
					other = i - 1
				}
				if other < 0 {
					return
				}
				right := box.LayoutBounds().X > cards[now[other]].LayoutBounds().X
				if right != (i%2 == 1) {
					by = -by
				}
				step(title, by)
			}
			box.OnShortcut(ui.Alt, ui.KeyUp, func() { step(title, -2) }).
				OnShortcut(ui.Alt, ui.KeyDown, func() { step(title, 2) }).
				OnShortcut(ui.Alt, ui.KeyLeft, func() { aside(-1) }).
				OnShortcut(ui.Alt, ui.KeyRight, func() { aside(1) })
			arrive(box).Children(func() { widgetWords(title, o.Hint, paletteOf(place)) })
		})
	})
}

// widgetFill lights a drop target and a hovered widget.
func widgetFill(over, lifted func() bool) s.Attr {
	c := ui.Current()
	return s.Dynamic(func() s.Attr {
		switch {
		case lifted():
			return s.Background(s.Palette.Surface)
		case over():
			return s.Of(s.Background(s.Palette.Accent.Alpha(0.1)), s.BorderColor(s.Palette.Accent))
		}
		return s.Hover(s.Background(mixed(c.Theme(), s.Palette.Background, s.Palette.Surface, 0.5)))
	})
}

// widgetWords is a widget's icon, title, hint and grip.
func widgetWords(title, hint string, ink func() s.Color) {
	ui.Box().BaseStyle(middle, s.Size(32)).Style(kept, s.Radius(kit.Radius(1)), s.Background(faint(ink, 0.12)), s.TextColor(ink)).
		Children(func() { glyph("layout-dashboard", 14) })
	ui.Column().BaseStyle(s.Gap(1)).Style(flexible).Children(func() {
		ui.Text(title).Style(rem(0.85), bold, fullLine)
		kit.Muted(hint).Style(rem(0.7), fullLine)
	})
	glyph("grip-vertical", 16).Style(muted)
}
