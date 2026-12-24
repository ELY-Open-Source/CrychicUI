package project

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

// Comment is one issue comment; When is optional.
type Comment struct {
	ID, Author, Text, When string
}

// CommentsOptions are the comment labels; Author signs new comments.
type CommentsOptions struct{ Title, Placeholder, Send, Author, Empty string }

var (
	fieldLook = s.Of(flexible, eased, s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.FocusWithin(s.BorderColor(s.Palette.Accent)))
	solidLook = s.Of(kept, s.TextColor(s.Palette.AccentText), s.Background(s.Palette.Accent), s.Hover(s.Background(s.Palette.AccentHover)))
)

// Comments shows a thread with composer; cue Send.
func Comments(comments *ui.Signal[[]Comment], draft *ui.Signal[string], o CommentsOptions) ui.Element {
	if comments == nil || draft == nil {
		panic("project: Comments needs comments and draft")
	}
	id := func(comment Comment) string { return comment.ID }
	now := ui.NewMemoFunc(func() []Comment {
		all := comments.Get()
		for i, comment := range all {
			if comment.Author == "" || comment.Text == "" {
				panic(fmt.Sprintf("project: Comments has an invalid comment %d", i))
			}
		}
		kit.Unique(all, id, "project: Comments")
		return all
	}, nil)
	def(&o.Title, "Comments")
	def(&o.Placeholder, "Write a comment")
	def(&o.Send, "Send")
	def(&o.Author, "You")
	def(&o.Empty, "No comments yet")
	root := card()
	post := func(text string) {
		all := comments.Peek()
		fresh := freshID("comment", func(id string) bool {
			return slices.ContainsFunc(all, func(comment Comment) bool { return comment.ID == id })
		})
		comments.Set(append(slices.Clip(all), Comment{ID: fresh, Author: o.Author, Text: text}))
		draft.Set("")
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log("Comments", "sent", "runes", utf8.RuneCountInString(text))
	}
	return root.Children(func() {
		kit.CardHead("messages-square", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(len(now.Get())) }, s.Palette.TextMuted)
		})
		ui.Column().BaseStyle(s.Gap(12), s.Padding(12)).Style(filled).Children(func() {
			ui.Show(func() bool { return len(now.Get()) == 0 }, func() {
				ui.Box().BaseStyle(across, s.Gap(8)).Style(filled, muted).Children(func() {
					glyph("message-square-dashed", 16)
					ui.Text(o.Empty).Style(rem(0.8))
				})
			})
			arrive := kit.Stagger()
			rows(now.Get, id, func(_ string, comment func() Comment) {
				author, when := func() string { return comment().Author }, func() string { return comment().When }
				arrive(ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(10)).Style(filled)).Children(func() {
					face(author, 8, 0.65)
					ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
						ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
							ui.Text(author).Style(rem(0.8), bold, kept)
							ui.Show(func() bool { return when() != "" }, func() { kit.Muted(when).Style(rem(0.7), restLine) })
						})
						ui.Text(func() string { return comment().Text }).BaseStyle(s.Padding(8, 10)).Style(rem(0.8), filled,
							s.Radius(kit.Radius(1)), s.Background(s.Palette.SurfaceHover.Alpha(0.6)))
					})
				})
			})
		})
		ui.Box().BaseStyle(across, s.Gap(8), s.Padding(10, 12)).Style(filled, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			face(func() string { return o.Author }, 7, 0.6)
			var in ui.Element
			ui.Box().BaseStyle(across, s.Padding(4, 10)).Style(fieldLook, s.Radius(999)).Children(func() {
				field := ui.TextInputBase(draft).Placeholder(o.Placeholder)
				field.OnTextKey(func(k ui.TextKey) bool {
					text := strings.TrimSpace(k.Text())
					if k.Key != ui.KeyEnter || text == "" {
						return false
					}
					k.SetText("")
					post(text)
					return true
				})
				in = field.OnChange(func() { root.SetChanged() }).Label(o.Placeholder).Style(flexible)
			})
			kit.Press(ui.ButtonBase().BaseStyle(centered, s.Size(32)).Style(solidLook, s.Radius(999))).Label(o.Send).
				Disabled(func() bool { return strings.TrimSpace(draft.Get()) == "" }).OnClick(func() {
				// Send turns off without a draft: keep the focus.
				in.Focus()
				if text := strings.TrimSpace(draft.Peek()); text != "" {
					post(text)
				}
			}).Children(func() { glyph("send", 14) })
		})
	})
}
