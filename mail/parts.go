package mail

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	across = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	middle = s.Of(s.Align(s.Center), s.Justify(s.Center))
	filled = s.Width(s.Fill)
	kept   = s.NoShrink(true)
	bold   = s.FontWeight(s.Bold)
	pill   = s.Radius(999)
	muted  = s.TextColor(s.Palette.TextMuted)
	rest   = s.Of(s.Grow(1), s.MinWidth(0))
	cut    = s.SingleLine(true)
	line   = s.Of(filled, s.MinWidth(0), cut)
	eased  = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	below  = s.Of(s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	above  = s.Of(s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))

	rowBase = s.Padding(8, 10)
	rowLook = s.Of(filled, kept, s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Checked(s.Background(s.Palette.Accent.Alpha(0.1))))
	chipBase = s.Padding(4, 10)
	chipLook = s.Of(kept, pill, s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
		s.Hover(s.Background(s.Palette.SurfaceHover)))
)

// text is n rem high.
func text[V ui.StringValue](v V, n float32, look ...s.Attr) ui.Element {
	return ui.Text(v).Style(s.FontSize(kit.Rem(n))).Style(look...)
}

// quiet is secondary text n rem high.
func quiet[V ui.StringValue](v V, n float32, look ...s.Attr) ui.Element {
	return kit.Muted(v).Style(s.FontSize(kit.Rem(n))).Style(look...)
}

// bar is a centered row with base.
func bar(base ...s.Attr) ui.Element {
	return ui.Box().BaseStyle(across, s.Of(base...))
}

// card is the shared arriving card surface.
func card(base ...s.Attr) ui.Element {
	root := kit.Card().BaseStyle(base...).Style(filled).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0)
}

// mix goes k of the way from a to b.
func mix(a, b s.Color, k float32) func() s.Color {
	c := ui.Current()
	return func() s.Color {
		t := c.Theme()
		return t.Resolve(a).Mix(t.Resolve(b), k)
	}
}

// shade is base, and in a state k toward over.
func shade(state func(...s.Attr) s.Attr, base func() s.Color, over s.Color, k float32) s.Attr {
	c := ui.Current()
	return s.Dynamic(func() s.Attr {
		t := c.Theme()
		at := t.Resolve(base())
		return s.Of(s.Background(at), state(s.Background(at.Mix(t.Resolve(over), k))))
	})
}

// glyph is a small icon in the current text color.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(s.Size(size), kept)
}

// swap is a glyph whose next mark pops in.
func swap(mark func() string, size, scale float32) {
	ui.DynamicOn(mark, func(m string) { kit.Arrive(glyph(m, size), kit.From{Scale: scale, Fade: 1}, 0) })
}

// tile is a tinted rounded icon square.
func tile(name string, ink func() s.Color) ui.Element {
	return ui.Box().BaseStyle(middle, s.Size(32)).Style(kept, s.Radius(kit.Radius(1)), s.TextColor(ink),
		s.Background(func() s.Color { return ink().Alpha(0.12) })).Children(func() { glyph(name, 16) })
}

// avatar is a person's circle, units theme spaces wide.
func avatar[V ui.StringValue](name V, units float32) ui.Element {
	return display.Avatar(name, nil).Style(s.Size(kit.Space(units)), s.FontSize(kit.Rem(units*0.08)), kept, s.AlignSelf(s.Center))
}

// row is a full-width pressable list row.
func row[V ui.StringValue](label V, on func() bool, click func()) ui.Element {
	return kit.Press(ui.ButtonBase().BaseStyle(rowBase).Style(rowLook, s.Radius(kit.Radius(1))).Label(label).Checked(on)).OnClick(click)
}

// nothing is an empty list's icon and note.
func nothing(mark, note string) {
	bar(s.Gap(8), s.Padding(8)).Style(muted).Children(func() {
		glyph(mark, 16)
		text(note, 0.8, kept)
	})
}

