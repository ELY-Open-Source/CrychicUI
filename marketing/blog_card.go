package marketing

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BlogCardOptions word the card.
type BlogCardOptions struct{ PostWords }

var (
	blogCardLook = s.Of(surfaceLook, clipped, s.Direction(s.Vertical), s.Align(s.Stretch), s.Justify(s.Start), s.NoShrink(false),
		s.Hover(s.BorderColor(s.Palette.Accent)))
	zoomed = s.Of(snappy, s.GroupHover(s.Scale(1.05)))
)

// BlogCard is a post card with a cover; cue Tap.
func BlogCard(p Post, onOpen func(), o BlogCardOptions) ui.Element {
	validPost("BlogCard", p)
	need("BlogCard", p.Title, "onOpen", onOpen)
	o.fill()
	root := kit.Press(ui.ButtonBase().Style(blogCardLook, s.Radius(kit.Radius(1.5))).Label(p.Title).Group())
	kit.OnClick(root, sound.Tap, func() {
		kit.Log("BlogCard", "opened")
		onOpen()
	})
	return kit.Arrive(root, rising, 0).Children(func() {
		if p.Cover != nil {
			ui.Box().Style(filled, s.AspectRatio(16.0/9), clipped, s.Background(s.Palette.SurfaceHover)).
				Children(func() { cover(always(p.Cover)).Style(zoomed) })
		}
		ui.Column().BaseStyle(s.Gap(8), s.Padding(16)).Style(filled).Children(func() {
			if p.Tag != "" {
				say(p.Tag, 0.72, bold, accented, fullLine)
			}
			say(p.Title, 1, bold, filled)
			if p.Excerpt != "" {
				mute(p.Excerpt, 0.8, filled)
			}
			ui.Box().BaseStyle(across, s.Gap(10), s.Padding(4, 0, 0, 0)).Style(filled).Children(func() {
				avatar(always(p.Author), always(p.Photo), 8)
				ui.Column().BaseStyle(s.Gap(1)).Style(flexible).Children(func() {
					say(p.Author, 0.8, bold, fullLine)
					meta(always(p), o.PostWords)
				})
			})
		})
	})
}
