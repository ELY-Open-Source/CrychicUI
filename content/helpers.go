// Package content holds documentation and reading components.
package content

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Page is a link to a doc page.
type Page struct{ ID, Title string }

func pageID(p Page) string    { return p.ID }
func pageTitle(p Page) string { return p.Title }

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

func blank(s string) bool { return strings.TrimSpace(s) == "" }

func same(id string) string { return id }

// str reads text; a nil one is blank.
func str[V ui.StringValue](v V) func() string {
	if kit.IsNil(v) {
		return func() string { return "" }
	}
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	text := reflect.ValueOf(v).String()
	return func() string { return text }
}

// whole reads v as int; -1 if it is none.
func whole[V ui.FloatValue](v V) func() int {
	if kit.IsNil(v) {
		return func() int { return -1 }
	}
	floor := func(f float64) int {
		if f = math.Floor(f); !(math.Abs(f) <= 1<<53) {
			return -1
		}
		return int(f)
	}
	switch x := any(v).(type) {
	case func() float64:
		return func() int { return floor(x()) }
	case ui.Reader[float64]:
		return func() int { return floor(x.Get()) }
	}
	r := reflect.ValueOf(v)
	if r.CanInt() {
		return func() int { return int(r.Int()) }
	}
	return func() int { return floor(r.Float()) }
}

func column[T any](list []T, of func(T) string) []string {
	out := make([]string, len(list))
	for i, it := range list {
		out[i] = of(it)
	}
	return out
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if blank(s) || seen[s] {
			panic(fmt.Sprintf("content: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// distinct checks the names, then the IDs, of a list.
func distinct[T any](component string, list []T, name, id func(T) string) {
	unique(component, column(list, name))
	unique(component, column(list, id))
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

// at follows the item of id, its last once gone.
func (r rows[T]) at(id string) func() T {
	var last T
	return func() T {
		if i := r.index(id); i >= 0 {
			last = r.all.Get()[i]
		}
		return last
	}
}

// each keeps a row per ID; item follows the list.
func (r rows[T]) each(row func(id string, item func() T)) {
	ui.For(func() []string { return column(r.all.Get(), r.id) }, same, func(id string) { row(id, r.at(id)) })
}

// glyph is a Lucide icon size DIP square.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(s.Size(size), kept)
}

// glyphOf is a glyph that follows its name.
func glyphOf(name func() string, size float32) ui.Element {
	return ui.Icon(func() *ui.SVG { return icon.Must(name()) }).Style(s.Size(size), kept)
}

// avatar is a photo or initials circle units wide.
func avatar(name string, photo *ui.Bitmap, units float32) ui.Element {
	return display.Avatar(name, func() *ui.Bitmap { return photo }).
		Style(s.Size(kit.Space(units)), rem(units*0.08), kept, s.AlignSelf(s.Center))
}

// token is a run of one kind, or none.
type token struct {
	text  string
	kind  editor.TokenKind
	plain bool
}

// tokenize cuts lines into tokens, tabs as spaces.
func tokenize(lang string, lines []string) [][]token {
	out := make([][]token, len(lines))
	l := editor.LanguageNamed(lang)
	state := uint64(0)
	for i, text := range lines {
		if l == nil || l.Tokenizer == nil {
			out[i] = []token{{text: untab(text), plain: true}}
			continue
		}
		var toks []editor.Token
		toks, state = l.Tokenizer.Tokenize(text, state, nil)
		at := 0
		for _, tk := range toks {
			if tk.End > len(text) || tk.End <= at {
				continue
			}
			out[i] = append(out[i], token{text: untab(text[at:tk.End]), kind: tk.Kind})
			at = tk.End
		}
		if at < len(text) {
			out[i] = append(out[i], token{text: untab(text[at:]), plain: true})
		}
	}
	return out
}

// codeLine shows tokens in the window theme's colors.
func codeLine(toks []token) ui.Element {
	c := ui.Current()
	return ui.Spans(func() []ui.Span {
		th := editor.DefaultTheme(c.Theme())
		out := make([]ui.Span, len(toks))
		for i, k := range toks {
			ink := th.Tokens[k.kind].Color
			if k.plain || ink.A == 0 {
				ink = th.Text
			}
			out[i] = ui.Span{Text: k.text, Style: s.TextColor(ink)}
		}
		return out
	})
}

func untab(s string) string { return strings.ReplaceAll(s, "\t", "    ") }

// arc runs clockwise from a0 to a1 degrees.
func arc(cx, cy, r, a0, a1 float32) *ui.Path {
	var p ui.Path
	n := max(2, int(math.Abs(float64(a1-a0))/4))
	for i := 0; i <= n; i++ {
		a := float64(a0+(a1-a0)*float32(i)/float32(n)) * math.Pi / 180
		x, y := cx+r*float32(math.Sin(a)), cy-r*float32(math.Cos(a))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return &p
}

// ring is a circle path starting at the top, clockwise.
func ring(cx, cy, r float32) *ui.Path {
	return arc(cx, cy, r, 0, 360).Close()
}
