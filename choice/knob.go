package choice

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KnobOptions tune a Knob.
type KnobOptions struct {
	// Step is one detent; a hundredth of the range.
	Step float64
	// Format writes the value; "%.0f" when empty.
	Format string
}

// Knob is a dial dragged or keyed; its arc fills.
func Knob(label string, value *ui.Signal[float64], lo, hi float64, o KnobOptions) ui.Element {
	sliderArgs("Knob", label, value, lo, hi, o.Step)
	if o.Step == 0 {
		o.Step = (hi - lo) / 100
	}
	if o.Format == "" {
		o.Format = "%.0f"
	}
	var start ui.Element
	root := ui.Box().Focusable().Label(label).Role(ui.RoleSlider).BaseStyle(s.Size(64, 64), s.Align(s.Center), s.Justify(s.Center)).
		Style(s.Cursor(s.CursorResizeNS)).Range(lo, hi, value).Step(o.Step)
	set := func(v float64) {
		if v = stepped(v, lo, hi, o.Step); v == value.Peek() {
			return
		}
		value.Set(v)
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Knob", "changed", "value", v)
	}
	var drag float64
	var y float32
	held := false
	root.OnPointer(func(ev ui.PointerEvent) {
		switch {
		case ev.Button != 0:
		case ev.Kind == ui.PointerPress:
			held, y, drag = true, ev.Y, value.Peek()
		case ev.Kind == ui.PointerMove && held:
			drag -= float64(ev.Y-y) / float64(2*root.LayoutBounds().H) * (hi - lo)
			drag, y = min(hi, max(lo, drag)), ev.Y
			set(drag)
		case ev.Kind == ui.PointerRelease, ev.Kind == ui.PointerCancel:
			held = false
		}
	})
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		switch lineKey(root, start, k.Key) {
		case ui.KeyRight, ui.KeyUp:
			set(value.Peek() + o.Step)
		case ui.KeyLeft, ui.KeyDown:
			set(value.Peek() - o.Step)
		case ui.KeyHome:
			set(lo)
		case ui.KeyEnd:
			set(hi)
		default:
			return false
		}
		return true
	})
	dial(root, ui.AnimateTo(fraction(value, lo, hi), ui.Snappy))
	return root.Children(func() {
		start = startMark()
		kit.Numeric(func() string { return fmt.Sprintf(o.Format, value.Get()) }).Style(bold)
	})
}

// dial draws the arc and its thumb on root.
func dial(root ui.Element, filled *ui.Animated) {
	width := kit.Space(1.5)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		frac, w := filled.Peek(), ui.Untrack(width)
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-w
		p.Transform(ui.Rotation(135).Around(cx, cy), func() {
			var track, fill ui.Path
			p.StrokePath(track.Circle(cx, cy, rad).Trim(0, 0.75), w, s.Palette.Border)
			if frac > 0 {
				p.StrokePath(fill.Circle(cx, cy, rad).Trim(0, 0.75*frac), w, s.Palette.Accent)
			}
		})
		a := (135 + 270*float64(frac)) * math.Pi / 180
		d := w * 2.4
		thumb := ui.Rect{X: cx + rad*float32(math.Cos(a)) - d/2, Y: cy + rad*float32(math.Sin(a)) - d/2, W: d, H: d}
		p.Fill(thumb, s.Palette.AccentText, d/2)
		p.Border(thumb, s.Palette.Accent, 1, d/2)
	})
	ui.Effect(func() {
		filled.Get()
		width()
		root.Repaint()
	})
}
