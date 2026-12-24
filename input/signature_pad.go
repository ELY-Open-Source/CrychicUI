package input

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SignaturePadOptions tune a SignaturePad.
type SignaturePadOptions struct {
	// Width and Height size the pad; Clear labels its action.
	Width, Height float32
	Clear         string
}

var strokeFrames = []ui.Keyframe{{Value: 0}, {At: 200 * time.Millisecond, Value: 1}}

// SignaturePad draws pointer strokes and clears them.
func SignaturePad(o SignaturePadOptions) ui.Element {
	def(&o.Clear, "Clear signature")
	sized := func(size func() float32) func() float32 {
		return func() float32 {
			if !positive(size()) {
				panic("input: SignaturePad needs a positive size")
			}
			return size()
		}
	}
	c := ui.Current()
	strokes := ui.NewSignalFunc[[]*ui.Path](nil, nil)
	var current *ui.Path
	ink := func(p *ui.Painter, r ui.Rect, path *ui.Path) {
		kit.Inside(c.Theme().Radius, func(p *ui.Painter, r ui.Rect) {
			p.Transform(ui.Translation(r.X, r.Y), func() { p.StrokePath(path, c.Theme().Space(0.5), s.Palette.Text) })
		})(p, r)
	}
	root := ui.Column().BaseStyle(s.Gap(8)).Style(s.AlignSelf(s.Start))
	return root.Children(func() {
		pad := ui.Box().Label("Signature pad").Role(ui.RoleImage).
			Style(s.Width(sized(orRem(o.Width, 20))), s.Height(sized(orRem(o.Height, 12))), s.Radius(kit.Radius(1)),
				s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip))
		pad.Draw(func(p *ui.Painter, r ui.Rect) {
			if current != nil {
				ink(p, r, current)
			}
		})
		pad.OnPointer(func(ev ui.PointerEvent) {
			switch {
			case ev.Kind == ui.PointerPress && ev.Button == 0:
				current = (&ui.Path{}).MoveTo(ev.X, ev.Y)
			case current == nil:
				return
			case ev.Kind == ui.PointerMove:
				current.LineTo(ev.X, ev.Y)
			case ev.Kind == ui.PointerRelease, ev.Kind == ui.PointerCancel:
				push(strokes, current)
				current = nil
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("SignaturePad", "stroke", "count", len(strokes.Peek()))
			}
			pad.Repaint()
		})
		pad.Children(func() {
			ui.For(strokes, func(path *ui.Path) *ui.Path { return path }, func(path *ui.Path) {
				fade := ui.Keyframes(strokeFrames, ui.KeyframeOptions{NonMotion: true})
				// Its box is the pad's, border included.
				ui.Box().PassThrough(true).Style(s.Position(s.Absolute), s.Insets(-1), ui.LiveOpacity(fade)).
					Draw(func(p *ui.Painter, r ui.Rect) { ink(p, r, path) })
			})
		})
		cardButton("x", o.Clear, s.Padding(4, 8), sound.Close, func() {
			if len(strokes.Peek()) > 0 {
				strokes.Set(nil)
				root.SetChanged()
			}
			kit.Log("SignaturePad", "cleared")
		})
	})
}
