package media

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	tagBase = s.Padding(2, 8)
	tagLook = s.Of(single, absolute, bold, pill, s.Background(s.Palette.Background.Alpha(0.85)), s.TextColor(s.Palette.Text))
)

// CompareOptions tune a Compare.
type CompareOptions struct {
	Before, After string
}

// Compare splits before and after at a dragged divider.
func Compare(label string, before, after *ui.Bitmap, split *ui.Signal[float64], o CompareOptions) ui.Element {
	picture("Compare", label, before)
	picture("Compare", label, after)
	bad := fmt.Sprintf("media: Compare %q needs a split from 0 to 1", label)
	if split == nil {
		panic(bad)
	}
	needs(func() bool { return split.Get() >= 0 && split.Get() <= 1 }, bad)
	def(&o.Before, "Before")
	def(&o.After, "After")
	w, h := before.Size()
	root := ui.SliderBase(split, 0, 1, ui.SliderOptions{Step: 0.01}).Label(label).
		Style(wide, s.AspectRatio(float32(w)/float32(h)), s.Radius(kit.Radius(1)), clip)
	held, over := released(root, "Compare", split), ui.NewSignal(false)
	root.OnHover(over.Set)
	at := ui.AnimateTo(func() float32 { return float32(split.Get()) }, ui.Snappy)
	grip := ui.AnimateTo(func() float32 { return unit(held.Get() || over.Get()) }, ui.Snappy)
	var first ui.Element
	root.Draw(rounded(func(p *ui.Painter, r ui.Rect) {
		t, f := p.Theme(), at.Peek()
		x := r.X + r.W*f
		cut := ui.Rect{X: x, Y: r.Y, W: r.X + r.W - x, H: r.H}
		// The first tag sits at the start.
		if b := first.LayoutBounds(); b.X+b.W/2 > root.LayoutBounds().X+r.W/2 {
			x = r.X + r.W*(1-f)
			cut = ui.Rect{X: r.X, Y: r.Y, W: x - r.X, H: r.H}
		}
		p.Image(before, r, ui.Cover)
		p.Clip(cut, 0, func() { p.Image(after, r, ui.Cover) })
		bar := t.Space(0.5)
		p.Fill(ui.Rect{X: x - bar/2, Y: r.Y, W: bar, H: r.H}, t.Background, 0)
		d := t.Space(8) * (1 + 0.15*grip.Peek())
		p.Fill(ui.Rect{X: x - d/2, Y: r.Y + r.H/2 - d/2, W: d, H: d}, t.Border, d/2)
		p.Fill(ui.Rect{X: x - d/2 + 1, Y: r.Y + r.H/2 - d/2 + 1, W: d - 2, H: d - 2}, t.Background, d/2-1)
	}))
	repaints(root, at, grip)
	return root.Children(func() {
		tag := func(name string, side s.Attr, seen func() bool) ui.Element {
			lit := ui.AnimateTo(func() float32 { return unit(seen()) }, ui.Snappy)
			return ui.Text(name).BaseStyle(tagBase).Style(tagLook, s.Top(kit.Space(2)), side, s.FontSize(kit.Rem(0.75)), ui.LiveOpacity(lit))
		}
		first = tag(o.Before, s.InsetStart(kit.Space(2)), func() bool { return split.Get() > 0.15 })
		tag(o.After, s.InsetEnd(kit.Space(2)), func() bool { return split.Get() < 0.85 })
	})
}
