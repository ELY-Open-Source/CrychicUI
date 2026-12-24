package data

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ruleCopy names a rule row's parts.
type ruleCopy struct{ field, op, value, remove string }

func ruleID(r Rule) string { return r.ID }

// rules checks rules use offered fields and operators.
func rules(component, label string, fields, ops []string, rs []Rule) {
	if len(fields) == 0 || len(ops) == 0 {
		panic(fmt.Sprintf("data: %s %q needs fields and operators", component, label))
	}
	unique(component, label, fields, same)
	unique(component, label, ops, same)
	for _, r := range rs {
		if !slices.Contains(fields, r.Field) || !slices.Contains(ops, r.Op) {
			panic(fmt.Sprintf("data: %s %q rules need an offered field and operator", component, label))
		}
	}
}

// ruleRow edits one rule through edit.
func ruleRow(fields, ops []string, now func() Rule, place func() int, say ruleCopy, edit func(func(*Rule)), remove func()) {
	name := func(format string) func() string {
		return func() string { return fmt.Sprintf(format, place()+1) }
	}
	field := mirror(func() string { return now().Field })
	op := mirror(func() string { return now().Op })
	value := mirror(func() string { return now().Value })
	ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
		choice.Dropdown(ui.Untrack(name(say.field)), fields, field).Label(name(say.field)).
			OnChange(func() { edit(func(r *Rule) { r.Field = field.Peek() }) })
		choice.Dropdown(ui.Untrack(name(say.op)), ops, op).Label(name(say.op)).
			OnChange(func() { edit(func(r *Rule) { r.Op = op.Peek() }) })
		ui.TextInput(value).Label(name(say.value)).Style(rest).
			OnChange(func() { edit(func(r *Rule) { r.Value = value.Peek() }) })
		b := square(name(say.remove), 32, func() { glyph("x").Style(muted) })
		kit.OnClick(b.Tooltip(name(say.remove)).Style(lights), sound.Delete, remove)
	})
}

// changed returns rs with the rule of id edited.
func changed(rs []Rule, id string, edit func(*Rule)) []Rule {
	next := slices.Clone(rs)
	if i := slices.IndexFunc(next, func(r Rule) bool { return r.ID == id }); i >= 0 {
		edit(&next[i])
	}
	return next
}

// without returns items but the one of id.
func without[T any](items []T, key func(T) string, id string) []T {
	return slices.DeleteFunc(slices.Clone(items), func(it T) bool { return key(it) == id })
}

// fresh makes IDs that no item has had here.
func fresh() func(taken func(id string) bool) string {
	n := 0
	return func(taken func(id string) bool) string {
		for {
			n++
			if id := fmt.Sprint("new-", n); !taken(id) {
				return id
			}
		}
	}
}

// run is a piece of text, marked or not.
type run struct {
	text string
	hit  bool
}

// marked splits text at the query's words.
func marked(text, query string) []run {
	low := []rune(text)
	for i, r := range low {
		low[i] = unicode.ToLower(r)
	}
	hit := make([]bool, len(low))
	for _, w := range strings.Fields(query) {
		wr := []rune(w)
		for i, r := range wr {
			wr[i] = unicode.ToLower(r)
		}
		for i := 0; i+len(wr) <= len(low); i++ {
			if slices.Equal(low[i:i+len(wr)], wr) {
				for k := i; k < i+len(wr); k++ {
					hit[k] = true
				}
			}
		}
	}
	rs := []rune(text)
	var runs []run
	for i := 0; i < len(rs); {
		j := i
		for j < len(rs) && hit[j] == hit[i] {
			j++
		}
		runs = append(runs, run{string(rs[i:j]), hit[i]})
		i = j
	}
	return runs
}

var markLook = s.Of(s.Background(s.Palette.Warning.Alpha(0.3)), s.FontWeight(600), s.Radius(2))

// highlighted shows text with the query's words marked.
func highlighted(text, query string) ui.Element {
	var spans []ui.Span
	for _, r := range marked(text, query) {
		span := ui.Span{Text: r.text}
		if r.hit {
			span.Style = markLook
		}
		spans = append(spans, span)
	}
	return ui.Spans(spans)
}
