package button

import (
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LikeButtonOptions tune a LikeButton.
type LikeButtonOptions struct {
	// Label names the action.
	Label string
}

var burst = []ui.Keyframe{{Value: 1}, {At: 80 * time.Millisecond, Value: 1.35}, {At: 200 * time.Millisecond, Value: 1}}

// LikeButton fills and bursts a heart as its count rolls.
func LikeButton(liked *ui.Signal[bool], count *ui.Signal[int], o LikeButtonOptions) ui.Element {
	const bad = "button: LikeButton needs state and a non-negative count"
	if liked == nil || count == nil {
		panic(bad)
	}
	if o.Label == "" {
		o.Label = "Like"
	}
	scale := ui.NewAnimated(1, ui.Animation{})
	root := textBase("LikeButton", o.Label).Style(surface)
	return kit.OnClick(root, sound.Pop, func() {
		liked.Set(!liked.Peek())
		if liked.Peek() {
			count.Set(count.Peek() + 1)
			scale.Jump(1)
			scale.Play(burst)
		} else {
			count.Set(count.Peek() - 1)
		}
		kit.Log("LikeButton", "toggled", "count", count.Peek())
		root.SetChanged()
	}).Children(func() {
		fillable("heart", liked).
			Style(s.When(liked, s.TextColor(s.Palette.Danger)), ui.LivePose(ui.AnimatedPose{Scale: scale}))
		tally(count, bad)
	})
}

// tally is a badge rolling to count, or panicking bad.
func tally(count *ui.Signal[int], bad string) {
	kit.Numeric(func() string {
		n := count.Get()
		if n < 0 {
			panic(bad)
		}
		return strconv.Itoa(n)
	}).BaseStyle(badgeBase).Style(badgeLook)
}
