package social

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HashtagOptions format the grouped post count.
type HashtagOptions struct{ Posts string }

// Hashtag opens a tag chip with count; cue Tap.
func Hashtag(tag string, count func() int, opened *ui.Signal[bool], o HashtagOptions) ui.Element {
	bad := fmt.Sprintf("social: Hashtag %q needs a count and state", tag)
	if tag == "" || kit.IsNil(count) || opened == nil {
		panic(bad)
	}
	n := counted(count, bad)
	def(&o.Posts, "%s posts")
	number := numbers()
	root := ui.Row().Style(filled)
	return root.Children(func() {
		room, rest := root.Size(), kit.Space(14)
		// The count takes two fifths at most.
		countRoom := func() float32 { return room.Get().Width * 0.4 }
		tagRoom := func() float32 { return max(0, room.Get().Width-countRoom()-rest()) }
		glow := s.Background(s.Palette.Accent.Alpha(0.16))
		chip := ui.ButtonBase().BaseStyle(buttonRow, s.Gap(8), s.Padding(4, 12, 4, 4)).Label(tag).Checked(opened)
		kit.Press(chip.Style(round, s.Background(s.Palette.Accent.Alpha(0.08)), s.Hover(glow), s.When(opened, glow)))
		kit.Arrive(chip, kit.From{Scale: 0.9, Fade: 1}, 0).Children(func() {
			ui.Box().BaseStyle(centered, s.Size(24)).Style(kept, round, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)).
				Children(func() { glyph("hash", 14) })
			ui.Text(tag).Style(size(0.85), bold, accented, kept, s.SingleLine(true), s.MaxWidth(tagRoom))
			kit.Numeric(func() string { return fmt.Sprintf(o.Posts, number(n.Get())) }).
				Style(size(0.78), muted, kept, s.SingleLine(true), s.MaxWidth(countRoom))
		})
		kit.OnClick(chip, sound.Tap, func() {
			was := opened.Peek()
			opened.Set(true)
			kit.Log("Hashtag", "opened", "count", n.Peek())
			if !was {
				root.SetChanged()
			}
		})
	})
}
