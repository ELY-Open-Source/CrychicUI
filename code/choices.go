package code

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	rowPad    = s.Of(down, s.Padding(5, 8))
	rowFace   = s.Of(across, s.Gap(8))
	listBase  = s.Of(down, s.Padding(4))
	fieldBase = s.Of(across, s.Padding(8))
	emptyBase = s.Of(s.Direction(s.Vertical), s.Align(s.Center), s.Gap(6), s.Padding(16))
	hintMono  = s.Of(mono, fixed)
)

// place is the index of id, or -1.
func place[T any](items []T, key func(T) string, id string) int {
	return slices.IndexFunc(items, func(it T) bool { return key(it) == id })
}

// oneOf panics with bad while chosen names no item.
func oneOf[T any](bad string, items func() []T, key func(T) string, chosen *ui.Signal[string], optional bool) {
	checked(func() {
		id := chosen.Get()
		if now := items(); !(optional && id == "") && place(now, key, id) < 0 {
			panic(bad)
		}
	})
}

// checked runs check now and whenever what it reads changes.
func checked(check func()) {
	ui.Untrack(func() bool { check(); return true })
	ui.Effect(check)
}

// follows reports whether a list can change.
func follows[T any, V ui.ListValue[T]](list V) bool {
	_, fixed := any(list).([]T)
	return !fixed
}

// lookup follows the item with id, keeping a removed one.
func lookup[T any](items func() []T, key func(T) string, id string) func() T {
	var last T
	return func() T {
		now := items()
		if i := place(now, key, id); i >= 0 {
			last = now[i]
		}
		return last
	}
}

// keys lists the items' keys.
func keys[T any](items func() []T, key func(T) string) func() []string {
	return func() []string {
		now := items()
		out := make([]string, len(now))
		for i, it := range now {
			out[i] = key(it)
		}
		return out
	}
}

func same(key string) string { return key }

// option is a full-width row button, tinted while chosen.
func option(label string, chosen *ui.Signal[string], id string, base s.Attr, tint s.Color, onClick func()) (ui.Element, func() bool) {
	on := func() bool { return chosen.Get() == id }
	b := kit.Press(ui.ButtonBase().Label(label).Checked(on)).BaseStyle(base).
		Style(fill, rounded(), s.Hover(hot), s.When(on, s.Background(tint), s.Hover(s.Background(tint))))
	return b.OnClick(onClick), on
}

// choose takes a user's new choice, ignoring the current one.
func choose[T any](root ui.Element, component, event string, chosen *ui.Signal[string], id string, cue sound.Cue, items func() []T, key func(T) string) {
	if chosen.Peek() == id {
		return
	}
	chosen.Set(id)
	root.SetChanged()
	sound.Play(cue)
	kit.Log(component, event, "index", place(ui.Untrack(items), key, id))
}

// nothing is the empty state of a filtered list.
func nothing(glyph, text string) {
	ui.Column().BaseStyle(emptyBase).Style(fill, kit.Enter).Children(func() {
		ui.Icon(svg(glyph)).Style(square(20), muted)
		kit.Muted(text).Style(font(0.85))
	})
}
