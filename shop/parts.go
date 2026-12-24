package shop

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	row     = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	topRow  = s.Of(s.Direction(s.Horizontal), s.Align(s.Start))
	middle  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center))
	single  = s.Columns(s.Repeat(1, s.Fr(1)))
	cell    = s.Of(s.ColumnStart(1), s.RowStart(1))
	filled  = s.Width(s.Fill)
	whole   = s.Of(filled, s.Height(s.Fill))
	rest    = s.Of(s.Grow(1), s.MinWidth(0))
	share   = s.Of(rest, s.Basis(0))
	kept    = s.NoShrink(true)
	hug     = s.AlignSelf(s.Start)
	bold    = s.FontWeight(s.Bold)
	muted   = s.TextColor(s.Palette.TextMuted)
	line    = s.Of(filled, s.MinWidth(0), s.SingleLine(true))
	struck  = s.Of(muted, s.Strikethrough(true))
	pill    = s.Radius(999)
	clipped = s.Overflow(s.Clip)
	edge    = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	below   = s.Of(s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	above   = s.Of(s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	eased   = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	smooth  = ui.Animate(&ui.Transition{Animation: ui.Smooth})

	// solid is a filled accent button.
	solid = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Hover(s.Background(s.Palette.AccentHover)))
	// done keeps a solid button green.
	done = s.Of(s.Background(s.Palette.Success), s.Hover(s.Background(s.Palette.Success)))
	// plain is a button seen only under the pointer.
	plain = s.Of(s.Background(s.Palette.SurfaceHover.Alpha(0)), s.Hover(s.Background(s.Palette.SurfaceHover)))
	// option is an outlined button that tints while chosen.
	option = s.Of(edge, s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)))
	picked = s.Checked(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.08)))
	chip   = s.Of(option, s.TextColor(s.Palette.Text), s.Checked(s.BorderColor(s.Palette.Accent),
		s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent)))

	markBase  = s.Of(middle, s.Size(18, 18))
	markLook  = s.Of(kept, edge, eased, s.Background(s.Palette.Accent.Alpha(0)))
	stepBase  = s.Of(middle, s.Size(28, 28))
	panelLook = s.Of(edge, s.Background(s.Palette.Background), s.Origin(0.5, 0),
		s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: kit.Shade(0.16)}))
)

// size is text n rem high.
func size(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// round has the theme's corners.
func round() s.Attr { return s.Radius(kit.Radius(1)) }

// card is the shared card, arriving from y below.
func card(y float32, base ...s.Attr) ui.Element {
	return kit.Arrive(kit.Card().BaseStyle(base...).Style(filled), kit.From{Y: y, Fade: 1}, 0)
}

// mixed styles e with mixes of the theme's colors.
func mixed(look func(mix func(a, b s.Color, k float32) s.Color) s.Attr) s.Attr {
	c := ui.Current()
	return s.Dynamic(func() s.Attr {
		t := c.Theme()
		return look(func(a, b s.Color, k float32) s.Color { return t.Resolve(a).Mix(t.Resolve(b), k) })
	})
}

// glyph is a square Lucide icon.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(s.Size(size), kept)
}

// swap is a glyph whose mark cross-fades.
func swap(mark func() string, size float32) ui.Element {
	return ui.Icon(func() *ui.SVG { return icon.Must(mark()) }).ContentTransition(ui.ContentTransition{}).Style(s.Size(size), kept)
}

// when shows body only while there is text.
func when(text func() string, body func()) {
	ui.Show(func() bool { return text() != "" }, body)
}

// picture shows an image that covers its box.
func picture(img func() *ui.Bitmap) ui.Element {
	return ui.Image(func() ui.ImageSource {
		if b := img(); b != nil {
			return b
		}
		return nil
	}).Fit(ui.Cover).Style()
}

// framed fills the width, its height by ratio.
func framed(ratio float32) s.Attr { return s.Of(filled, s.Height(s.Auto), s.AspectRatio(ratio)) }

// square is a rounded picture, n units wide.
func square(img func() *ui.Bitmap, n float32) ui.Element {
	return picture(img).Style(s.Size(kit.Space(n)), kept, round())
}

// thumb is a square product image or a package tile.
func thumb(img func() *ui.Bitmap, n float32) ui.Element {
	return ui.Box().Style(kept).Children(func() {
		ui.Show(func() bool { return img() != nil }, func() { square(img, n) }, func() {
			tile(n, round(), s.Background(s.Palette.Surface), muted).Children(func() { glyph("package", 16) })
		})
	})
}

// tile is a square n units wide with centered content.
func tile(n float32, look ...s.Attr) ui.Element {
	return ui.Box().BaseStyle(middle, s.Size(n*4, s.Px(n*4))).Style(kept, s.Of(look...))
}

// pops scales by a bounce: nothing, then whole.
func pops(on func() bool) s.Attr {
	at := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
	// A zero Scale in a Transform means none.
	return ui.LivePose(func() s.Transform { return s.Transform{Scale: max(0.001, at.Get())} })
}

// hop is a hump of k while on changes over.
func hop(on func() bool, k, turn float32) s.Attr {
	at := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
	return ui.LivePose(func() s.Transform {
		v := at.Get()
		return s.Transform{Rotate: turn * v, Scale: 1 + k*v*(1-v)}
	})
}

