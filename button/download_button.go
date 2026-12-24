package button

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// progressButton draws a controlled progress fill and completion.
func progressButton[L ui.StringValue, F ui.FloatValue](name string, label L, progress F, onClick func()) ui.Element {
	root := textBase(name, label).Style(surface, s.Overflow(s.Clip))
	needs(name, label, "progress", progress)
	needs(name, label, "onClick", onClick)
	read := num(progress)
	at := ui.NewMemo(func() float64 {
		v := read()
		if !(v >= 0 && v <= 1) {
			panic("button: progress must be between zero and one")
		}
		return v
	})
	full := func() bool { return at.Get() >= 1 }
	ui.Watch(full, func(full, _ bool) {
		if full {
			sound.Play(sound.Success)
		}
	})
	shown := ui.AnimateTo(func() float32 { return float32(at.Get()) }, ui.Snappy)
	fills(root, shown, 0.2)
	return root.OnClick(onClick).Children(func() {
		ui.Show(full, func() { glyph("check") }, func() { words(label) })
	})
}

// fills tints root's box from the left up to shown.
func fills(root ui.Element, shown *ui.Animated, tint float32) {
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		kit.Inside(p.Theme().Radius, func(p *ui.Painter, r ui.Rect) {
			if w := shown.Peek(); w > 0 {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * w, H: r.H}, s.Palette.Accent.Alpha(tint), 0)
			}
		})(p, r)
	})
	repaints(root, shown)
}

// repaints draws e again as v moves.
func repaints(e ui.Element, v *ui.Animated) {
	ui.Effect(func() {
		v.Get()
		e.Repaint()
	})
}

// DownloadButton fills with progress and checks when done.
func DownloadButton[L ui.StringValue, F ui.FloatValue](label L, progress F, onClick func()) ui.Element {
	return progressButton("DownloadButton", label, progress, onClick)
}
