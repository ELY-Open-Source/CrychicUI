package devtools

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ErrorGroup is one grouped error; Trend is recent counts.
type ErrorGroup struct {
	ID, Type, Message, Last string
	Count, Users            int64
	Trend                   []float64
	Resolved                bool
}

func (g ErrorGroup) ink() s.Color {
	if g.Resolved {
		return s.Palette.Success
	}
	return s.Palette.Danger
}

// ErrorsOptions word the panel; Label takes type and message.
type ErrorsOptions struct{ Title, Label, Event, Events, User, Users, Resolved, Empty string }

// Errors lists grouped errors with counts; cue Select.
func Errors[V ui.ListValue[ErrorGroup]](groups V, selected *ui.Signal[string], o ErrorsOptions) ui.Element {
	def(&o.Title, "Errors")
	if selected == nil {
		panic(fmt.Sprintf("devtools: Errors %q needs a selection", o.Title))
	}
	read, id := listed[ErrorGroup](groups), func(g ErrorGroup) string { return g.ID }
	total := func(all []ErrorGroup) (n int64) {
		for _, g := range all {
			n += g.Count
		}
		return n
	}
	now := checked(func() []ErrorGroup {
		all := read()
		var sum int64
		for _, g := range all {
			if g.Type == "" || g.Count < 1 || g.Users < 0 {
				panic(fmt.Sprintf("devtools: Errors %q needs a type, a count of at least 1 and users of at least 0", g.ID))
			}
			if len(g.Trend) > 0 {
				if lo, _ := bounds("Errors "+g.ID, g.Trend); lo < 0 {
					panic(fmt.Sprintf("devtools: Errors %q trend has a negative count", g.ID))
				}
			}
			if g.Count > math.MaxInt64-sum {
				panic(fmt.Sprintf("devtools: Errors %q total count overflows", o.Title))
			}
			sum += g.Count
		}
		unique("Errors", column(all, id))
		return all
	})
	def(&o.Label, "%s: %s")
	def(&o.Event, "%s event")
	def(&o.Events, "%s events")
	def(&o.User, "%s user")
	def(&o.Users, "%s users")
	def(&o.Resolved, "Resolved")
	def(&o.Empty, "No errors")
	number := numbers()
	plural := func(n int64, one, many string) string {
		if n == 1 {
			return fmt.Sprintf(one, number(n))
		}
		return fmt.Sprintf(many, number(n))
	}
	root := card(ui.RoleList)
	return root.Children(func() {
		kit.CardHead("bug", o.Title, func() {
			kit.Chip(func() string { return plural(total(now.Get()), o.Event, o.Events) }, s.Palette.Danger)
		})
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			ui.Show(func() bool { return len(now.Get()) == 0 }, func() { empty("shield-check", o.Empty) })
			arrive := kit.Stagger()
			rows(now.Get, id, func(k string, g func() ErrorGroup) {
				b := pickRow(root, "Errors", k, selected, place(now.Get, id, k)).BaseStyle(rowBase).
					Label(func() string { return fmt.Sprintf(o.Label, g().Type, g().Message) })
				arrive(b).Children(func() {
					tile(func() string {
						if g().Resolved {
							return "circle-check"
						}
						return "bug"
					}, func() s.Color { return g().ink() }, 8)
					errorWords(g, func() string { return plural(g().Users, o.User, o.Users) })
					errorCount(g, func() string { return number(g().Count) }, o)
				})
			})
		})
	})
}

// errorWords is an error's type, message, users and time.
func errorWords(g func() ErrorGroup, users func() string) {
	ui.Column().BaseStyle(wordBase).Style(flexible).Children(func() {
		ui.Text(func() string { return g().Type }).Style(mono, rem(0.78), bold, fullLine, s.TextColor(func() s.Color { return g().ink() }))
		message := func() string { return g().Message }
		given(message, func() { ui.Text(message).Style(rem(0.75), fullLine) })
		ui.Box().BaseStyle(metaBase).Style(filled).Children(func() {
			kit.Muted(users).Style(rem(0.68), kept)
			last := func() string { return g().Last }
			given(last, func() {
				dot()
				kit.Muted(last).Style(rem(0.68), thin)
			})
		})
	})
}

// errorCount is the count, or Resolved, over the trend.
func errorCount(g func() ErrorGroup, count func() string, o ErrorsOptions) {
	ui.Column().BaseStyle(s.Width(80), s.Gap(4), s.Align(s.End)).Style(kept).Children(func() {
		ui.Show(func() bool { return g().Resolved }, func() {
			kit.Chip(o.Resolved, s.Palette.Success)
		}, func() {
			kit.Numeric(count).BaseStyle(s.MaxWidth(80)).Style(rem(0.9), bold, kept, s.SingleLine(true))
		})
		ui.Show(func() bool { return len(g().Trend) > 1 }, func() {
			box := ui.Box().BaseStyle(s.Height(20)).Style(filled).Role(ui.RoleImage).Label(func() string { return g().Type })
			draw := drawIn(600 * time.Millisecond)
			paints(box, 0, func() { g(); draw.Get() }, func(p *ui.Painter, r ui.Rect) {
				v := ui.Untrack(g)
				if len(v.Trend) > 1 {
					lo, hi := bounds("trend", v.Trend)
					p.StrokePath(spark(r, v.Trend, lo, hi).Trim(0, draw.Peek()), r.H*0.075, v.ink())
				}
			})
		})
	})
}
