package learn

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlashcardOptions word the card's two sides and its hint.
type FlashcardOptions struct{ Question, Answer, Hint string }

// flipHalf is how long the card takes to edge-on.
const flipHalf = 180 * time.Millisecond

var (
	flipMoves = ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Shadow: true, Pose: true})
	flipLook  = s.Of(filled, flipMoves, s.BorderWidth(1), s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.Palette.Text.Alpha(0.06)}),
		s.Hover(s.Y(-4), s.Shadow(s.BoxShadow{Y: 4, Blur: 9, Color: s.Palette.Text.Alpha(0.11)})))
	flipFrames = []ui.Keyframe{{Value: 1}, {At: flipHalf, Value: 0, Ease: ui.EaseIn}, {At: 2 * flipHalf, Value: 1, Ease: ui.EaseOut}}
)

// Flashcard flips between question and answer; cue Swipe.
func Flashcard[F, B ui.StringValue](front F, back B, flipped *ui.Signal[bool], o FlashcardOptions) ui.Element {
	first, second := str(front), str(back)
	now := ui.NewMemo(func() [2]string {
		v := [2]string{first(), second()}
		if flipped == nil || blank(v[0]) || blank(v[1]) {
			panic(fmt.Sprintf("learn: Flashcard %q needs a front, a back and a side", v[0]))
		}
		return v
	})
	now.Peek()
	def(&o.Question, "Question")
	def(&o.Answer, "Answer")
	def(&o.Hint, "Click to flip")
	text := func(back func() bool) func() string {
		return func() string {
			if back() {
				return now.Get()[1]
			}
			return now.Get()[0]
		}
	}
	b := ui.ButtonBase().BaseStyle(s.Direction(s.Vertical), s.Align(s.Stretch), s.MinHeight(192), s.Padding(16), s.Gap(12))
	b.Label(text(flipped.Get)).Checked(flipped)
	shown, flippedAt := ui.NewSignal(flipped.Peek()), time.Time{}
	c, width, stop := ui.Current(), ui.NewAnimated(1, ui.Snappy), func() {}
	ui.OnCleanup(func() { stop() })
	// The shown side turns over once the card is edge-on.
	var settle func()
	settle = func() {
		stop()
		gone := c.Now().Sub(flippedAt)
		if shown.Peek() == flipped.Peek() || gone >= flipHalf || c.Preferences().ReduceMotion {
			shown.Set(flipped.Peek())
			return
		}
		stop = c.After(flipHalf-gone, settle)
	}
	ui.Watch(flipped.Get, func(_, _ bool) { settle() })
	b.OnClick(func() {
		flippedAt = c.Now()
		flipped.Set(!flipped.Peek())
		width.Play(flipFrames)
		b.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("Flashcard", "flipped", "answer", flipped.Peek())
	})
	ink := either(shown.Get, s.Palette.Success, s.Palette.Accent)
	b.Style(flipLook, s.Radius(kit.Radius(1.5)), s.Background(either(shown.Get, s.Palette.Success.Alpha(0.06), s.Palette.Background)),
		ui.LivePose(func() s.Transform { return s.Transform{ScaleX: max(0.03, width.Get())} }), flipEdge(shown, ink))
	return b.Children(func() {
		ui.DynamicOn(shown.Get, func(back bool) {
			side, mark := o.Question, "circle-help"
			if back {
				side, mark = o.Answer, "lightbulb"
			}
			ui.Box().BaseStyle(across, s.Gap(6)).Style(filled, s.TextColor(ink)).Children(func() {
				glyph(mark, 14)
				ui.Text(side).Style(rem(0.72), bold, s.MinWidth(0), s.SingleLine(true))
			})
			ui.Box().BaseStyle(centered).Style(filled, s.Grow(1)).Children(func() {
				ui.Text(text(shown.Get)).Style(rem(1.15), bold, filled, middle)
			})
			ui.Box().BaseStyle(across, s.Justify(s.Center), s.Gap(4)).Style(filled, muted).Children(func() {
				glyph("repeat", 12)
				ui.Text(o.Hint).Style(rem(0.68), s.MinWidth(0), s.SingleLine(true))
			})
		})
	})
}

// flipEdge is the border, half inked on the answer.
func flipEdge(shown *ui.Signal[bool], ink func() s.Color) s.Attr {
	c := ui.Current()
	return s.Dynamic(func() s.Attr {
		t, share := c.Theme(), either(shown.Get, float32(0.5), 0)()
		edge := func(k float32) s.Attr { return s.BorderColor(t.Resolve(t.Border).Mix(t.Resolve(ink()), k)) }
		return s.Of(edge(share), s.Hover(edge(share+0.3)))
	})
}
