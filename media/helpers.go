// Package media holds image, audio and player components.
package media

import (
	"fmt"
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

var (
	// BaseStyle replaces a base's own row, so it is restated.
	line   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	center = s.Of(line, s.Justify(s.Center), s.NoShrink(true))

	wide     = s.Width(s.Fill)
	fill     = s.Of(wide, s.Height(s.Fill))
	clip     = s.Overflow(s.Clip)
	pill     = s.Radius(999)
	bold     = s.FontWeight(s.Bold)
	single   = s.SingleLine(true)
	quiet    = s.TextColor(s.Palette.TextMuted)
	small    = s.Of(s.Size(16, 16), s.NoShrink(true))
	absolute = s.Position(s.Absolute)
	edged    = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	sunk     = s.Background(s.Palette.Surface)
	share    = s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0))

	// layers stacks children in one cell that fills the box.
	layers = s.Of(s.Columns(s.Tracks(s.Fr(1))), s.Rows(s.Tracks(s.Fr(1))))
	cell   = s.Of(s.ColumnStart(1), s.RowStart(1))

	// An element keeps one Animate.
	snappy = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	bouncy = ui.Animate(&ui.Transition{Animation: ui.Bouncy})
	smooth = ui.Animate(&ui.Transition{Animation: ui.Smooth})
	fading = s.Of(ui.Animate(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: 200 * time.Millisecond}}),
		s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))

	hoverable = s.Hover(s.Background(s.Palette.SurfaceHover))
	plate     = s.Of(s.Background(s.Palette.Background.Alpha(0.75)), s.Hover(s.Background(s.Palette.Background)))
	unusable  = s.Of(s.Opacity(0.5), s.Pressed(s.Scale(1)))
)

// Photo is one picture of a list.
type Photo struct {
	ID    string
	Image *ui.Bitmap
}

func photoID(p Photo) string { return p.ID }

// def fills an empty string with its default.
func def(v *string, d string) {
	if *v == "" {
		*v = d
	}
}

func unit(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

func abs(v float32) float32 { return max(v, -v) }

// clock writes d as m:ss, or h:mm:ss past an hour.
func clock(d time.Duration) string {
	n := int64(d / time.Second)
	if n >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", n/3600, n/60%60, n%60)
	}
	return fmt.Sprintf("%d:%02d", n/60, n%60)
}

// given panics on a nil func, signal or memo.
func given(component, label, what string, v any) {
	if kit.IsNil(v) {
		panic(fmt.Sprintf("media: %s %q requires non-nil %s", component, label, what))
	}
}

// flag reads any bool value.
func flag[V ui.BoolValue](component, label string, v V) func() bool {
	given(component, label, "playing", v)
	switch x := any(v).(type) {
	case func() bool:
		return x
	case ui.Reader[bool]:
		return x.Get
	}
	return reflect.ValueOf(v).Bool
}

// number reads any number value.
func number[V ui.FloatValue](component, label, what string, v V) func() float64 {
	given(component, label, what, v)
	switch x := any(v).(type) {
	case func() float64:
		return x
	case ui.Reader[float64]:
		return x.Get
	}
	r := reflect.ValueOf(v)
	if r.CanInt() {
		return func() float64 { return float64(r.Int()) }
	}
	return r.Float
}

// checked is read, panicking with text while ok refuses it.
func checked[T comparable](read func() T, ok func(T) bool, text string) *ui.Memo[T] {
	m := ui.NewMemo(func() T {
		v := read()
		if !ok(v) {
			panic(text)
		}
		return v
	})
	ui.Untrack(m.Get)
	return m
}

// needs panics with text now or once ok fails.
func needs(ok func() bool, text string) {
	check := func() {
		if !ok() {
			panic(text)
		}
	}
	ui.Untrack(func() bool { check(); return true })
	ui.Effect(check)
}

