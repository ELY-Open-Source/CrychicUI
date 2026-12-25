// Package data holds tables, lists, trees and queries.
package data

import (
	"math"
	"reflect"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle drops a row's direction, so these state it.
var (
	across   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	centered = s.Of(across, s.Justify(s.Center), s.NoShrink(true))
	filled   = s.Width(s.Fill)
	kept     = s.NoShrink(true)
	rest     = s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0))
	single   = s.Of(s.SingleLine(true), s.MinWidth(0))
	restLine = s.Of(rest, s.SingleLine(true))
	bold     = s.FontWeight(s.Bold)
	muted    = s.TextColor(s.Palette.TextMuted)
	small    = s.Of(s.Size(16, 16), kept)
	edge     = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	raised   = s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.06)})
	struck   = s.Of(s.Strikethrough(true), muted)

	snappy   = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	lights   = s.Hover(s.Background(s.Palette.SurfaceHover))
	tinting  = s.Of(snappy, lights)
	selected = s.Of(s.Background(s.Palette.Accent.Alpha(0.1)), s.Hover(s.Background(s.Palette.Accent.Alpha(0.1))))
	// ruled needs a gap to draw in.
	ruled = s.Rule{Width: 1, Color: s.Palette.Border}

	fading = s.Of(snappy, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
	// springing bounces a row's height open and shut.
	springing = s.Of(ui.Animate(&ui.Transition{Animation: ui.Bouncy}), s.Overflow(s.Clip),
		s.Enter(s.Collapse(true)), s.Exit(s.Collapse(true)))

	lineBase  = s.Of(across, s.Gap(12), s.Padding(8, 12))
	rowBase   = s.Of(across, s.Gap(12))
	stackBase = s.Gap(2)
	cardBase  = s.Of(s.Gap(8), s.Padding(12))
)

