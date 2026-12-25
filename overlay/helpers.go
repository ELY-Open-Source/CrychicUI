// Package overlay holds dialogs, sheets, popovers and menus.
package overlay

import (
	"fmt"
	"math"
	"reflect"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	// BaseStyle replaces a Row's own direction and centering.
	line     = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	atTop    = s.Of(s.Direction(s.Horizontal), s.Align(s.Start))
	atEnd    = s.Of(line, s.Justify(s.End), s.Gap(8))
	centered = s.Of(line, s.Justify(s.Center), s.NoShrink(true))
	filled   = s.Width(s.Fill)
	bold     = s.FontWeight(s.Bold)
	single   = s.SingleLine(true)
	atStart  = s.AlignSelf(s.Start)
	round    = s.Radius(999)
	small    = s.Of(s.Size(16, 16), s.NoShrink(true))
	over     = s.Of(s.Position(s.Absolute), s.Insets(0))
	growing  = s.Of(s.Grow(1), s.MinWidth(0))

	snappy  = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	paper   = s.Background(s.Palette.Background)
	edged   = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	hovered = s.Of(s.Background(s.Palette.SurfaceHover.Alpha(0)), s.Hover(s.Background(s.Palette.SurfaceHover)))
	tinted  = s.Background(s.Palette.Accent.Alpha(0.12))
	popped  = s.Of(paper, edged, shadow(8, 24, 0.16))
	raised  = s.Of(paper, shadow(12, 32, 0.24))
)

func shadow(y, blur, a float32) s.Attr {
	return s.Shadow(s.BoxShadow{Y: y, Blur: blur, Color: kit.Shade(a)})
}

// moved logs open turning, with cues for on and off.
func moved(open func() bool, component string, cues ...sound.Cue) {
	ui.Watch(open, func(on, was bool) {
		if on == was {
			return
		}
		kit.Log(component, "open", on)
		if i := 1 - int(unit(on)); i < len(cues) {
			sound.Play(cues[i])
		}
	})
}

// bound follows open; changed hears only the user's changes.
func bound(open *ui.Signal[bool], changed func()) *ui.Signal[bool] {
	shown := ui.NewSignal(open.Peek())
	ui.Watch(open.Get, func(on, _ bool) { shown.Set(on) })
	ui.Watch(shown.Get, func(on, _ bool) {
		if on == open.Peek() {
			return
		}
		open.Set(on)
		call(changed)
		// The caller refuses by setting open again.
		shown.Set(open.Peek())
	})
	return shown
}

// closer closes open for the user and tells onClose.
func closer(open *ui.Signal[bool], onClose func()) func() {
	return func() {
		open.Set(false)
		call(onClose)
	}
}

func call(fn func()) {
	if fn != nil {
		fn()
	}
}

func tell(fn func(id string), id string) {
	if fn != nil {
		fn(id)
	}
}

// ignoreHeld drops a key's repeats until it is pressed anew.
func ignoreHeld(el ui.Element) {
	fresh := map[ui.Key]bool{}
	el.OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyUnknown {
			return false
		}
		if !k.Repeat {
			fresh[k.Key] = true
		}
		return !fresh[k.Key]
	})
}

// escapes lets one Escape shut, past el's own tooltip.
func escapes(el ui.Element, shut func()) {
	el.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyEscape || k.Mods != 0 || k.Repeat {
			return false
		}
		shut()
		return true
	})
}

// enter gives a popup's panel the focus as it opens.
func enter(panel ui.Element) { panel.TabStop(false).AutoFocus() }

// dialog shows a styled panel over a dim while open.
func dialog(open *ui.Signal[bool], onClose func(), label string, width float32, body func()) {
	ui.DialogBase(bound(open, onClose), func(back, panel ui.Element) {
		ignoreHeld(panel)
		kit.Arrive(back.Style(s.Background(kit.Shade(0.4))), kit.From{Fade: 1}, 0)
		panel.Label(label).BaseStyle(s.MaxWidth(width), s.Padding(20), s.Gap(12)).Style(filled, raised, s.Radius(kit.Radius(1.5)))
		kit.Arrive(panel, kit.From{Scale: 0.95, Fade: 1}, 0)
		body()
	})
}

