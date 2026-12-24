package media

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	gliding   = ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true, Size: true})
	shadeLook = s.Of(absolute, gliding, s.Background(kit.Shade(0.5)))
	gripLook  = s.Of(absolute, snappy, pill, edged, s.Background(s.Palette.Background), s.Hover(s.Scale(1.25)))
)

// Crop is a box in fractions of the image.
type Crop struct{ X, Y, W, H float64 }

// CropperOptions tune a Cropper.
type CropperOptions struct {
	// Min side as a fraction; zero gives 0.1.
	Min float64
	// Move names the box; Corners its grips, top left first.
	Move    string
	Corners [4]string
}

// Cropper drags and resizes a crop box over an image.
func Cropper(label string, image *ui.Bitmap, crop *ui.Signal[Crop], o CropperOptions) ui.Element {
	picture("Cropper", label, image)
	if o.Min == 0 {
		o.Min = 0.1
	}
	bad := fmt.Sprintf("media: Cropper %q needs a min side in (0, 1] and a crop inside the image", label)
	if !(o.Min > 0 && o.Min <= 1) || crop == nil {
		panic(bad)
	}
	needs(func() bool { return fits(crop.Get(), o.Min) }, bad)
	def(&o.Move, "Crop area")
	for i, d := range [4]string{"Top left corner", "Top right corner", "Bottom left corner", "Bottom right corner"} {
		def(&o.Corners[i], d)
	}
	w, h := image.Size()
	root := group(ui.Box(), label).Style(wide, s.AspectRatio(float32(w)/float32(h)), s.Radius(kit.Radius(1)), clip)
	set := func(n Crop) {
		if n != crop.Peek() {
			crop.Set(n)
			root.SetChanged()
		}
	}
	tick := func(event string) {
		k := crop.Peek()
		sound.Play(sound.Tick)
		kit.Log("Cropper", event, "x", k.X, "y", k.Y, "w", k.W, "h", k.H)
	}
	drags := func(e ui.Element, to func(k Crop, dx, dy float64) Crop) *ui.Signal[bool] {
		moved := false
		return dragged(e, func(dx, dy float32) {
			if b := root.LayoutBounds(); b.W > 0 && b.H > 0 {
				moved = true
				set(to(crop.Peek(), float64(dx/b.W), float64(dy/b.H)))
			}
		}, func() {
			if moved {
				moved = false
				tick("dragged")
			}
		})
	}
	part := func(v func(k Crop) float64) func() s.Length {
		return func() s.Length { return s.Percent(float32(v(crop.Get()) * 100)) }
	}
	x, y := part(func(k Crop) float64 { return k.X }), part(func(k Crop) float64 { return k.Y })
	cw, ch := part(func(k Crop) float64 { return k.W }), part(func(k Crop) float64 { return k.H })
	return root.Children(func() {
		ui.Image(image).Style(fill)
		ui.Box().Style(shadeLook, s.Left(0), s.Right(0), s.Top(0), s.Height(y))
		ui.Box().Style(shadeLook, s.Left(0), s.Right(0), s.Bottom(0), s.Top(part(func(k Crop) float64 { return k.Y + k.H })))
		ui.Box().Style(shadeLook, s.Left(0), s.Top(y), s.Height(ch), s.Width(x))
		ui.Box().Style(shadeLook, s.Right(0), s.Top(y), s.Height(ch), s.Left(part(func(k Crop) float64 { return k.X + k.W })))
		frame := group(ui.Box(), o.Move).Tooltip(o.Move).Focusable().Style(absolute, gliding, s.BorderWidth(kit.Space(0.5)),
			s.BorderColor(s.Palette.Background), s.Left(x), s.Top(y), s.Width(cw), s.Height(ch))
		drags(frame, shift)
		for _, k := range []struct {
			key    ui.Key
			dx, dy float64
		}{{ui.KeyLeft, -0.01, 0}, {ui.KeyRight, 0.01, 0}, {ui.KeyUp, 0, -0.01}, {ui.KeyDown, 0, 0.01}} {
			frame.OnShortcut(0, k.key, func() {
				set(shift(crop.Peek(), k.dx, k.dy))
				tick("moved")
			}).OnShortcut(ui.Shift, k.key, func() {
				set(resize(crop.Peek(), 3, k.dx, k.dy, o.Min))
				tick("resized")
			})
		}
		frame.Children(func() {
			out := kit.Space(-1.75)
			for i, name := range o.Corners {
				across, down := s.Left(out), s.Top(out)
				if i%2 == 1 {
					across = s.Right(out)
				}
				if i > 1 {
					down = s.Bottom(out)
				}
				grip := ui.Box().BaseStyle(s.Size(14, 14)).Style(gripLook, across, down).Label(name)
				held := drags(grip, func(k Crop, dx, dy float64) Crop { return resize(k, i, dx, dy, o.Min) })
				grip.Style(s.When(held, s.Scale(1.25)))
			}
		})
	})
}