// radio is a ring whose dot pops in when on.
func radio(on func() bool) {
	ui.Box().BaseStyle(markBase).Style(markLook, pill, s.When(on, s.BorderColor(s.Palette.Accent))).Children(func() {
		ui.Box().BaseStyle(s.Size(10, 10)).Style(pill, s.Background(s.Palette.Accent), pops(on))
	})
}

// checkbox is a square that fills and pops a check.
func checkbox(on func() bool) {
	ui.Box().BaseStyle(markBase).Style(markLook, s.Radius(kit.Space(1)), s.TextColor(s.Palette.AccentText),
		s.When(on, s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent))).Children(func() {
		glyph("check", 12).Style(pops(on))
	})
}

// fills draws a bar's share; nub keeps it round.
func fills(bar ui.Element, at ui.Reader[float32], nub bool, ink func(t *ui.Theme) s.Color) ui.Element {
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		k := at.Peek()
		if k <= 0 {
			return
		}
		w := r.W * k
		if nub {
			w = max(r.H, w)
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, ink(p.Theme()), 999)
	}))
	repaint(bar, at.Get)
	return bar
}

func inked(c s.Color) func(*ui.Theme) s.Color { return func(*ui.Theme) s.Color { return c } }

// link joins two steps, filling once reached.
func link(margin float32, ink s.Color, reached func() bool) {
	bar := ui.Box().BaseStyle(s.Height(2), s.Margin(margin, 4, 0, 4)).Style(s.Grow(1), pill, s.Background(s.Palette.Border))
	fills(bar, ui.AnimateTo(func() float32 { return unit(reached()) }, ui.Smooth), false, inked(ink))
}

// stars draws five stars, rating of them filled warm.
func stars(rating func() float64, n float32) ui.Element {
	fill := ui.AnimateTo(func() float32 {
		v := rating()
		if !(v >= 0 && v <= 5) {
			panic(fmt.Sprintf("shop: stars need a rating in [0,5], got %v", v))
		}
		return float32(v)
	}, ui.Smooth)
	box := starRow(fill.Peek, n)
	repaint(box, fill.Get)
	return box
}

// starRow is five stars n units high, fill warm.
func starRow(fill func() float32, n float32) ui.Element {
	return ui.Box().BaseStyle(s.Size(22.4*n, s.Px(4*n))).Style(kept).Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		side, gap := r.H, r.H*0.15
		row := func(ink s.Color) {
			for i := range 5 {
				var path ui.Path
				starPath(&path, r.X+float32(i)*(side+gap)+side/2, r.Y+side/2, side/2)
				p.FillPath(&path, ink)
			}
		}
		row(s.Palette.Border)
		at := fill()
		whole := float32(int(at))
		w := whole*(side+gap) + (at-whole)*side
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, 0, func() { row(s.Palette.Warning) })
	}))
}

// starPath traces a five-point star around (x, y).
func starPath(p *ui.Path, x, y, radius float32) {
	for i := range 10 {
		rr := radius
		if i%2 == 1 {
			rr = radius * 0.45
		}
		a := float64(i)*math.Pi/5 - math.Pi/2
		px, py := x+rr*float32(math.Cos(a)), y+rr*float32(math.Sin(a))
		if i == 0 {
			p.MoveTo(px, py)
		} else {
			p.LineTo(px, py)
		}
	}
	p.Close()
}

// stepper is a minus, count, plus pill; step plays cues.
func stepper(qty, maxQty func() int, less, more string, step func(by int)) {
	ui.Row().Style(kept, pill, edge).Children(func() {
		var dec, inc ui.Element
		side := func(name, mark string, by int, off func() bool, other *ui.Element) ui.Element {
			b := kit.Press(ui.ButtonBase().BaseStyle(stepBase).Label(name).Tooltip(name).Disabled(off).Style(kept, pill, plain))
			return b.OnClick(func() {
				step(by)
				// A side that turns off hands its focus on.
				if off() && b.Focused() {
					other.Focus()
				}
			}).Children(func() { glyph(mark, 14) })
		}
		dec = side(less, "minus", -1, func() bool { return qty() <= 1 }, &inc)
		kit.Numeric(func() string { return fmt.Sprint(qty()) }).BaseStyle(s.MinWidth(20)).Style(size(0.85), bold, s.TextAlign(s.Center))
		inc = side(more, "plus", 1, func() bool { return qty() >= maxQty() }, &dec)
	})
}

// panel styles a popover, arriving from y above.
func panel(p ui.Element, y float32, base ...s.Attr) {
	p.BaseStyle(s.Margin(4, 0, 0, 0), s.Of(base...)).Style(panelLook, round())
	kit.Arrive(p, kit.From{Scale: 0.95, Y: y, Fade: 1}, 0)
}

// reading is a panel's scroll area without controls.
func reading(name string, base ...s.Attr) ui.Element {
	return ui.ScrollView().Label(name).Focusable().FocusRingOffset(-2).BaseStyle(s.Overflow(s.Scroll), s.Of(base...)).Style(filled, round())
}

// grow follows share, rising from zero over d at first.
func grow(d time.Duration, share func() float32) *ui.Memo[float32] {
	rise := ui.Keyframes([]ui.Keyframe{{}, {At: d, Value: 1, Ease: ui.EaseOut}})
	at := ui.AnimateTo(share, ui.Smooth)
	return ui.NewMemo(func() float32 { return rise.Get() * at.Get() })
}
