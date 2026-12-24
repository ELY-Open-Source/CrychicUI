package shop

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Question is one customer question and its answer, if any.
type Question struct {
	ID, Text, Answer string
}

// QandAOptions word the list; Q and A mark each pair.
type QandAOptions struct{ Placeholder, Ask, Empty, None, Q, A string }

var (
	markLetter = s.Of(s.Width(20), s.Padding(2, 0))
	pairBase   = s.Of(topRow, s.Gap(8))
)

// QandA lists answered questions and asks new ones; cue Send.
func QandA(questions *ui.Signal[[]Question], draft *ui.Signal[string], o QandAOptions) ui.Element {
	if questions == nil || draft == nil {
		panic("shop: QandA needs questions and a draft")
	}
	def(&o.Placeholder, "Ask a question")
	def(&o.Ask, "Ask")
	def(&o.Empty, "No answers yet")
	def(&o.None, "No questions yet. Be the first to ask.")
	def(&o.Q, "Q")
	def(&o.A, "A")
	list := listed(questions.Get, func(q Question) string { return q.ID }, "shop: QandA", func(all []Question) {
		for _, q := range all {
			if strings.TrimSpace(q.Text) == "" {
				panic("shop: QandA questions need text")
			}
		}
	})
	root := ui.Column().BaseStyle(s.Gap(12)).Style(filled).Role(ui.RoleGroup)
	send := func() {
		text := strings.TrimSpace(draft.Peek())
		if text == "" {
			return
		}
		questions.Set(append(slices.Clone(questions.Peek()), Question{ID: freshID(list), Text: text}))
		draft.Set("")
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log("QandA", "asked", "runes", utf8.RuneCountInString(text))
	}
	return root.Children(func() {
		ui.Column().Style(filled).Children(func() {
			ui.Show(list.none, func() {
				ui.Row().BaseStyle(row, s.Gap(8), s.Padding(12, 0)).Style(filled, muted).Children(func() {
					glyph("message-square-text", 16)
					ui.Text(o.None).Style(size(0.85), rest)
				})
			})
			stagger := kit.Stagger()
			list.each(func(id string, q func() Question) {
				line := ui.Column().BaseStyle(s.Gap(6), s.Padding(10, 0)).Style(filled, below, lastEdge(list.last(id)))
				stagger(line).Children(func() { questionPair(q, o) })
			})
		})
		ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
			in := ui.TextInput(draft).Placeholder(o.Placeholder).OnSubmit(send).OnChange(func() { root.SetChanged() }).
				Label(o.Placeholder).Style(s.Grow(1))
			ask := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Padding(6, 12)).Label(o.Ask).Style(kept, round(), solid).
				Disabled(func() bool { return strings.TrimSpace(draft.Get()) == "" }))
			ask.OnClick(func() {
				// Ask turns off under its focus once sent.
				if ask.Focused() {
					in.Focus()
				}
				send()
			}).Children(func() {
				ui.Row().BaseStyle(row, s.Gap(6)).Children(func() {
					glyph("send-horizontal", 14)
					ui.Text(o.Ask).Style(bold, kept)
				})
			})
		})
	})
}

// freshID names a new question as no other is named.
func freshID(list rows[Question]) string {
	for n := len(list.all.Peek()) + 1; ; n++ {
		if id := fmt.Sprintf("asked-%d", n); list.at(id) < 0 {
			return id
		}
	}
}

// lastEdge clears the edge under the last row.
func lastEdge(last func() bool) s.Attr { return s.When(last, s.BorderColor(s.Palette.Border.Alpha(0))) }

func questionPair(q func() Question, o QandAOptions) {
	mark := func(letter string, ink s.Color) {
		ui.Text(letter).BaseStyle(markLetter).Style(size(0.7), bold, kept, s.TextColor(ink), s.TextAlign(s.Center),
			s.Radius(kit.Space(1)), s.Background(ink.Alpha(0.12)))
	}
	ui.Row().BaseStyle(pairBase).Style(filled).Children(func() {
		mark(o.Q, s.Palette.Accent)
		ui.Text(func() string { return q().Text }).Style(bold, size(0.9), rest)
	})
	ui.Row().BaseStyle(pairBase).Style(filled).Children(func() {
		mark(o.A, s.Palette.TextMuted)
		ui.Show(func() bool { return q().Answer == "" }, func() { kit.Muted(o.Empty).Style(size(0.85), rest) }, func() {
			ui.Text(func() string { return q().Answer }).Style(size(0.85), s.LineHeight(1.5), rest)
		})
	})
}