// toggle is a labeled switch with a sliding knob.
func toggle(label func() string, on func() bool, click func()) ui.Element {
	b := kit.Press(ui.ButtonBase().BaseStyle(s.Size(36, 20)).Style(kept, pill).Label(label).Checked(on)).OnClick(click)
	return track(b, on, s.Hover)
}

// track paints e as a switch with a sliding knob.
func track(e ui.Element, on func() bool, state func(...s.Attr) s.Attr) ui.Element {
	c := ui.Current()
	x := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
	e.Style(s.Dynamic(func() s.Attr {
		if on() {
			return s.Of(s.Background(s.Palette.Accent), state(s.Background(s.Palette.Accent)))
		}
		t := c.Theme()
		at := t.Resolve(t.SurfaceHover)
		return s.Of(s.Background(at), state(s.Background(at.Mix(t.Resolve(t.Border), 0.6))))
	})).Draw(func(p *ui.Painter, r ui.Rect) {
		pad := r.H * 0.1
		d := r.H - 2*pad
		p.Fill(ui.Rect{X: r.X + pad + x.Peek()*(r.W-r.H), Y: r.Y + pad, W: d, H: d}, s.Palette.Background, d/2)
	})
	repaint(e, x.Get)
	return e
}

var (
	actionBase = s.Of(s.Align(s.Center), s.Gap(6))
	circleBase = s.Of(middle, s.Size(48))
)

// roundAction is a round icon button captioned below.
func roundAction(label string, mark func() string, look func() (bg, ink s.Color), click func()) ui.Element {
	b := kit.Press(ui.ButtonBase().BaseStyle(actionBase).Style(kept).Label(label).Group()).OnClick(click)
	return b.Children(func() {
		ui.Box().BaseStyle(circleBase).Style(pill, eased, s.TextColor(func() s.Color {
			_, ink := look()
			return ink
		}), shade(s.GroupHover, func() s.Color {
			bg, _ := look()
			return bg
		}, s.Palette.Text, 0.1)).Children(func() { swap(mark, 18, 0.6) })
		text(label, 0.72, kept)
	})
}

// paint is a roundAction's unchanging look.
func paint(bg, ink s.Color) func() (s.Color, s.Color) {
	return func() (s.Color, s.Color) { return bg, ink }
}

// timeChoice is a row offering one time.
func timeChoice(label, mark string, when func() string, on, off func() bool, click func()) ui.Element {
	return row(label, on, click).Disabled(off).Children(func() {
		bar(s.Gap(10)).Style(filled).Children(func() {
			glyph(mark, 16).Style(s.TextColor(s.Palette.Accent))
			text(label, 0.85, rest, cut)
			quiet(when, 0.75, kept)
			ui.Show(on, func() {
				kit.Arrive(glyph("check", 14).Style(s.TextColor(s.Palette.Accent)), kit.From{Scale: 0.5, Fade: 1}, 0)
			})
		})
	})
}

// dateLine is the row that picks another date.
func dateLine(root ui.Element, at *ui.Signal[time.Time], mark, label string, log func()) {
	bar(s.Gap(10), s.Padding(6, 10)).Style(filled).Children(func() {
		glyph(mark, 16).Style(muted)
		ui.DateInput(at).Label(label).Style(s.Grow(1)).OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Select)
			log()
		})
	})
}

// slip fades e in from y spaces off while shown.
func slip(e ui.Element, y float32, shown func() bool) ui.Element {
	at, space := ui.AnimateTo(func() float32 { return unit(shown()) }, ui.Snappy), kit.Space(y)
	return e.Style(ui.LiveOpacity(at), ui.LivePose(func() s.Transform { return s.Transform{Y: space() * (1 - at.Get())} }))
}

// chooseTime sets at as root's user edit; cue Select.
func chooseTime(root ui.Element, at *ui.Signal[time.Time], v time.Time) {
	at.Set(v)
	root.SetChanged()
	sound.Play(sound.Select)
}
