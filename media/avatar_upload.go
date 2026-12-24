package media

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var saveLook = s.Of(s.TextColor(s.Palette.AccentText), s.Background(s.Palette.Accent),
	s.Hover(s.Background(s.Palette.AccentHover)), s.Pressed(s.Background(s.Palette.AccentPressed)))

// Framing is zoom from 1, pan within ±1.
type Framing struct{ Zoom, X, Y float64 }

// AvatarUploadOptions tune an AvatarUpload.
type AvatarUploadOptions struct {
	// Max zoom; zero gives 3.
	Max float64
	// Size of the crop view; zero gives the default.
	Size            float32
	Zoom, Pan, Save string
	// Format writes the zoom; "%.1f×" when empty.
	Format string
	// OnSave runs as the user saves.
	OnSave func()
}

// AvatarUpload frames an image in a circle; save plays Success.
func AvatarUpload(label string, image *ui.Bitmap, f *ui.Signal[Framing], o AvatarUploadOptions) ui.Element {
	picture("AvatarUpload", label, image)
	if o.Max == 0 {
		o.Max = 3
	}
	bad := fmt.Sprintf("media: AvatarUpload %q needs a max above 1 and a framing within it", label)
	if !(o.Max > 1) || math.IsInf(o.Max, 0) || f == nil {
		panic(bad)
	}
	needs(func() bool {
		k := f.Get()
		return k.Zoom >= 1 && k.Zoom <= o.Max && k.X >= -1 && k.X <= 1 && k.Y >= -1 && k.Y <= 1
	}, bad)
	def(&o.Zoom, "Zoom")
	def(&o.Pan, "Position")
	def(&o.Save, "Save")
	def(&o.Format, "%.1f×")
	side := size("AvatarUpload", label, o.Size, 56)
	root := group(ui.Column(), label).BaseStyle(s.Gap(12), s.Align(s.Center))
	zoom := ui.NewSignal(f.Peek().Zoom)
	ui.Watch(func() float64 { return f.Get().Zoom }, func(z, _ float64) { zoom.Set(z) })
	return root.Children(func() {
		framer(root, image, f, side, o.Pan)
		ui.Box().Style(s.Width(side)).Children(func() {
			choice.ValueSlider(o.Zoom, zoom, 1, o.Max, choice.ValueSliderOptions{Step: 0.1, Format: o.Format}).Style(wide).OnChange(func() {
				k := f.Peek()
				k.Zoom = zoom.Peek()
				f.Set(k)
				root.SetChanged()
			})
		})
		save := kit.Press(ui.ButtonBase().BaseStyle(center, s.Padding(6, 14)).Label(o.Save)).Style(saveLook, s.Radius(kit.Radius(1)))
		kit.OnClick(save, sound.Success, func() {
			kit.Log("AvatarUpload", "saved", "zoom", f.Peek().Zoom)
			if o.OnSave != nil {
				o.OnSave()
			}
		}).Children(func() { ui.Text(o.Save).Style(single) })
	})
}

// framer pans the image by drags and arrows.
func framer(root ui.Element, image *ui.Bitmap, f *ui.Signal[Framing], side func() float32, name string) {
	view := group(ui.Box(), name).Focusable().Style(s.Size(side), s.NoShrink(true), s.Radius(kit.Radius(1)), clip)
	kit.Arrive(view, kit.From{Fade: 1, Scale: 0.96}, 0)
	pan := func(dx, dy float64) bool {
		k := f.Peek()
		k.X, k.Y = max(-1, min(1, k.X+dx)), max(-1, min(1, k.Y+dy))
		if k == f.Peek() {
			return false
		}
		f.Set(k)
		root.SetChanged()
		return true
	}
	panned := func() {
		sound.Play(sound.Tick)
		kit.Log("AvatarUpload", "panned", "x", f.Peek().X, "y", f.Peek().Y)
	}
	w, h := image.Size()
	aw, ah := float64(w)/float64(min(w, h)), float64(h)/float64(min(w, h))
	moved := false
	dragged(view, func(dx, dy float32) {
		sz, z := float64(view.LayoutBounds().W), f.Peek().Zoom
		var x, y float64
		if sx := sz * (z*aw - 1) / 2; sx > 0 {
			x = float64(dx) / sx
		}
		if sy := sz * (z*ah - 1) / 2; sy > 0 {
			y = float64(dy) / sy
		}
		moved = pan(x, y) || moved
	}, func() {
		if moved {
			moved = false
			panned()
		}
	})
	for _, k := range []struct {
		key    ui.Key
		dx, dy float64
	}{{ui.KeyLeft, -0.1, 0}, {ui.KeyRight, 0.1, 0}, {ui.KeyUp, 0, -0.1}, {ui.KeyDown, 0, 0.1}} {
		view.OnShortcut(0, k.key, func() {
			if pan(k.dx, k.dy) {
				panned()
			}
		})
	}
	zoom := ui.AnimateTo(func() float32 { return float32(f.Get().Zoom) }, ui.Snappy)
	view.Draw(rounded(func(p *ui.Painter, r ui.Rect) {
		t, z, px, py := p.Theme(), zoom.Peek(), float32(f.Peek().X), float32(f.Peek().Y)
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		iw, ih := r.W*z*float32(aw), r.H*z*float32(ah)
		pic := ui.Rect{X: cx - iw/2 + px*(iw-r.W)/2, Y: cy - ih/2 + py*(ih-r.H)/2, W: iw, H: ih}
		p.Image(image, pic, ui.FillBox)
		p.Fill(r, kit.Shade(0.5), 0)
		d := r.W - t.Space(4)
		p.Clip(ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}, d/2, func() { p.Image(image, pic, ui.FillBox) })
		var ring ui.Path
		ring.Circle(cx, cy, d/2)
		p.StrokePath(&ring, t.Space(0.5), t.Background)
	}))
	ui.Effect(func() {
		zoom.Get()
		f.Get()
		view.Repaint()
	})
}
