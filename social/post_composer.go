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

// PostComposerOptions tune the composer labels and limit.
type PostComposerOptions struct {
	Placeholder, Media, Remove, Send, Count string
	Limit                                   int
}

// PostComposer edits a post; media may be nil; cue Send.
func PostComposer(draft *ui.Signal[string], media func() ui.ImageSource, mediaAdded *ui.Signal[bool], onSend func(), o PostComposerOptions) ui.Element {
	if draft == nil || mediaAdded == nil || o.Limit < 0 {
		panic("social: PostComposer needs draft, media state, and limit")
	}
	needed(onSend, "PostComposer", "onSend")
	if media == nil {
		media = always[ui.ImageSource](nil)
	}
	def(&o.Placeholder, "What's happening?")
	def(&o.Media, "Add media")
	def(&o.Remove, "Remove media")
	def(&o.Send, "Post")
	def(&o.Count, "%d/%d")
	if o.Limit == 0 {
		o.Limit = 280
	}
	count := ui.NewMemo(func() int { return utf8.RuneCountInString(draft.Get()) })
	root := ui.Column().BaseStyle(s.Gap(10), s.Padding(12)).Style(filled, field, s.Radius(kit.Radius(1)))
	attach := func(b ui.Element, on bool) {
		kit.OnClick(b, sound.Pop, func() {
			mediaAdded.Set(on)
			kit.Log("PostComposer", "media", "added", on)
			root.SetChanged()
		})
	}
	return kit.Arrive(root, kit.From{Y: spaces(2), Fade: 1}, 0).Children(func() {
		in := ui.TextAreaBase(draft).Placeholder(o.Placeholder).Lines(3, 6)
		in.Label(o.Placeholder).Style(filled, size(0.95)).OnChange(func() { root.SetChanged() })
		ui.Column().Style(filled).Children(func() {
			ui.Show(func() bool { return mediaAdded.Get() && media() != nil }, func() {
				small := s.Of(s.Scale(0.96), s.Opacity(0))
				ui.Box().Style(filled, s.AspectRatio(16.0/9), s.Radius(kit.Radius(1)), clipped, s.Background(s.Palette.SurfaceHover),
					recolor, s.Enter(small), s.Exit(small)).Children(func() {
					cover(media)
					x := ui.ButtonBase().BaseStyle(centered, s.Size(28)).Label(o.Remove)
					kit.Press(x.Style(s.Position(s.Absolute), s.Top(kit.Space(2)), s.Right(kit.Space(2)), round, s.TextColor(s.Palette.Background),
						s.Background(s.Palette.Text.Alpha(0.55)), s.Hover(s.Background(s.Palette.Text.Alpha(0.75))))).Children(func() { glyph("x", 14) })
					attach(x, false)
				})
			})
		})
		ui.Box().BaseStyle(across, s.Gap(8), s.Padding(10, 0, 0, 0)).
			Style(filled, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			add := ui.ButtonBase().BaseStyle(centered, s.Size(32)).Label(o.Media).
				Disabled(func() bool { return media() == nil || mediaAdded.Get() })
			kit.Press(add.Style(kept, round, accented, s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.Accent.Alpha(0.12))))).
				Children(func() { glyph("image-plus", 18) })
			attach(add, true)
			ui.Box().Style(s.Grow(1))
			lengthMeter(count, o)
			send := ui.ButtonBase().BaseStyle(buttonRow, s.Padding(6, 16)).Label(o.Send).
				Disabled(func() bool { return strings.TrimSpace(draft.Get()) == "" || count.Get() > o.Limit })
			kit.Press(send.Style(round, solid)).Children(func() { ui.Text(o.Send).Style(size(0.85), bold, kept) })
			kit.OnClick(send, sound.Send, func() {
				kit.Log("PostComposer", "sent", "runes", count.Peek())
				onSend()
				root.SetChanged()
			})
		})
	})
}

// lengthMeter rings and counts the text against its limit.
func lengthMeter(count *ui.Memo[int], o PostComposerOptions) {
	share := func() float32 { return float32(count.Get()) / float32(o.Limit) }
	// level is 0, 1 near the limit, 2 past it.
	level := ui.NewMemo(func() int {
		switch {
		case count.Get() > o.Limit:
			return 2
		case share() >= 0.9:
			return 1
		}
		return 0
	})
	inks := [...]s.Color{s.Palette.Accent, s.Palette.Warning, s.Palette.Danger}
	fill := ui.AnimateTo(func() float32 { return min(share(), 1) }, ui.Smooth)
	meter := ui.Box().BaseStyle(s.Size(20)).Style(kept).Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		wide := p.Theme().Space(0.5)
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-wide
		p.StrokePath(ring(cx, cy, rad), wide, s.Palette.Border)
		if at := fill.Peek(); at > 0 {
			p.StrokePath(ring(cx, cy, rad).Trim(0, at), wide, inks[level.Peek()])
		}
	}))
	repaint(meter, fill.Get, func() float32 { return float32(level.Get()) })
	kit.Numeric(func() string { return fmt.Sprintf(o.Count, count.Get(), o.Limit) }).
		Style(size(0.75), kept, recolor, s.TextColor(func() s.Color {
			if level.Get() == 0 {
				return s.Palette.TextMuted
			}
			return inks[level.Get()]
		}))
}