// side shows a panel over a backdrop; place styles both.
func side(open *ui.Signal[bool], onClose func(), label string, place func(back, panel ui.Element), from func() kit.From, body func()) {
	ui.DialogBase(bound(open, onClose), func(back, panel ui.Element) {
		ignoreHeld(panel)
		kit.Arrive(back.Style(s.Background(kit.Shade(0.3))), kit.From{Fade: 1}, 0)
		place(back, panel.Label(label).Style(raised))
		kit.Arrive(panel, from(), 0)
		body()
	})
}

// bottom places a side panel on the window's bottom edge.
func bottom(back, panel ui.Element) {
	back.Style(s.Justify(s.End))
	panel.BaseStyle(s.MaxWidth(480), s.Padding(20), s.Gap(12)).Style(filled, s.Radius(kit.Radius(2)))
}

func rising() kit.From { return kit.From{Y: 240} }

// fromEnd is an arrival from the window's end, distance away.
func fromEnd(distance float32) func() kit.From {
	c := ui.Current()
	return func() kit.From {
		if ui.Untrack(c.Direction) == ui.RightToLeft {
			return kit.From{X: -distance}
		}
		return kit.From{X: distance}
	}
}

// pop styles a popover's panel, which scales in.
func pop(panel ui.Element, scale float32, base ...s.Attr) ui.Element {
	panel.BaseStyle(base...).Style(popped, s.Radius(kit.Radius(1)), s.Origin(0.5, 0))
	return kit.Arrive(panel, kit.From{Scale: scale, Fade: 1}, 0)
}

func below(offset float32) ui.Placement { return ui.Placement{Side: ui.SideBottom, Offset: offset} }

// heading is a title row with a close button.
func heading(title, closeLabel string, shut func()) {
	ui.Box().BaseStyle(line, s.Gap(8)).Style(filled).Children(func() {
		ui.Text(title).Style(bold, single, growing, s.FontSize(kit.Rem(1.1)))
		b := square(closeLabel, 32).Style(hovered, s.Radius(kit.Radius(1))).OnClick(shut)
		escapes(b, shut)
		b.Children(func() { glyph("x") })
	})
}

// square is an icon button's geometry, named by its tooltip.
func square[L ui.StringValue](label L, size float32) ui.Element {
	return kit.Press(ui.ButtonBase().BaseStyle(centered, s.Width(size), s.Height(size)).Label(label).Tooltip(label))
}

// primary is a filled button in tone; fn cues.
func primary(label string, tone func(t *ui.Theme) s.Color, fn func()) ui.Element {
	return kit.Press(ui.ButtonBase().BaseStyle(centered, s.Padding(8, 16)).Label(label)).Style(s.Radius(kit.Radius(1)), inked(tone)).
		OnClick(fn).Children(func() { ui.Text(label).Style(bold, single) })
}

// inked fills with tone, nearer to its text while hovered.
func inked(tone func(t *ui.Theme) s.Color) s.Attr {
	c := ui.Current()
	return s.Dynamic(func() s.Attr {
		t := c.Theme()
		back, ink := t.Resolve(tone(t)), t.Resolve(t.AccentText)
		return s.Of(s.TextColor(ink), s.Background(back), s.Hover(s.Background(back.Mix(ink, 0.12))))
	})
}

func accent(t *ui.Theme) s.Color { return t.Accent }
func danger(t *ui.Theme) s.Color { return t.Danger }

// quiet is a ghost button; fn cues.
func quiet(label string, fn func()) ui.Element {
	return kit.Press(ui.ButtonBase().BaseStyle(centered, s.Padding(8, 12)).Label(label)).Style(hovered, s.Radius(kit.Radius(1))).
		OnClick(fn).Children(func() { ui.Text(label).Style(single) })
}

