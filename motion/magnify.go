package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MagnifyItem is one icon of a Magnify row.
type MagnifyItem struct {
	// ID stays the same for the life of an item.
	ID          string
	Icon, Label string
}

// near is where the pointer is over a Magnify.
type near struct {
	x    float32
	over bool
}

// Magnify scales icons by pointer distance; a click picks one.
func Magnify[V ui.ListValue[MagnifyItem]](items V, picked *ui.Signal[string]) ui.Element {
	if empty[MagnifyItem](items) || picked == nil {
		panic("motion: Magnify needs items and a picked pointer")
	}
	read := list[MagnifyItem]("Magnify", items)
	all := follow("Magnify", func() []MagnifyItem {
		row := read()
		for _, it := range row {
			if it.Label == "" {
				panic("motion: Magnify items need labels")
			}
			icon.Must(it.Icon)
			identified("Magnify", it.ID)
		}
		return row
	}, func(it MagnifyItem) string { return it.ID })
	root := ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(8), s.Padding(8)).
		Style(s.AlignSelf(s.Start), chipLook, s.Radius(kit.Radius(1)))
	c, pointer := ui.Current(), ui.NewSignal(near{})
	size, gap := kit.Space(10), kit.Space(2)
	pointing(root, func(x, _ float32, over bool) { pointer.Set(near{x, over}) })
	// press follows the moves of a press on an icon.
	press := func(e ui.PointerEvent) {
		if x, y, ok := root.WindowToLocal(e.Window.X, e.Window.Y); ok && e.Kind == ui.PointerMove {
			b := root.LayoutBounds()
			inside := ui.Rect{W: b.W, H: b.H}.Contains(ui.Point{X: x, Y: y})
			pointer.Set(near{x, inside || pointer.Peek().over})
		}
	}
	// swell is how large icon i of n shows.
	swell := func(i, n int) float32 {
		at := pointer.Get()
		if !at.over {
			return 1
		}
		if c.Direction() == ui.RightToLeft {
			i = n - 1 - i
		}
		center := 1 + gap() + float32(i)*(size()+gap()) + size()/2
		return 1 + 0.6*max(0, 1-abs(at.x-center)/(2.5*size()))
	}
	return root.Children(func() {
		each(all, func(id string, at func() spot[MagnifyItem]) {
			k := ui.AnimateTo(func() float32 { return swell(at().index, at().count) }, ui.Snappy)
			b := ui.ButtonBase().BaseStyle(s.Direction(s.Horizontal), centered, s.NoShrink(true), s.Size(40)).
				Label(func() string { return at().item.Label }).Style(s.Radius(kit.Radius(1)), ui.LivePose(func() s.Transform {
				return s.Transform{Scale: k.Get(), OriginX: s.Frac(0.5), OriginY: s.Frac(1)}
			}))
			kit.OnClick(b, sound.Tap, func() {
				if picked.Peek() == id {
					return
				}
				picked.Set(id)
				root.SetChanged()
				kit.Log("Magnify", "picked", "id", id)
			}).OnPointer(press).Children(func() {
				ui.Icon(func() *ui.SVG { return icon.Must(at().item.Icon) }).Style(s.Size(16, 16))
			})
		})
	})
}