// listed is a list checked now and on each change.
func listed[T any](component, label string, read func() []T, id func(T) string, check func([]T)) func() []T {
	m := ui.NewMemoFunc(func() []T {
		now := read()
		check(now)
		for _, it := range now {
			if id(it) == "" {
				panic(fmt.Sprintf("media: %s %q requires non-empty item ID", component, label))
			}
		}
		kit.Unique(now, id, fmt.Sprintf("media: %s %q", component, label))
		return now
	}, nil)
	ui.Untrack(m.Get)
	return m.Get
}

// pictures panics on a missing label, list or image.
func pictures[V ui.ListValue[Photo]](component, label string, images V) func() []Photo {
	read := kit.List[Photo](images)
	if label == "" || read == nil || len(ui.Untrack(read)) == 0 {
		panic(fmt.Sprintf("media: %s %q needs a label and images", component, label))
	}
	return listed(component, label, read, photoID, func(now []Photo) {
		for _, p := range now {
			picture(component, label, p.Image)
		}
	})
}

// picture panics on a missing label or image.
func picture(component, label string, image *ui.Bitmap) {
	if label == "" {
		panic(fmt.Sprintf("media: %s %q needs a label and images", component, label))
	}
	if image == nil {
		panic(fmt.Sprintf("media: %s %q images must not be nil", component, label))
	}
}

// place is the index of the item keyed k.
func place[T any, K comparable](items []T, key func(T) K, k K) int {
	return slices.IndexFunc(items, func(it T) bool { return key(it) == k })
}

// chosen follows the chosen index; -1 needs none and "".
func chosen[T any](component, label string, items func() []T, key func(T) string, at *ui.Signal[string], none bool) func() int {
	return picked(component, label, items, key, at, func(k string) bool { return none && k == "" }, none)
}

// picked follows the index of the item keyed at.
func picked[T any, K comparable](component, label string, items func() []T, key func(T) K, at *ui.Signal[K], empty func(K) bool, none bool) func() int {
	text := func() string {
		lo := 0
		if none {
			lo = -1
		}
		return fmt.Sprintf("media: %s %q needs a choice from %d to %d", component, label, lo, len(items())-1)
	}
	if at == nil {
		panic(ui.Untrack(text))
	}
	m := ui.NewMemo(func() int {
		all, k := items(), at.Get()
		i := place(all, key, k)
		if i < 0 && len(all) > 0 && !empty(k) {
			panic(text())
		}
		return i
	})
	ui.Untrack(m.Get)
	ui.Effect(func() { m.Get() })
	return m.Get
}

// slides checks a slide list and its choice.
func slides[T any, K comparable](component, label string, items []T, key func(T) K, at *ui.Signal[K]) func() int {
	kit.Unique(items, key, fmt.Sprintf("media: %s %q", component, label))
	return picked(component, label, func() []T { return items }, key, at, func(K) bool { return false }, false)
}

// size panics on a bad size; zero follows spacing.
func size(component, label string, v, units float32) func() float32 {
	if v < 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		panic(fmt.Sprintf("media: %s %q sizes must be finite and not negative", component, label))
	}
	if v == 0 {
		return kit.Space(units)
	}
	return func() float32 { return v }
}

// times scales a followed size.
func times(v func() float32, k float32) func() float32 {
	return func() float32 { return v() * k }
}

// tracked panics on a track without a title or length.
func tracked(component string, k Track) {
	if k.Title == "" || k.Length <= 0 {
		panic(fmt.Sprintf("media: %s tracks need a title and a length", component))
	}
}

// group is a named container.
func group(e ui.Element, label string) ui.Element { return e.Role(ui.RoleGroup).Label(label) }

// columns is a named grid of n equal columns.
func columns(label string, n int) ui.Element {
	return group(ui.Box(), label).BaseStyle(s.Columns(s.Repeat(n, s.Fr(1))), s.Gap(8)).Style(wide)
}

// shot fills its box with an image.
func shot(image *ui.Bitmap) ui.Element { return ui.Image(image).Fit(ui.Cover).Style(fill) }

// cover is a track's art, or a music glyph.
func cover(art *ui.Bitmap, side func() float32) ui.Element {
	return ui.Box().BaseStyle(center).Style(s.Size(side), s.Radius(kit.Radius(1)), clip, sunk).Children(func() {
		if art != nil {
			shot(art)
			return
		}
		glyph("music").Style(quiet)
	})
}

