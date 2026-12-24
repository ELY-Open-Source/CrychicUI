package devtools

import (
	"reflect"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	across    = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	centered  = s.Of(s.Align(s.Center), s.Justify(s.Center))
	filled    = s.Width(s.Fill)
	kept      = s.NoShrink(true)
	flexible  = s.Of(s.Grow(1), s.MinWidth(0))
	thin      = s.Of(s.MinWidth(0), s.SingleLine(true))
	fullLine  = s.Of(filled, thin)
	restLine  = s.Of(s.Grow(1), thin)
	bold      = s.FontWeight(s.Bold)
	mono      = s.Font("monospace")
	muted     = s.TextColor(s.Palette.TextMuted)
	round     = s.Radius(999)
	snappy    = ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})
	underRule = s.Of(filled, s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	overRule  = s.Of(filled, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))

	listBase = s.Of(s.Gap(2), s.Padding(6))
	rowBase  = s.Of(across, s.Gap(12), s.Padding(8))
	metaBase = s.Of(across, s.Gap(6))
	wordBase = s.Gap(2)
	pickBase = s.Padding(8)
	rowLook  = s.Of(filled, snappy, s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)))
	picked   = s.Checked(s.Background(s.Palette.Accent.Alpha(0.08)))
	cardLook = s.Of(filled, s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.Palette.Text.Alpha(0.06)}))
)

// rem is a font size of n root sizes.
func rem(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// always is an ink that never changes.
func always(ink s.Color) func() s.Color { return func() s.Color { return ink } }

// mixed resolves the theme's from and to, k toward to.
func mixed(t *ui.Theme, from, to s.Color, k float32) s.Color {
	return t.Resolve(from).Mix(t.Resolve(to), k)
}

// blend follows the theme's mix of two palette colors.
func blend(from, to s.Color, k float32) func() s.Color {
	c := ui.Current()
	return func() s.Color { return mixed(c.Theme(), from, to, k) }
}

// glyph is a Lucide icon size DIP square.
func glyph[V ui.StringValue](name V, size float32) ui.Element {
	var el ui.Element
	if read, ok := any(name).(func() string); ok {
		el = ui.Icon(func() *ui.SVG { return icon.Must(read()) })
	} else {
		el = ui.Icon(icon.Must(reflect.ValueOf(name).String()))
	}
	return el.Style(s.Size(size), kept)
}

// card is the shared arriving card surface.
func card(role ui.AccessRole, base ...s.Attr) ui.Element {
	root := ui.Column().BaseStyle(base...).Style(cardLook, s.Radius(kit.Radius(1.5))).Role(role)
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0)
}

// tile is a tinted icon square, units spaces wide.
func tile[V ui.StringValue](mark V, ink func() s.Color, units float32) ui.Element {
	box := ui.Box().BaseStyle(centered, s.Size(4*units)).Style(kept, s.Radius(kit.Radius(1)), s.TextColor(ink),
		s.Background(func() s.Color { return ink().Alpha(0.12) }))
	return box.Children(func() { glyph(mark, 16).Style(s.Size(kit.Space(units / 2))) })
}

// tag is a tinted monospace label, at most width DIP.
func tag(text func() string, ink func() s.Color, tint, size, width float32) ui.Element {
	box := ui.Box().BaseStyle(s.Padding(2, 6)).Style(kept, s.Radius(kit.Radius(0.6)), s.TextColor(ink),
		s.Background(func() s.Color { return ink().Alpha(tint) }))
	return box.Children(func() {
		ui.Text(text).BaseStyle(s.MaxWidth(width)).Style(mono, rem(size), bold, kept, s.SingleLine(true))
	})
}

// empty is a centered empty-list state.
func empty(mark, text string) {
	col := ui.Column().BaseStyle(s.Gap(8), s.Align(s.Center), s.Padding(24, 12)).Style(filled)
	kit.Arrive(col, kit.From{Scale: 0.9, Fade: 1}, 0).Children(func() {
		tile(mark, always(s.Palette.TextMuted), 10)
		kit.Muted(text).Style(rem(0.85))
	})
}

// drawIn goes from 0 to 1 once.
func drawIn(d time.Duration) *ui.Animated {
	return ui.Keyframes([]ui.Keyframe{{}, {At: d, Value: 1, Ease: ui.EaseOut}})
}

// paints draws e inside its box, again as reads change.
func paints(e ui.Element, radius float32, reads func(), fn func(p *ui.Painter, r ui.Rect)) ui.Element {
	ui.Effect(func() {
		reads()
		e.Repaint()
	})
	return e.Draw(kit.Inside(radius, fn))
}

// meter is a bar, units spaces high, filled to share.
func meter[V ui.StringValue](label V, share func() float64, ink func() s.Color, units float32) ui.Element {
	level := func() float64 { return max(0, min(1, share())) }
	bar := ui.Box().BaseStyle(s.Height(4*units)).Style(filled, round, s.Background(s.Palette.SurfaceHover)).
		Role(ui.RoleMeter).Label(label).Range(0, 1, level)
	grow := drawIn(600 * time.Millisecond)
	at := ui.AnimateTo(func() float32 { return float32(level()) }, ui.Smooth)
	col := ui.AnimateColorTo(ink, ui.Snappy)
	return paints(bar, 999, func() { grow.Get(); at.Get(); col.Get() }, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * grow.Peek() * at.Peek(), H: r.H}, col.Peek(), 999)
	})
}

