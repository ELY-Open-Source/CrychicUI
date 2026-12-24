package input

import (
	"math"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	across   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	filled   = s.Width(s.Fill)
	flexible = s.Of(s.Grow(1), s.MinWidth(0))
	medium   = s.FontWeight(500)
	fieldPad = s.Padding(8, 12)
	prefixed = s.Padding(8, 12, 8, 4)

	buttonBase = s.Of(across, s.Justify(s.Center), s.NoShrink(true))
	frameLook  = s.Of(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	easing     = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	edges      = s.Of(s.Hover(s.BorderColor(s.Palette.BorderStrong)), s.Focused(s.BorderColor(s.Palette.Accent)))
	resizing   = ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Opacity: true, Pose: true, Size: true})
)

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

// finite reports whether v is finite.
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// asciiDigits keeps only ASCII digits.
func asciiDigits(s string) string {
	var out strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			out.WriteRune(r)
		}
	}
	return out.String()
}

// str reads any string value.
func str[V ui.StringValue](v V) func() string {
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	fixed := reflect.ValueOf(v).String()
	return func() string { return fixed }
}

// stack is the full-width column a field stands in.
func stack(gap float32) ui.Element { return ui.Column().BaseStyle(s.Gap(gap)).Style(filled) }

// caption is a field's visible label.
func caption(label string) ui.Element { return ui.Text(label).Style(medium) }

// frame is the bordered row around a bare input.
func frame() ui.Element {
	return ui.Box().BaseStyle(across).Style(filled, frameLook, s.Radius(kit.Radius(1)))
}

// bare is an input inside a frame.
func bare(value *ui.Signal[string], hint string, pad s.Attr) *ui.TextInputElement {
	in := ui.TextInputBase(value).Placeholder(hint)
	in.BaseStyle(s.Cursor(s.CursorText), pad).Style(flexible)
	return in
}

// boxed is an input with a border of its own.
func boxed(value *ui.Signal[string], hint string) *ui.TextInputElement {
	in := ui.TextInputBase(value).Placeholder(hint)
	in.BaseStyle(s.Cursor(s.CursorText), fieldPad).Style(filled, s.MinWidth(0), frameLook, s.Radius(kit.Radius(1)))
	return in
}

// forward plays Tick on an edit and tells root.
func forward(root, in ui.Element) {
	forwardIf(root, in, func() bool { return true })
}

// forwardIf plays Tick and tells root only what edited confirms.
func forwardIf(root, in ui.Element, edited func() bool) {
	kit.OnChange(in, sound.Tick).OnChange(func() {
		if edited() {
			root.SetChanged()
		}
	})
}

// shaped rewrites typed text; edited: whether any stayed.
func shaped(in *ui.TextInputElement, value *ui.Signal[string], shape func(string) string) (edited func() bool) {
	at, last := -1, ""
	in.OnChange(func() {
		raw := value.Peek()
		text := shape(raw)
		if text == raw {
			return
		}
		_, caret := in.TextSelection()
		at = utf8.RuneCountInString(shape(string([]rune(raw)[:caret])))
		value.Set(text)
	})
	// It runs after the edit's own handlers.
	ui.WatchFunc(value.Get, func(now, _ string) {
		last = now
		if at >= 0 {
			in.SetTextSelection(at, at)
			at = -1
		}
	}, nil)
	return func() bool { return value.Peek() != last }
}

// part holds what an input shows of the caller's value.
func part[T comparable](whole func() T) *ui.Signal[T] { return ui.NewSignal(ui.Untrack(whole)) }

// forwardPart stores and forwards an edit; p follows whole.
func forwardPart[T comparable](root, in ui.Element, p *ui.Signal[T], whole func() T, store func()) {
	c, editing := ui.Current(), false
	in.OnChange(store)
	forward(root, in)
	in.OnChange(func() {
		// NumberInput writes its text after OnChange, so p waits.
		editing = true
		c.Post(func() {
			editing = false
			p.Set(ui.Untrack(whole))
		})
	})
	ui.Watch(whole, func(v, _ T) {
		if !editing {
			p.Set(v)
		}
	})
}

// rounded reads value as its NumberInput shows it.
func rounded(value *ui.Signal[float64], step float64) func() float64 {
	digits := stepDigits(step)
	return func() float64 {
		v, err := strconv.ParseFloat(strconv.FormatFloat(value.Get(), 'f', digits, 64), 64)
		if err != nil {
			panic(err)
		}
		return v
	}
}

// problem is an error line that fades in while bad.
func problem(bad func() bool, text string) {
	ui.Show(bad, func() {
		kit.Arrive(ui.Text(text).Style(s.TextColor(s.Palette.Danger), s.FontSize(kit.Rem(0.85))), kit.From{Fade: 1}, 0)
	})
}

// glyph is an icon 16 DIP square.
func glyph[V ui.SVGValue](mark V) ui.Element {
	return ui.Icon(mark).Style(s.Size(16, 16), s.NoShrink(true))
}

// iconButton is a quiet action inside a field.
func iconButton[V ui.SVGValue](label string, mark V, pad float32, cue sound.Cue, fn func()) ui.Element {
	b := ui.ButtonBase().Label(label).BaseStyle(buttonBase, s.Padding(pad)).Style(s.TextColor(s.Palette.TextMuted))
	return kit.OnClick(kit.Press(b), cue, fn).Children(func() { glyph(mark).ContentTransition(ui.ContentTransition{}) })
}

// themed is boxed with the theme's hover and focus borders.
func themed(value *ui.Signal[string], hint string) *ui.TextInputElement {
	in := boxed(value, hint)
	in.Style(edges)
	return in
}

// area is a themed text area.
func area(value *ui.Signal[string], hint string) *ui.TextAreaElement {
	in := ui.TextAreaBase(value).Placeholder(hint)
	in.BaseStyle(s.Cursor(s.CursorText), s.Padding(12), s.MinHeight(80)).
		Style(filled, s.MinWidth(0), frameLook, edges, s.Radius(kit.Radius(1)))
	return in
}

// needFinite panics with text once value is not finite.
func needFinite(value *ui.Signal[float64], text string) {
	ui.Effect(func() {
		if !finite(value.Get()) {
			panic(text)
		}
	})
}
