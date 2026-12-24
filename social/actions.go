package social

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// spaces is n units of the theme's spacing now.
func spaces(n float32) float32 { return ui.Untrack(kit.Space(n)) }

// hue follows on with one of two colors.
func hue(on func() bool, yes, no s.Color) func() s.Color {
	return func() s.Color {
		if on() {
			return yes
		}
		return no
	}
}

// warm is ink once on, else muted ink.
func warm(on func() bool, ink s.Color) func() s.Color {
	c := ui.Current()
	return func() s.Color {
		if on() {
			return ink
		}
		t := c.Theme()
		return t.Resolve(t.TextMuted).Mix(t.Resolve(ink), 0.7)
	}
}

// over is a hover look that follows signals.
func over(look func() s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr { return s.Hover(look()) })
}

// tinted takes the look of ink, hovered or on.
func tinted(on func() bool, ink s.Color, alpha float32) s.Attr {
	fill, near := s.Background(ink.Alpha(alpha)), warm(on, ink)
	return s.Of(s.Background(s.Palette.Background), muted, s.When(on, fill, s.TextColor(ink)), over(func() s.Attr { return s.Of(fill, s.TextColor(near())) }))
}

// is tells whether v holds want.
func is[T comparable](v *ui.Signal[T], want T) func() bool {
	return func() bool { return v.Get() == want }
}

// known panics with bad while chosen names none of l.
func known[T any](l *ui.Memo[list[T]], chosen *ui.Signal[string], bad string) {
	ui.Effect(func() {
		if id := chosen.Get(); id != "" {
			if _, ok := l.Get().at[id]; !ok {
				panic(bad)
			}
		}
	})
}

// ballot panics with bad on an impossible vote.
func ballot(vote *ui.Signal[int], bad string) {
	if vote == nil {
		panic(bad)
	}
	ui.Effect(func() {
		if v := vote.Get(); v < -1 || v > 1 {
			panic(bad)
		}
	})
}

// toggles is the pill turning entries of a map.
type toggles struct {
	component, event, mark string
	on, off, label         string
	cue                    sound.Cue
}

// add shows the pill of the user at.
func (g toggles) add(root ui.Element, m *ui.Signal[map[string]bool], id string, at func() spot[User]) {
	on := func() bool { return m.Get()[id] }
	text := pick(on, g.on, g.off)
	label := func() string { return fmt.Sprintf(g.label, text(), at().item.Name) }
	kit.OnClick(follow(label, text, g.mark, on), g.cue, func() {
		now := flip(m, id)
		kit.Log(g.component, g.event, "index", ui.Untrack(at).index, "on", now)
		root.SetChanged()
	})
}

// line is one line of text about a user.
func line(text func() string, n float32, looks ...s.Attr) {
	ui.Text(text).Style(size(n), fullLine).Style(looks...)
}

func nameOf(at func() spot[User]) func() string   { return func() string { return at().item.Name } }
func handleOf(at func() spot[User]) func() string { return func() string { return at().item.Handle } }