func glyph(name string) ui.Element { return ui.Icon(icon.Must(name)).Style(small) }

// swapping is a glyph that crosses over between names.
func swapping(name func() string) ui.Element {
	return ui.Icon(func() *ui.SVG { return icon.Must(name()) }).ContentTransition(ui.ContentTransition{}).Style(small)
}

// round is an icon button; the caller plays its cue.
func round[N ui.StringValue](name N, side func() float32, icon func() string) ui.Element {
	b := kit.Press(ui.ButtonBase().BaseStyle(center).Label(name).Tooltip(name)).Style(s.Size(side), pill, hoverable)
	return b.Children(func() { swapping(icon) })
}

func fixed(name string) func() string { return func() string { return name } }

// unless tells b is unavailable; its handler refuses.
func unless(b ui.Element, off func() bool) ui.Element {
	// Disabled would drop the focus, and the keys with it.
	return b.AccessDisabled(off).Style(s.When(off, unusable))
}

// mirrored follows the window's direction.
func mirrored() func() bool {
	c := ui.Current()
	return func() bool { return c.Direction() == ui.RightToLeft }
}

// ends gives back and forth glyphs, following the direction.
func ends(rtl func() bool) (back, forth func() string) {
	side := func(flip bool) func() string {
		return func() string {
			if rtl() != flip {
				return "chevron-right"
			}
			return "chevron-left"
		}
	}
	return side(false), side(true)
}

// sideways runs prev and next for the arrow keys.
func sideways(e ui.Element, rtl func() bool, prev, next func()) ui.Element {
	either := func(ltr, flipped func()) func() {
		return func() {
			if rtl() {
				flipped()
			} else {
				ltr()
			}
		}
	}
	return e.OnShortcut(0, ui.KeyLeft, either(prev, next)).OnShortcut(0, ui.KeyRight, either(next, prev))
}

// ink is a light color over shades, in both appearances.
func ink() func() s.Color {
	c := ui.Current()
	return func() s.Color { return bright(c.Theme()) }
}

func bright(t *ui.Theme) s.Color {
	if t.Dark {
		return t.Text
	}
	return t.Background
}

// rounded clips a drawing to the theme's corners.
func rounded(fn func(p *ui.Painter, r ui.Rect)) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) { kit.Inside(p.Theme().Radius, fn)(p, r) }
}

// repaints repaints e as any of the values moves.
func repaints(e ui.Element, values ...*ui.Animated) {
	ui.Effect(func() {
		for _, v := range values {
			v.Get()
		}
		e.Repaint()
	})
}

// percent is a followed share of the parent.
func percent(v func() float32) func() s.Length {
	return func() s.Length { return s.Percent(100 * v()) }
}

// dragged reports the pointer's moves, then the end.
func dragged(e ui.Element, move func(dx, dy float32), end func()) *ui.Signal[bool] {
	held := ui.NewSignal(false)
	var last ui.Point
	e.OnPointer(func(ev ui.PointerEvent) {
		switch {
		case ev.Button != 0:
		case ev.Kind == ui.PointerPress:
			last = ev.Window
			held.Set(true)
		case ev.Kind == ui.PointerMove && held.Peek():
			dx, dy := ev.Window.X-last.X, ev.Window.Y-last.Y
			last = ev.Window
			if dx != 0 || dy != 0 {
				move(dx, dy)
			}
		case (ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel) && held.Peek():
			held.Set(false)
			end()
		}
	})
	return held
}

// released plays Tick after a drag or key move.
func released(slider ui.Element, component string, value *ui.Signal[float64]) *ui.Signal[bool] {
	moved := false
	end := func() {
		if moved {
			moved = false
			sound.Play(sound.Tick)
			kit.Log(component, "changed", "value", value.Peek())
		}
	}
	held := dragged(slider, func(float32, float32) {}, end)
	slider.OnChange(func() {
		moved = true
		if !held.Peek() {
			end()
		}
	})
	return held
}
