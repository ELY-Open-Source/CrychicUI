package account

import (
	"math"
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
	row    = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	middle = s.Of(row, s.Justify(s.Center))
	bold   = s.FontWeight(s.Bold)
	filled = s.Width(s.Fill)
	whole  = s.Of(filled, s.Height(s.Fill))
	kept   = s.NoShrink(true)
	rest   = s.Of(s.Grow(1), s.MinWidth(0))
	share  = s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0))
	single = s.Of(s.MinWidth(0), s.SingleLine(true))
	muted  = s.TextColor(s.Palette.TextMuted)
	pill   = s.Radius(999)
	center = s.TextAlign(s.Center)
	mono   = s.Font("monospace")
	eased  = ui.Animate(&ui.Transition{Animation: ui.Snappy})

	cardLook = s.Of(filled, s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.Palette.Text.Alpha(0.06)}))
	formBase   = s.Of(s.Gap(16), s.Padding(20))
	noticeBase = s.Of(s.Align(s.Center), s.Gap(12), s.Padding(24, 20))
	listBase   = s.Of(s.Gap(2), s.Padding(6))

	// plain is a surface that lights on hover.
	plain = s.Of(s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)))
	// edged turns its border to the accent when checked.
	edged = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Checked(s.BorderColor(s.Palette.Accent)))

	rowBase = s.Of(row, s.Gap(10), s.Padding(8))
	// rowLook also fades a removed row out.
	rowLook = s.Of(filled, plain, s.Exit(s.Opacity(0)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Opacity: true, ExitDuration: 160 * time.Millisecond}))

	frameLook = s.Of(filled, s.MinWidth(0), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.FocusWithin(s.BorderColor(s.Palette.Accent)), eased)
	frameBase = s.Of(row, s.Gap(8), s.Padding(8, 12))

	primaryBase = s.Of(middle, s.Gap(6), s.Padding(8, 14))
	primaryLook = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
		s.Hover(s.Background(s.Palette.AccentHover)))
	outlineBase = s.Of(middle, s.Gap(6), s.Padding(8, 12))
	roundBase   = s.Of(middle, s.Size(32, 32))
	// removing turns a round button red on hover.
	removing = s.Of(muted, s.Background(s.Palette.Danger.Alpha(0)),
		s.Hover(s.Background(s.Palette.Danger.Alpha(0.12)), s.TextColor(s.Palette.Danger)))
)

// size is text n rem high.
func size(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// round corners follow n times the theme's radius.
func rounded(n float32) s.Attr { return s.Radius(kit.Radius(n)) }

// glyph is a Lucide icon size DIP square.
func glyph(name string, dip float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(s.Size(dip), kept)
}

// swap is a glyph whose next mark arrives from from.
func swap(mark func() string, dip float32, from kit.From) {
	ui.DynamicOn(mark, func(m string) { kit.Arrive(glyph(m, dip), from, 0) })
}

// card is the shared arriving card surface.
func card(base ...s.Attr) ui.Element {
	root := ui.Column().BaseStyle(base...).Style(cardLook, rounded(1.5))
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0)
}

// tile is a tinted icon square, n units.
func tile(mark func() string, ink func() s.Color, n float32) ui.Element {
	box := ui.Box().BaseStyle(middle, s.Size(n*4, s.Px(n*4))).
		Style(kept, rounded(1), s.Background(func() s.Color { return ink().Alpha(0.12) }), s.TextColor(ink))
	return box.Children(func() {
		ui.Icon(func() *ui.SVG { return icon.Must(mark()) }).Style(s.Size(kit.Space(n/2)), kept)
	})
}

// disc is a tinted circle, n units, holding a mark.
func disc(n, tint float32, ink s.Color) ui.Element {
	return ui.Box().BaseStyle(middle, s.Size(n*4, s.Px(n*4))).
		Style(kept, pill, s.Background(ink.Alpha(tint)), s.TextColor(ink))
}

// lines stacks a bold title over what under makes.
func lines(under func()) ui.Element {
	return ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(under)
}

// head is a form header: icon tile, title, optional subtitle.
func head[T ui.StringValue](mark, title string, sub T) {
	ui.Row().BaseStyle(row, s.Gap(12)).Style(filled).Children(func() {
		kit.Arrive(tile(always(mark), always(s.Palette.Accent), 10), kit.From{Scale: 0.6, Fade: 1}, 0)
		lines(func() {
			ui.Text(title).Style(size(1.05), bold, filled)
			note := str(sub)
			kit.Muted(note).Style(size(0.8), filled).Hidden(func() bool { return note() == "" })
		})
	})
}