// rem is a font size of n root sizes.
func rem(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// rounded is n times the theme's radius.
func rounded(n float32) s.Attr { return s.Radius(kit.Radius(n)) }

// roundRow is the radius at build: RowStyle takes constants only.
func roundRow() s.Attr { return s.Radius(ui.Untrack(ui.Current().Theme).Radius) }

// frame is a bordered box.
func frame(label string) ui.Element {
	return ui.Column().Style(filled, edge, rounded(1), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(label)
}

// ruledFrame is a frame with lines between its rows.
func ruledFrame(label string) ui.Element {
	return frame(label).Style(s.Gap(1)).Dividers(ruled)
}

// glyph is a Lucide icon at the size of text.
func glyph(name string) ui.Element { return ui.Icon(icon.Must(name)).Style(small) }

// swapping is a glyph that crosses over between names.
func swapping(name func() string) ui.Element {
	return ui.Icon(func() *ui.SVG { return icon.Must(name()) }).ContentTransition(ui.ContentTransition{}).Style(small)
}

// chevron is an arrow turning open.
func chevron(open func() bool) {
	c := ui.Current()
	glyph("chevron-right").Style(muted, snappy, s.Rotate(func() float32 {
		switch {
		case !open():
			return 0
		case c.Direction() == ui.RightToLeft:
			return -90
		}
		return 90
	}))
}

// square is an icon button, size wide, named name.
func square[L ui.StringValue](name L, size float32, content func()) ui.Element {
	return kit.Press(ui.ButtonBase().BaseStyle(centered, s.Size(size, s.Length(size))).Label(name)).
		Style(rounded(1)).Children(content)
}

// arrow opens and shuts what name says.
func arrow[L ui.StringValue](name L, open func() bool, flip func()) ui.Element {
	return kit.OnClick(square(name, 24, func() { chevron(open) }).Expanded(open), sound.Toggle, flip)
}

// labeled is a button of an icon and text.
func labeled(name, icon string) ui.Element {
	return kit.Press(ui.ButtonBase().BaseStyle(centered, s.Gap(6), s.Padding(6, 12)).Label(name)).Style(rounded(1), lights).
		Children(func() {
			glyph(icon)
			ui.Text(name)
		})
}

// checkbox is a box whose mark pops in.
func checkbox[L ui.StringValue](label L, on, mixed func() bool, flip func()) ui.Element {
	if mixed == nil {
		mixed = func() bool { return false }
	}
	lit := func() bool { return on() || mixed() }
	b := ui.ButtonBase().Role(ui.RoleCheckBox).Label(label).Checked(on).AccessMixed(mixed)
	return kit.OnClick(b, sound.Toggle, flip).BaseStyle(centered).Children(func() { tickBox(lit, mixed) })
}

// tickBox is the drawn box of a check box.
func tickBox(lit, mixed func() bool) {
	ui.Box().BaseStyle(centered, s.Size(16, 16)).Style(snappy, edge, rounded(0.5), s.Background(s.Palette.Background),
		s.When(lit, s.Background(s.Palette.Accent))).Children(func() {
		ui.Icon(func() *ui.SVG {
			if mixed() {
				return icon.Must("minus")
			}
			return icon.Must("check")
		}).ContentTransition(ui.ContentTransition{}).Style(s.Size(12, 12), kept, s.TextColor(s.Palette.AccentText), pops(lit))
	})
}

// pops scales an element in while on holds.
func pops(on func() bool) s.Attr {
	return ui.LivePose(ui.AnimatedPose{Scale: ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)})
}

// tall is h, or the default for zero.
func tall(h float32) s.Attr {
	checkHeight(h)
	if h == 0 {
		return s.Height(kit.Space(80))
	}
	return s.Height(h)
}

func checkHeight(h float32) {
	if h < 0 || !finite(h) {
		panic("data: Height must be finite and not negative")
	}
}

// bar is a pill filled to frac; it grows in.
func bar(label func() string, frac func() float64, ink func() s.Color) {
	grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	wide := ui.AnimateTo(func() float32 { return float32(frac()) }, ui.Smooth)
	ui.Box().BaseStyle(s.Height(6), rest).Style(s.Radius(999), s.Background(s.Palette.Border), s.Overflow(s.Clip)).
		Role(ui.RoleProgress).Label(label).Range(0, 1, frac).Children(func() {
		ui.Box().Style(snappy, s.Position(s.Absolute), s.InsetStart(0), s.Top(0), s.Bottom(0), s.Radius(999), s.Background(ink),
			s.Width(func() s.Length { return s.Percent(100 * grow.Get() * wide.Get()) }))
	})
}

// young tells what arrived just now from what scrolled in.
type young[K comparable] struct {
	c  *ui.Context
	at map[K]time.Time
}

// newcomers notes when each of f's items came.
func newcomers[T any, K comparable](f feed[T, K]) *young[K] {
	y := &young[K]{c: ui.Current()}
	ui.WatchFunc(f.places, func(now, _ map[K]int) { y.see(now) }, nil)
	y.see(ui.Untrack(f.places))
	return y
}

func (y *young[K]) see(places map[K]int) {
	now, next := y.c.Now(), make(map[K]time.Time, len(places))
	for k := range places {
		if at, ok := y.at[k]; ok {
			next[k] = at
		} else {
			next[k] = now
		}
	}
	y.at = next
}

// arrive eases in a row while its item is new.
func (y *young[K]) arrive(k K, row ui.Element, from kit.From) ui.Element {
	if at, ok := y.at[k]; ok && y.c.Now().Sub(at) > 200*time.Millisecond {
		return row
	}
	return kit.Arrive(row, from, 0)
}

// def fills an empty copy field.
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// valid reports whether i indexes n items.
func valid(i, n int) bool { return i >= 0 && i < n }

func finite(v float32) bool { return finite64(float64(v)) }

func finite64(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// str reads a followed text; nil if it is nil.
func str[V ui.StringValue](text V) func() string {
	if kit.IsNil(text) {
		return nil
	}
	switch x := any(text).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	plain := reflect.ValueOf(text).String()
	return func() string { return plain }
}

// mirror is a private signal following read.
func mirror[T comparable](read func() T) *ui.Signal[T] {
	own := ui.NewSignal(ui.Untrack(read))
	ui.Watch(read, func(v, _ T) { own.Set(v) })
	return own
}

// letters names column i: A, B, … AA.
func letters(i int) string {
	text := ""
	for i++; i > 0; i = (i - 1) / 26 {
		text = string(rune('A'+(i-1)%26)) + text
	}
	return text
}

// move puts rows before row to.
func move[T any](items []T, rows []int, to int) []T {
	picked, left, k := []T{}, []T{}, to
	for i, it := range items {
		if slices.Contains(rows, i) {
			picked = append(picked, it)
			if i < to {
				k--
			}
		} else {
			left = append(left, it)
		}
	}
	return slices.Concat(left[:k], picked, left[k:])
}