func glyph(name string) ui.Element { return ui.Icon(icon.Must(name)).Style(small) }

// swapping is a glyph that crosses over between names.
func swapping(name func() string) ui.Element {
	return ui.Icon(func() *ui.SVG { return icon.Must(name()) }).ContentTransition(ui.ContentTransition{}).Style(small)
}

// badge is a tinted box holding an accent glyph.
func badge(name string, size float32, look ...s.Attr) ui.Element {
	return ui.Box().BaseStyle(centered, s.Width(size), s.Height(size)).Style(tinted, s.Of(look...)).
		Children(func() { glyph(name).Style(s.TextColor(s.Palette.Accent)) })
}

// lighter follows the lighter of the text and background colors.
func lighter() func() s.Color {
	c := ui.Current()
	return func() s.Color {
		t := c.Theme()
		a, b := t.Resolve(t.Text), t.Resolve(t.Background)
		if int(a.R)+int(a.G)+int(a.B) > int(b.R)+int(b.G)+int(b.B) {
			return a
		}
		return b
	}
}

// identified checks that ids are set and unique.
func identified(name string, ids []string) {
	if slices.Contains(ids, "") {
		panic(name + " requires non-empty item ID")
	}
	kit.Unique(ids, same, name)
}

// oneOf checks that chosen always holds one of ids.
func oneOf(bad string, ids []string, chosen *ui.Signal[string], none bool) {
	ui.Effect(func() {
		if id := chosen.Get(); !(none && id == "") && !slices.Contains(ids, id) {
			panic(bad)
		}
	})
}

func same(text string) string { return text }

func idsOf[T any](list []T, id func(T) string) []string {
	ids := make([]string, len(list))
	for i, it := range list {
		ids[i] = id(it)
	}
	return ids
}

// nonNil panics on a nil value or a dead element.
func nonNil(component, what string, v any) {
	el, ok := v.(ui.Element)
	if ok && !el.Valid() || kit.IsNil(v) {
		panic(fmt.Sprintf("overlay: %s requires non-nil %s", component, what))
	}
}

// blank finds a nil or empty text.
func blank[V ui.StringValue](text V) bool { return reflect.ValueOf(text).IsZero() }

// follow reads a followed value; nil if v is plain.
func follow[T any](v any) func() T {
	switch x := v.(type) {
	case func() T:
		return x
	case ui.Reader[T]:
		return x.Get
	}
	return nil
}

func str[V ui.StringValue](v V) func() string {
	if read := follow[string](v); read != nil {
		return read
	}
	text := reflect.ValueOf(v).String()
	return func() string { return text }
}

func num[V ui.FloatValue](v V) func() float64 {
	if read := follow[float64](v); read != nil {
		return read
	}
	n := reflect.ValueOf(v).Convert(reflect.TypeFor[float64]()).Float()
	return func() float64 { return n }
}

// current reads text untracked, to label a panic.
func current[V ui.StringValue](text V) string {
	if kit.IsNil(text) {
		return ""
	}
	return ui.Untrack(str(text))
}

// def sets an empty copy field to its English default.
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// valid reports whether i indexes n items.
func valid(i, n int) bool { return i >= 0 && i < n }

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// finite reports v is a number and not infinite.
func finite(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

// toned is a feedback tone's color and Lucide icon.
func toned(tone feedback.Tone) (s.Color, string) {
	switch tone {
	case feedback.ToneInfo:
		return s.Palette.Accent, "info"
	case feedback.ToneSuccess:
		return s.Palette.Success, "circle-check"
	case feedback.ToneWarning:
		return s.Palette.Warning, "triangle-alert"
	case feedback.ToneDanger:
		return s.Palette.Danger, "circle-x"
	}
	panic("overlay: unknown tone")
}
