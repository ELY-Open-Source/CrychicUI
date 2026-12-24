package social

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MentionsOptions word the editor and the empty suggestion list.
type MentionsOptions struct{ Placeholder, Empty string }

// mention is the text around an @ word.
type mention struct {
	head, query, tail string
	open              bool
}

// mentionAt reads up to the caret; -1 is the end.
func mentionAt(text string, caret int) mention {
	runes := []rune(text)
	if caret < 0 || caret > len(runes) {
		caret = len(runes)
	}
	before, after := string(runes[:caret]), string(runes[caret:])
	at := strings.LastIndex(before, "@")
	if at < 0 || strings.ContainsAny(before[at+1:], " \t\n") {
		return mention{}
	}
	return mention{before[:at], before[at+1:], after, true}
}

func bareHandle(u User) string { return strings.TrimPrefix(u.Handle, "@") }

// Mentions suggests people after @ while typing; cue Select.
func Mentions(text *ui.Signal[string], users []User, selected *ui.Signal[string], o MentionsOptions) ui.Element {
	if text == nil || len(users) == 0 || selected == nil {
		panic("social: Mentions needs text, users, and selection")
	}
	for _, user := range users {
		validUser("Mentions", user)
		if bareHandle(user) == "" {
			panic(fmt.Sprintf("social: Mentions user %q needs a handle", user.Name))
		}
	}
	unique("Mentions", column(users, userID))
	def(&o.Placeholder, "Write with @mentions")
	def(&o.Empty, "No one matches")
	// The caret outlives focus, which a suggestion click takes.
	c, caret := ui.Current(), ui.NewSignal(-1)
	now := ui.NewMemo(func() mention { return mentionAt(text.Get(), caret.Get()) })
	matches := indexed(func() []User {
		var found []User
		for _, user := range users {
			if strings.HasPrefix(strings.ToLower(bareHandle(user)), strings.ToLower(now.Get().query)) {
				found = append(found, user)
			}
		}
		return found
	}, userID)
	root := ui.Column().BaseStyle(s.Gap(6)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		var in *ui.TextAreaElement
		moved := func() {
			if ui.Untrack(in.Focused) {
				_, end := in.TextSelection()
				caret.Set(end)
			}
		}
		box := ui.Column().BaseStyle(s.Padding(10, 12)).Style(filled, field, s.Radius(kit.Radius(1)))
		// The caret moves once the area took the input.
		box.ObserveInput(func(ui.InputEvent) { c.Post(moved) })
		box.Children(func() {
			in = ui.TextAreaBase(text).Placeholder(o.Placeholder).Lines(2, 4)
			in.Label(o.Placeholder).Style(filled, size(0.9)).OnChange(func() {
				moved()
				root.SetChanged()
			})
		})
		ui.Show(func() bool { return now.Get().open }, func() {
			panel := ui.Column().BaseStyle(s.Padding(4)).Style(filled, edge, s.Radius(kit.Radius(1)), s.Background(s.Palette.Background),
				s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: s.Palette.Text.Alpha(0.12)}))
			kit.Arrive(panel, kit.From{Y: -spaces(1), Fade: 1}, 0).Children(func() {
				arrive := kit.Stagger()
				each(matches, func(id string, at func() spot[User]) {
					b := suggestion(at, func() string { return now.Get().query })
					kit.OnClick(arrive(b), sound.Select, func() {
						was, m := text.Peek(), now.Peek()
						head := m.head + "@" + bareHandle(ui.Untrack(at).item) + " "
						end := utf8.RuneCountInString(head)
						text.Set(head + strings.TrimLeft(m.tail, " "))
						caret.Set(end)
						changed := text.Peek() != was || selected.Peek() != id
						selected.Set(id)
						in.Focus()
						c.Post(func() { in.SetTextSelection(end, end) })
						kit.Log("Mentions", "selected")
						if changed {
							root.SetChanged()
						}
					})
				})
				ui.Show(func() bool { return len(matches.Get().ids) == 0 }, func() {
					ui.Box().BaseStyle(across, s.Gap(8), s.Padding(8)).Style(muted).Children(func() {
						glyph("at-sign", 14)
						ui.Text(o.Empty).Style(size(0.8), kept)
					})
				})
			})
		})
	})
}

// suggestion is one person, query marked in the handle.
func suggestion(at func() spot[User], query func() string) ui.Element {
	b := ui.ButtonBase().BaseStyle(across, s.Gap(10), s.Padding(6, 8)).Label(handleOf(at))
	return kit.Press(b.Style(filled, lit, s.Radius(kit.Radius(1)))).Children(func() {
		avatar(func() User { return at().item }, 8)
		ui.Column().Style(flexible).Children(func() {
			line(nameOf(at), 0.85, bold)
			ui.Spans(func() []ui.Span {
				handle := bareHandle(at().item)
				lo, hi := kit.IndexFold(handle, query())
				return kit.Marked("@"+handle, lo+1, hi+1)
			}).Style(size(0.75), muted, fullLine)
		})
	})
}
