package overlay

import (
	"fmt"
	"math"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BottomSheetOptions tune a BottomSheet.
type BottomSheetOptions struct {
	// Heights are snap heights, rising; nil gives two.
	Heights []float32
	// OnChange runs as the user moves it to another height.
	OnChange func()
	// OnClose runs as the user closes it.
	OnClose func()
}

// BottomSheet is dragged between snap heights, or down to close.
func BottomSheet(title string, open *ui.Signal[bool], snap *ui.Signal[int], o BottomSheetOptions, content func()) {
	bad := fmt.Sprintf("overlay: BottomSheet %q needs open, a snap and content", title)
	if title == "" || open == nil || snap == nil || content == nil {
		panic(bad)
	}
	for i, h := range o.Heights {
		if h <= 0 || math.IsInf(float64(h), 0) || math.IsNaN(float64(h)) || (i > 0 && h <= o.Heights[i-1]) {
			panic(fmt.Sprintf("overlay: BottomSheet %q heights must be finite, positive and rising", title))
		}
	}
	low, high := kit.Space(50), kit.Space(100)
	heights := func() []float32 {
		if o.Heights == nil {
			return []float32{low(), high()}
		}
		return o.Heights
	}
	ui.Effect(func() {
		if !valid(snap.Get(), len(heights())) {
			panic(bad)
		}
	})
	moved(open.Get, "BottomSheet")
	shut := closer(open, o.OnClose)
	ui.DialogBase(bound(open, o.OnClose), func(back, panel ui.Element) {
		ignoreHeld(panel)
		kit.Arrive(back.Style(s.Justify(s.End), s.Background(kit.Shade(0.3))), kit.From{Fade: 1}, 0)
		sheet(panel.Label(title), title, heights, snap, o.OnChange, shut, content)
	})
}

// sheet fills a panel that the pointer and arrows move.
func sheet(panel ui.Element, title string, heights func() []float32, snap *ui.Signal[int], changed, shut, content func()) {
	hs := ui.NewMemoFunc(heights, slices.Equal[[]float32])
	top := func() float32 { l := hs.Get(); return l[len(l)-1] }
	rest := func() ui.Point { return ui.Point{Y: top() - hs.Get()[snap.Get()]} }
	drag, room := ui.NewSignal(ui.Untrack(rest)), &ui.Rect{H: ui.Untrack(top)}
	ui.Watch(rest, func(p, _ ui.Point) {
		room.H = top()
		drag.Set(p)
	})
	settle := func(to int) {
		snap.Set(to)
		call(changed)
		sound.Play(sound.Swipe)
		kit.Log("BottomSheet", "snapped", "index", to)
	}
	// Rest at a snap height, or fully down to close.
	nearest := func(p ui.Point) ui.Point {
		best := top()
		for _, h := range hs.Get() {
			if math.Abs(float64(top()-h-p.Y)) < math.Abs(float64(best-p.Y)) {
				best = top() - h
			}
		}
		return ui.Point{Y: best}
	}
	settled := func(p ui.Point) {
		if p == rest() {
			return
		}
		if p.Y >= top() {
			sound.Play(sound.Swipe)
			shut()
			return
		}
		if i := slices.Index(hs.Get(), top()-p.Y); i >= 0 {
			settle(i)
		}
	}
	panel.BaseStyle(s.Padding(8, 20, 20, 20), s.Gap(12)).Style(filled, paper, shadow(-4, 24, 0.2), s.NoShrink(true),
		s.Height(top), s.Radius(kit.Radius(2))).
		Draggable(drag, ui.DraggableOptions{Axis: s.Vertical, Snap: nearest, Animation: ui.Snappy, Bounds: room, OnSettle: settled})
	kit.Arrive(panel, kit.From{Y: room.H}, 0)
	grip := kit.Press(ui.ButtonBase().BaseStyle(centered, s.Padding(4)).Label(title)).Style(filled)
	grip.OnKey(func(k ui.KeyEvent) bool {
		switch at := snap.Peek(); {
		case k.Mods != 0:
			return false
		case k.Key == ui.KeyUp && at < len(hs.Get())-1:
			settle(at + 1)
		case k.Key == ui.KeyDown && at > 0:
			settle(at - 1)
		default:
			return false
		}
		return true
	}).Children(func() {
		ui.Box().BaseStyle(s.Size(40, 4)).Style(round, s.Background(s.Palette.Border))
	})
	ui.Text(title).Style(bold, s.FontSize(kit.Rem(1.1)))
	content()
}