// captioned puts a muted caption over a frame.
func captioned(caption string, frame func(name ui.Element)) {
	ui.Column().BaseStyle(s.Gap(4)).Style(filled).Children(func() {
		frame(kit.Muted(caption).Style(size(0.78), bold))
	})
}

// field is a framed input named by its caption.
func field(caption, mark string, value *ui.Signal[string], password bool) ui.Element {
	var in ui.Element
	captioned(caption, func(name ui.Element) {
		ui.Box().BaseStyle(frameBase).Style(frameLook, rounded(1), s.Background(s.Palette.Background)).Children(func() {
			glyph(mark, 16).Style(muted)
			in = ui.TextInputBase(value).Placeholder(caption).Password(password).LabelledBy(name).
				Style(size(0.88), s.Grow(1), s.MinWidth(0))
		})
	})
	return in
}

// part is one text of the caller's value.
func part[T comparable](value *ui.Signal[T], of func(*T) *string) *ui.Signal[string] {
	read := func() string {
		v := value.Get()
		return *of(&v)
	}
	text := ui.NewSignal(ui.Untrack(read))
	ui.Watch(read, func(v, _ string) { text.Set(v) })
	return text
}

// store writes edits of in back, then reports them.
func store[T comparable](in ui.Element, text *ui.Signal[string], value *ui.Signal[T], of func(*T) *string, edited func()) ui.Element {
	return in.OnChange(func() {
		v := value.Peek()
		*of(&v) = text.Peek()
		value.Set(v)
		edited()
	})
}

// partField edits one text of the caller's value.
func partField[T comparable](caption, mark string, value *ui.Signal[T], of func(*T) *string, password bool, edited func()) ui.Element {
	text := part(value, of)
	return store(field(caption, mark, text, password), text, value, of, edited)
}

// content is a button's optional icon and its text.
func content[T, M ui.StringValue](text T, mark M) {
	if read := str(mark); ui.Untrack(read) != "" {
		ui.Icon(func() *ui.SVG { return icon.Must(read()) }).Style(s.Size(16), kept)
	}
	ui.Text(text).Style(size(0.85), bold, kept)
}

// primary is the accent action with an optional icon.
func primary[T, M ui.StringValue](label T, mark M) ui.Element {
	b := kit.Press(ui.ButtonBase().BaseStyle(primaryBase).Style(primaryLook, rounded(1)).Label(label))
	return b.Children(func() { content(label, mark) })
}

// outline is the bordered secondary action.
func outline[L, T, M ui.StringValue](label L, text T, mark M, ink s.Color) ui.Element {
	b := kit.Press(ui.ButtonBase().BaseStyle(outlineBase).Label(label).Style(kept, rounded(1), s.TextColor(ink),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(ink.Alpha(0.1))), hoverMix(s.BorderColor[s.Color], s.Palette.Border, ink, 0.6)))
	return b.Children(func() { content(text, mark) })
}

// hoverMix hovers to a color between two, k along.
func hoverMix(of func(s.Color) s.Attr, from, to s.Color, k float32) s.Attr {
	c := ui.Current()
	return s.Dynamic(func() s.Attr {
		t := c.Theme()
		return s.Hover(of(t.Resolve(from).Mix(t.Resolve(to), k)))
	})
}

// roundButton is a round icon button.
func roundButton[L ui.StringValue](label L, look s.Attr, content func()) ui.Element {
	return kit.Press(ui.ButtonBase().BaseStyle(roundBase).Label(label).Style(kept, pill, look)).Children(content)
}

// note is a tinted status line that pops in.
func note[T ui.StringValue](mark string, text T, ink s.Color) {
	line := ui.Row().BaseStyle(row, s.Gap(8), s.Padding(8, 10)).
		Style(filled, rounded(1), s.Background(ink.Alpha(0.1)), s.TextColor(ink))
	kit.Arrive(line, kit.From{Y: -4, Fade: 1}, 0).Children(func() {
		glyph(mark, 16)
		ui.Text(text).Style(size(0.82), bold, rest)
	})
}

// empty is a centered empty-list state.
func empty(mark, text string) {
	col := ui.Column().BaseStyle(s.Gap(8), s.Align(s.Center), s.Padding(24, 12)).Style(filled)
	kit.Arrive(col, kit.From{Scale: 0.9, Fade: 1}, 0).Children(func() {
		kit.Arrive(tile(always(mark), always(s.Palette.TextMuted), 10), kit.From{Scale: 0.5, Fade: 1}, 120*time.Millisecond)
		kit.Muted(text).Style(size(0.85))
	})
}