// outline is a bordered action with an icon.
func outline[V ui.StringValue](label V, text, mark string, ink s.Color, fn func()) ui.Element {
	over := blend(s.Palette.Border, ink, 0.6)
	b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(6), s.Padding(6, 10)).Style(kept, s.Radius(kit.Radius(1)),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.TextColor(ink),
		s.Dynamic(func() s.Attr { return s.Hover(s.Background(ink.Alpha(0.1)), s.BorderColor(over())) })))
	return b.Label(label).OnClick(fn).Children(func() {
		glyph(mark, 14)
		ui.Text(text).Style(rem(0.78), bold, kept)
	})
}

// hoverRow is a list row that lights under the pointer.
func hoverRow(base ...s.Attr) ui.Element {
	return ui.Box().BaseStyle(base...).Style(rowLook, s.Radius(kit.Radius(1)))
}

// pickRow is a row that selects id; cue Select.
func pickRow(root ui.Element, component, id string, selected *ui.Signal[string], place func() int) ui.Element {
	b := kit.Press(ui.ButtonBase().Style(rowLook, picked, s.Radius(kit.Radius(1))))
	return b.Checked(func() bool { return selected.Get() == id }).OnClick(func() {
		if selected.Peek() == id {
			return
		}
		selected.Set(id)
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log(component, "selected", "index", place())
	})
}

// stepMark is a step's icon; running spins.
func stepMark(state func() StepState) {
	popped := kit.From{Scale: 0.4, Fade: 1}
	ui.DynamicOn(state, func(v StepState) {
		switch v {
		case StepRunning:
			turn := ui.Keyframes([]ui.Keyframe{{}, {At: time.Second, Value: 360, Ease: ui.Linear}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
			glyph("loader-circle", 16).Style(s.TextColor(s.Palette.Accent), ui.LivePose(ui.AnimatedPose{Rotate: turn}))
		case StepDone:
			kit.Arrive(glyph("circle-check", 16).Style(s.TextColor(s.Palette.Success)), popped, 0)
		case StepFailed:
			kit.Arrive(glyph("circle-x", 16).Style(s.TextColor(s.Palette.Danger)), popped, 0)
		default:
			glyph("circle-dashed", 16).Style(muted)
		}
	})
}

// chevron turns down while open; hidden without content.
func chevron(open, content func() bool) ui.Element {
	return glyph("chevron-right", 14).Style(muted, ui.Animate(&ui.Transition{Animation: ui.Snappy}),
		s.When(func() bool { return !content() }, s.Opacity(0)), s.When(open, s.Rotate(90)))
}

// dot joins two meta texts with a drawn dot.
func dot() {
	ui.Box().BaseStyle(s.Size(3)).Style(kept, round, s.Background(s.Palette.TextMuted.Alpha(0.6)))
}

// light is a status dot, units spaces wide.
func light(ink func() s.Color, units float32) ui.Element {
	return ui.Box().BaseStyle(s.Size(4*units)).Style(kept, round, snappy, s.Background(ink))
}

// spark is a line through values scaled into r.
func spark(r ui.Rect, values []float64, lo, hi float64) *ui.Path {
	var p ui.Path
	span := hi - lo
	if span <= 0 {
		span = 1
	}
	for i, v := range values {
		x := r.X
		if len(values) > 1 {
			x += r.W * float32(i) / float32(len(values)-1)
		}
		y := r.Y + r.H - r.H*float32((v-lo)/span)
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return &p
}

// shaded strokes a spark over its area, up to draw.
func shaded(p *ui.Painter, r ui.Rect, values []float64, lo, hi float64, draw, width float32, ink, fill s.Color) {
	area := spark(r, values, lo, hi)
	area.LineTo(r.X+r.W, r.Y+r.H)
	area.LineTo(r.X, r.Y+r.H)
	p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * draw, H: r.H}, 0, func() { p.FillPath(area.Close(), fill) })
	p.StrokePath(spark(r, values, lo, hi).Trim(0, draw), width, ink)
}

// ring is a circle path starting at the top, clockwise.
func ring(cx, cy, r float32) *ui.Path {
	const k = 0.5522847498
	var p ui.Path
	p.MoveTo(cx, cy-r)
	p.CubeTo(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy)
	p.CubeTo(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r)
	p.CubeTo(cx-r*k, cy+r, cx-r, cy+r*k, cx-r, cy)
	p.CubeTo(cx-r, cy-r*k, cx-r*k, cy-r, cx, cy-r)
	return p.Close()
}

// chart draws in a shaded line, line wide per height.
func chart(label string, high float32, d time.Duration, line, tint float32, data func() ([]float64, float64, float64), ink func() s.Color) {
	box := ui.Box().BaseStyle(s.Height(high)).Style(filled).Role(ui.RoleImage).Label(label)
	draw := drawIn(d)
	paints(box, 0, func() { data(); ink(); draw.Get() }, func(p *ui.Painter, r ui.Rect) {
		var values []float64
		var lo, hi float64
		var col s.Color
		ui.Untrack(func() bool { values, lo, hi = data(); col = ink(); return true })
		if len(values) > 1 {
			shaded(p, r, values, lo, hi, draw.Peek(), r.H*line, col, col.Alpha(tint))
		}
	})
}

// given shows then while text is not empty.
func given(text func() string, then func()) {
	ui.Show(func() bool { return text() != "" }, then)
}
