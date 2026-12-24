// Package marketing holds landing page components.
package marketing

import (
	"fmt"
	"math"
	"net/mail"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

func always[T any](v T) func() T { return func() T { return v } }

// orZero reads an option; nil is the zero value.
func orZero[T any](read func() T) func() T {
	if read == nil {
		var zero T
		return always(zero)
	}
	return read
}

// str reads any text; nil reads as empty.
func str[V ui.StringValue](v V) func() string {
	if kit.IsNil(v) {
		return always("")
	}
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	return always(reflect.ValueOf(v).String())
}

// num reads any number; nil is NaN, outside every range.
func num[V ui.FloatValue](v V) func() float64 {
	if kit.IsNil(v) {
		return math.NaN
	}
	switch x := any(v).(type) {
	case func() float64:
		return x
	case ui.Reader[float64]:
		return x.Get
	}
	r := reflect.ValueOf(v)
	if r.CanInt() {
		return always(float64(r.Int()))
	}
	return always(r.Float())
}

// need panics when a component's required func is nil.
func need(component, label, what string, fn func()) {
	if fn == nil {
		panic(fmt.Sprintf("marketing: %s %q requires non-nil %s", component, label, what))
	}
}

func blank(s string) bool { return strings.TrimSpace(s) == "" }

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if blank(s) || seen[s] {
			panic(fmt.Sprintf("marketing: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

func column[T any](list []T, of func(T) string) []string {
	out := make([]string, len(list))
	for i, it := range list {
		out[i] = of(it)
	}
	return out
}

// distinct checks the names, then the IDs, of a list.
func distinct[T any](component, label string, list []T, name, id func(T) string) {
	unique(component, column(list, name))
	kit.Unique(list, id, fmt.Sprintf("marketing: %s %q", component, label))
}

// rows is a checked list whose rows go by ID.
type rows[T any] struct {
	all *ui.Memo[[]T]
	id  func(T) string
}

// listed checks the list whenever it changes.
func listed[T any](read func() []T, id func(T) string, check func([]T)) rows[T] {
	return rows[T]{ui.NewMemoFunc(func() []T {
		list := read()
		check(list)
		return list
	}, nil), id}
}

// index finds an ID's place, -1 for none.
func (r rows[T]) index(id string) int {
	return slices.IndexFunc(r.all.Get(), func(it T) bool { return r.id(it) == id })
}

// each keeps a row per ID; item follows the list.
func (r rows[T]) each(row func(id string, item func() T)) {
	same := func(id string) string { return id }
	ui.For(func() []string { return column(r.all.Get(), r.id) }, same, func(id string) {
		var last T // for a row on its way out
		item := ui.NewMemoFunc(func() T {
			if i := r.index(id); i >= 0 {
				last = r.all.Get()[i]
			}
			return last
		}, nil)
		row(id, item.Get)
	})
}

// lines makes a row for each text of a list.
func lines(read func() []string, row func(text func() string)) {
	places := func() []int {
		all := make([]int, len(read()))
		for i := range all {
			all[i] = i
		}
		return all
	}
	ui.For(places, func(i int) int { return i }, func(i int) {
		row(func() string {
			if all := read(); i < len(all) {
				return all[i]
			}
			return ""
		})
	})
}

// formatter returns what writes numbers for the current locale.
func formatter() func(v any, digits int) string {
	c := ui.Current()
	return func(v any, digits int) string {
		o := i18n.NumberOptions{Integer: true}
		if digits > 0 {
			o = i18n.NumberOptions{MinFractionDigits: digits, MaxFractionDigits: digits}
		}
		return i18n.FormatNumber(c.Region().Get().FormatLocale(c.Locale()), v, o)
	}
}

// pricer shows whole amounts bare and others with cents.
func pricer() func(v float64) string {
	format := formatter()
	return func(v float64) string {
		if v == math.Trunc(v) {
			return format(v, 0)
		}
		return format(v, 2)
	}
}

// glyph is a Lucide icon size DIP square.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(s.Size(size), kept)
}

func glyphOf(name func() string, size float32) ui.Element {
	return ui.Icon(func() *ui.SVG { return icon.Must(name()) }).Style(s.Size(size), kept)
}

// avatar is a photo or initials circle units wide.
func avatar(name func() string, photo func() *ui.Bitmap, units float32) ui.Element {
	return display.Avatar(name, photo).
		Style(s.Size(kit.Space(units)), rem(units*0.08), kept, s.AlignSelf(s.Center))
}

// cover fills its box with what read gives.
func cover(read func() *ui.Bitmap) ui.Element {
	return ui.Image(func() ui.ImageSource {
		if b := read(); b != nil {
			return b
		}
		return nil
	}).Fit(ui.Cover).Style(s.Size(s.Fill))
}

// action is a pill button; room caps its label.
func action(label, mark string, solid bool, room float32) ui.Element {
	look := quietLook
	if solid {
		look = s.Of(washed(s.Palette.Accent, s.Palette.Text, 0.12), s.TextColor(s.Palette.AccentText))
	}
	b := kit.Press(ui.ButtonBase().BaseStyle(actionBase).Style(kept, pill, look).Label(label).Group())
	return b.Children(func() {
		say(label, 0.84, bold, line).BaseStyle(s.MaxWidth(4 * room))
		if mark != "" {
			glyph(mark, 16).Style(nudged)
		}
	})
}

// arrow is a round outlined icon button.
func arrow(label, mark string) ui.Element {
	b := kit.Press(ui.ButtonBase().BaseStyle(arrowBase).Style(kept, pill, quietLook).Label(label))
	return b.Children(func() { glyph(mark, 16) })
}

func validEmail(s string) bool {
	_, err := mail.ParseAddress(s)
	return err == nil
}

// emailField is a bordered email input beside its button.
func emailField(label string, email *ui.Signal[string], edited, submit func()) ui.Element {
	return field(label, "mail", email, edited, submit, flexible, s.Basis(kit.Space(40)))
}

// field frames an input with a mark and returns it.
func field(label, mark string, value *ui.Signal[string], edited, submit func(), look ...s.Attr) (in ui.Element) {
	ui.Box().BaseStyle(fieldBase).Style(fieldLook, pill, s.Of(look...)).Children(func() {
		glyph(mark, 16).Style(muted)
		in = ui.TextInputBase(value).OnSubmit(submit).OnChange(edited).Placeholder(label).Label(label).Style(rem(0.86), flexible)
	})
	return in
}

// repaint paints e again as what get reads changes.
func repaint(e ui.Element, get ...func() float32) {
	ui.Effect(func() {
		for _, read := range get {
			read()
		}
		e.Repaint()
	})
}

// star is a filled five-point star inside r.
func star(r ui.Rect) *ui.Path {
	var p ui.Path
	cx, cy := r.X+r.W/2, r.Y+r.H*0.54
	outer, inner := min(r.W, r.H)/2, min(r.W, r.H)/5
	for i := range 10 {
		rad := outer
		if i%2 == 1 {
			rad = inner
		}
		th := float64(i) * math.Pi / 5
		x, y := cx+rad*float32(math.Sin(th)), cy-rad*float32(math.Cos(th))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return p.Close()
}

// rating draws five stars filled to score of 5.
func rating(score func() float64, size float32) ui.Element {
	at := ui.NewMemo(score)
	row := ui.Box().Style(kept, s.Size(size*5.6, s.Px(size)))
	ui.Effect(func() {
		at.Get()
		row.Repaint()
	})
	return row.Draw(func(p *ui.Painter, r ui.Rect) {
		for i := range 5 {
			one := ui.Rect{X: r.X + float32(i)*size*1.15, Y: r.Y, W: size, H: r.H}
			p.FillPath(star(one), s.Palette.TextMuted.Alpha(0.25))
			if fill := float32(max(0, min(1, at.Peek()-float64(i)))); fill > 0 {
				p.Clip(ui.Rect{X: one.X, Y: one.Y, W: one.W * fill, H: one.H}, 0, func() { p.FillPath(star(one), s.Palette.Warning) })
			}
		}
	})
}

// moment is a target time and the clock's last reading.
type moment struct{ until, now time.Time }

// left is whole seconds to go, rounded up.
func (m moment) left() int64 {
	// Unix seconds: Sub saturates past 292 years.
	secs := m.until.Unix() - m.now.Unix()
	if m.until.Nanosecond() > m.now.Nanosecond() {
		secs++
	}
	return max(0, secs)
}

// countdown is whole seconds left; it wakes each second.
func countdown(until func() time.Time) func() int64 {
	c, stop := ui.Current(), func() {}
	now := ui.NewSignal(c.Now())
	at := func() moment { return moment{until(), now.Get()} }
	ui.OnCleanup(func() { stop() })
	ui.Watch(at, func(m, _ moment) {
		stop()
		if clock := c.Now(); clock != m.now {
			now.Set(clock)
			return
		}
		if m.left() == 0 {
			return
		}
		frac := time.Duration((m.until.Nanosecond() - m.now.Nanosecond() + 1e9) % 1e9)
		if frac == 0 {
			frac = time.Second
		}
		stop = c.After(frac+time.Millisecond, func() { now.Set(c.Now()) })
	})
	return ui.NewMemo(func() int64 { return at().left() }).Get
}

// counted picks one or many by n.
func counted(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf(one, n)
	}
	return fmt.Sprintf(many, n)
}

// track is a switch drawing with a sliding knob.
func track(on func() bool) {
	over := mixed(s.Palette.SurfaceHover, s.Palette.Border, 0.6)
	b := ui.Box().BaseStyle(trackBase).Style(kept, pill, snappy, s.Dynamic(func() s.Attr {
		if on() {
			return s.Background(s.Palette.Accent)
		}
		return s.Of(s.Background(s.Palette.SurfaceHover), s.GroupHover(s.Background(over())))
	}))
	x := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		pad := r.H * 0.1
		d := r.H - 2*pad
		p.Fill(ui.Rect{X: r.X + pad + x.Peek()*(r.W-r.H), Y: r.Y + pad, W: d, H: d}, s.Palette.Background, d/2)
	})
	repaint(b, x.Get)
}