// meter is a bar filled to share in ink.
func meter(share func() float32, ink func() s.Color) {
	rise := ui.Keyframes([]ui.Keyframe{{}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	at := ui.AnimateTo(ui.NewMemo(func() float32 { return max(0, min(1, share())) }).Get, ui.Smooth)
	col := ui.AnimateColorTo(ui.NewMemo(ink).Get, ui.Snappy)
	bar := ui.Box().BaseStyle(s.Height(6)).Style(filled, pill, s.Background(s.Palette.SurfaceHover))
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * rise.Peek() * at.Peek(), H: r.H}, col.Peek(), 999)
	}))
	repaint(bar, func() { rise.Get(); at.Get(); col.Get() })
}

// dot joins two meta texts with a drawn dot.
func dot() ui.Element {
	return ui.Box().BaseStyle(s.Size(3, 3)).Style(kept, pill, s.Background(s.Palette.TextMuted.Alpha(0.6)))
}

// track is its group's switch drawing with a sliding knob.
func track(on func() bool) {
	c, inset := ui.Current(), kit.Space(0.5)
	x := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
	b := ui.Box().BaseStyle(s.Size(36, 20)).Style(kept, pill, eased, s.Dynamic(func() s.Attr {
		if on() {
			return s.Background(s.Palette.Accent)
		}
		t := c.Theme()
		over := t.Resolve(t.SurfaceHover).Mix(t.Resolve(t.Border), 0.6)
		return s.Of(s.Background(s.Palette.SurfaceHover), s.GroupHover(s.Background(over)))
	}))
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		pad := ui.Untrack(inset)
		d := r.H - 2*pad
		p.Fill(ui.Rect{X: r.X + pad + x.Peek()*(r.W-r.H), Y: r.Y + pad, W: d, H: d}, s.Palette.Background, d/2)
	})
	repaint(b, func() { x.Get(); inset() })
}

// tick is its group's checkbox square; its check pops in.
func tick(on func() bool) {
	ui.Box().BaseStyle(middle, s.Size(20, 20)).Style(kept, rounded(0.6), eased, s.TextColor(s.Palette.AccentText),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.GroupHover(s.BorderColor(s.Palette.Accent)),
		s.When(on, s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent))).Children(func() {
		ui.Show(on, func() { kit.Arrive(glyph("check", 14), kit.From{Scale: 0.3, Fade: 1}, 0) })
	})
}

// headline is a row's bold first line.
func headline(text func() string) ui.Element {
	return ui.Text(text).Style(size(0.85), bold, filled, single)
}

// meta is a row's muted second line.
func meta[T ui.StringValue](text T) ui.Element { return kit.Muted(text).Style(size(0.75), single) }

// metas is a line of metas.
func metas(content func()) {
	ui.Row().BaseStyle(row, s.Gap(6)).Style(filled).Children(content)
}

// list holds a card's rows, or an empty state.
func list(none func() bool, mark, text string, content func(stagger func(ui.Element) ui.Element)) {
	ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
		ui.Show(none, func() { empty(mark, text) })
		content(kit.Stagger())
	})
}

// listRow is a row that lights on hover.
func listRow() ui.Element {
	return ui.Row().BaseStyle(rowBase).Style(rowLook, rounded(1)).Role(ui.RoleListItem)
}

// counted is a card head with a count chip.
func counted(mark, title string, count func() string) {
	kit.CardHead(mark, title, func() { kit.Chip(count, s.Palette.Accent) })
}

// submits is a primary action that waits for valid input.
func submits(label, mark string, in ui.Element, valid func() bool, cue sound.Cue, send func()) ui.Element {
	b := primary(label, mark).Disabled(func() bool { return !valid() })
	return kit.OnClick(b, cue, func() {
		send()
		if b.Focused() && !ui.Untrack(valid) {
			in.Focus() // it turns off under the focus
		}
	})
}

// avatar shows initials, n units wide, text rem high.
func avatar(name func() string, n, rem float32) {
	display.Avatar(name, nil).Style(s.Size(kit.Space(n)), size(rem), kept)
}

// resend makes b count up resent, never past MaxInt.
func resend(root, b ui.Element, component string, resent *ui.Signal[int]) ui.Element {
	return b.Disabled(func() bool { return resent.Get() == math.MaxInt }).OnClick(func() {
		if resent.Peek() == math.MaxInt {
			return
		}
		resent.Set(resent.Peek() + 1)
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log(component, "resent", "count", resent.Peek())
	})
}
