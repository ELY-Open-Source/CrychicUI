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

// Comment is one nested discussion comment.
type Comment struct {
	ID, Text, Time string
	Author         User
	Replies        []Comment
}

// CommentThreadOptions are the reply labels.
type CommentThreadOptions struct{ Placeholder, Reply string }

func commentID(c Comment) string { return c.ID }

// CommentThread shows nested comments; onSend hears a reply; cue Send.
func CommentThread[V ui.ListValue[Comment]](comments V, draft *ui.Signal[string], onSend func(), o CommentThreadOptions) ui.Element {
	const bad = "social: CommentThread needs comments and draft"
	if draft == nil {
		panic(bad)
	}
	needed(onSend, "CommentThread", "onSend")
	all := listed(comments, commentID, bad, func(all []Comment) {
		unique("CommentThread", commentIDs(all, nil))
		validComments(all)
	})
	def(&o.Placeholder, "Write a reply")
	def(&o.Reply, "Reply")
	root := ui.Column().BaseStyle(s.Gap(12)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		commentList(all, s.Gap(12))
		ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(8), s.Padding(8, 8, 8, 12)).
			Style(filled, field, s.Radius(kit.Radius(1))).Children(func() {
			in := ui.TextAreaBase(draft).Placeholder(o.Placeholder).Lines(1, 5)
			in.Label(o.Placeholder).Style(flexible, size(0.85)).OnChange(func() { root.SetChanged() })
			send := ui.ButtonBase().BaseStyle(centered, s.Size(32)).Label(o.Reply).
				Disabled(func() bool { return strings.TrimSpace(draft.Get()) == "" })
			kit.Press(send.Style(kept, round, solid)).Children(func() { glyph("send", 16) })
			kit.OnClick(send, sound.Send, func() {
				kit.Log("CommentThread", "replied", "runes", utf8.RuneCountInString(draft.Peek()))
				onSend()
				root.SetChanged()
			})
		})
	})
}

// commentList shows comments, each with its replies.
func commentList(all *ui.Memo[list[Comment]], base ...s.Attr) {
	ui.Column().BaseStyle(base...).Style(filled).Children(func() {
		arrive := kit.Stagger()
		each(all, func(_ string, at func() spot[Comment]) {
			arrive(ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(10)).Style(filled)).Children(func() {
				avatar(func() User { return at().item.Author }, 8).Style(s.AlignSelf(s.Start))
				ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() { commentBody(at) })
			})
		})
	})
}

func commentBody(at func() spot[Comment]) {
	ui.Column().BaseStyle(s.Gap(2), s.Padding(8, 12)).Style(s.Radius(kit.Radius(1.5)), s.Background(s.Palette.Surface)).Children(func() {
		ui.Text(func() string { return at().item.Author.Name }).Style(size(0.8), bold, kept)
		ui.Text(func() string { return at().item.Text }).Style(size(0.85), filled)
	})
	ui.Show(func() bool { return at().item.Time != "" }, func() {
		kit.Muted(func() string { return at().item.Time }).BaseStyle(s.Padding(0, 12)).Style(size(0.7))
	})
	ui.Show(func() bool { return len(at().item.Replies) > 0 }, func() {
		ui.Box().Style(filled, s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border)).Children(func() {
			commentList(indexed(func() []Comment { return at().item.Replies }, commentID), s.Gap(10), s.Padding(4, 0, 0, 12))
		})
	})
}

func validComments(all []Comment) {
	for _, comment := range all {
		validUser("CommentThread", comment.Author)
		if comment.ID == "" || comment.Text == "" {
			panic(fmt.Sprintf("social: CommentThread comment %q needs id and text", comment.ID))
		}
		validComments(comment.Replies)
	}
}

// commentIDs collects every comment and reply id.
func commentIDs(comments []Comment, ids []string) []string {
	for _, comment := range comments {
		ids = commentIDs(comment.Replies, append(ids, comment.ID))
	}
	return ids
}
