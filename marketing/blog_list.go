package marketing

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BlogListOptions word the list; Empty shows with no posts.
type BlogListOptions struct {
	Title, Empty string
	PostWords
}

var (
	postBase  = s.Of(across, s.Gap(12), s.Padding(8))
	thumbBase = s.Of(centered, s.Size(64, 48))
)

// BlogList lists posts, opened by ID; cue Tap.
func BlogList[V ui.ListValue[Post]](posts V, opened *ui.Signal[string], o BlogListOptions) ui.Element {
	def(&o.Title, "Latest posts")
	def(&o.Empty, "No posts yet")
	o.fill()
	bad := fmt.Sprintf("marketing: BlogList %q needs an opened post among its posts", o.Title)
	read := kit.List[Post](posts)
	if read == nil || opened == nil {
		panic(bad)
	}
	id := func(p Post) string { return p.ID }
	list := listed(read, id, func(all []Post) {
		for _, p := range all {
			validPost("BlogList", p)
		}
		distinct("BlogList", o.Title, all, func(p Post) string { return p.Title }, id)
		if at := opened.Get(); at != "" && !slices.Contains(column(all, id), at) {
			panic(bad)
		}
	})
	root := card(s.Gap(4), s.Padding(16)).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8), s.Padding(0, 4, 8, 4)).Style(filled).Children(func() {
			glyph("newspaper", 16).Style(muted)
			say(o.Title, 0.95, bold, restLine)
			kit.Chip(func() string { return strconv.Itoa(len(list.all.Get())) }, s.Palette.TextMuted)
		})
		ui.Column().BaseStyle(s.Gap(4)).Style(filled).Children(func() {
			ui.Show(func() bool { return len(list.all.Get()) == 0 }, func() { empty("newspaper", o.Empty) })
			arrive := kit.Stagger()
			list.each(func(id string, post func() Post) {
				on := func() bool { return opened.Get() == id }
				b := kit.Press(ui.ButtonBase().BaseStyle(postBase).Style(filled, s.Radius(kit.Radius(1)), picked, rowLook(on)).
					Label(func() string { return post().Title }).Checked(on).Group())
				kit.OnClick(b, sound.Tap, func() {
					kit.Log("BlogList", "opened", "index", list.index(id))
					if opened.Peek() != id {
						opened.Set(id)
						root.SetChanged()
					}
				})
				arrive(b).Children(func() { postRow(post, o.PostWords) })
			})
		})
	})
}

// postRow is a post's thumbnail, tag, title and meta.
func postRow(post func() Post, w PostWords) {
	ui.Box().BaseStyle(thumbBase).Style(kept, s.Radius(kit.Radius(1)), clipped, s.Background(s.Palette.SurfaceHover)).Children(func() {
		ui.Show(func() bool { return post().Cover != nil }, func() { cover(func() *ui.Bitmap { return post().Cover }) },
			func() { glyph("newspaper", 18).Style(muted) })
	})
	ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(6)).Style(filled, s.MinWidth(0)).Children(func() {
			ui.Show(func() bool { return post().Tag != "" }, func() {
				say(func() string { return post().Tag }, 0.68, bold, accented, kept, line).BaseStyle(s.MaxWidth(96))
				dot()
			})
			mute(func() string { return post().Author }, 0.68, restLine)
		})
		say(func() string { return post().Title }, 0.86, bold, fullLine)
		meta(post, w)
	})
	glyph("chevron-right", 16).Style(muted, nudged)
}
