package social

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PostOptions word the actions; Likes, Comments, Shares format grouped counts.
type PostOptions struct {
	Like, Comment, Share, Save string
	Likes, Comments, Shares    string
}

// Post shows author, text, media, and actions.
func Post(post PostData, state *ui.Signal[PostState], o PostOptions) ui.Element {
	validPost("Post", post)
	if state == nil {
		panic(fmt.Sprintf("social: Post %q needs state", post.ID))
	}
	def(&o.Likes, "%s")
	def(&o.Comments, "%s")
	def(&o.Shares, "%s")
	number := numbers()
	liked := func() bool { return state.Get().Liked }
	root := card()
	return root.Children(func() {
		ui.Column().BaseStyle(s.Gap(10), s.Padding(12, 12, 6, 12)).Style(filled).Children(func() {
			postBody(always(post))
			ui.Box().BaseStyle(across, s.Gap(12), s.Wrap(true)).Style(filled, muted).Children(func() {
				count := func(mark, format string, n func() uint64) ui.Element {
					var icon ui.Element
					ui.Box().BaseStyle(across, s.Gap(4)).Children(func() {
						icon = glyph(mark, 14)
						kit.Numeric(func() string { return fmt.Sprintf(format, number(n())) }).Style(size(0.78), kept)
					})
					return icon
				}
				count("heart", o.Likes, func() uint64 { return uint64(post.Likes) + uint64(unit(liked())) }).
					Style(recolor, s.TextColor(hue(liked, s.Palette.Danger, s.Palette.TextMuted)))
				count("message-circle", o.Comments, always(uint64(post.Comments)))
				count("repeat-2", o.Shares, always(uint64(post.Shares)))
			})
		})
		ui.Box().Style(filled, s.Height(1), s.Background(s.Palette.Border))
		ui.Column().BaseStyle(s.Padding(4, 6)).Style(filled).Children(func() {
			PostActions(state, PostActionsOptions{Like: o.Like, Comment: o.Comment, Share: o.Share, Save: o.Save}).
				OnChange(func() { root.SetChanged() })
		})
	})
}

// postBody is a post's byline, text and media.
func postBody(post func() PostData) {
	byline(func() User { return post().Author }, func() string { return post().Time })
	ui.Text(func() string { return post().Text }).Style(size(0.9), filled)
	ui.Show(func() bool { return post().Media != nil }, func() {
		media := ui.Box().Style(filled, s.AspectRatio(16.0/9), s.Radius(kit.Radius(1)), clipped, s.Background(s.Palette.SurfaceHover))
		kit.Arrive(media, kit.From{Scale: 0.98, Fade: 1}, 80*time.Millisecond).
			Children(func() { cover(func() ui.ImageSource { return post().Media }) })
	})
}
