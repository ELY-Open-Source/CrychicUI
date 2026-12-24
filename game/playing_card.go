package game

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PlayingCardOptions word the card; Label takes rank and suit.
type PlayingCardOptions struct {
	Label, Down string
	Suits       [4]string
}

var playingLook = s.Of(kept, eased, s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.Palette.Text.Alpha(0.08)}),
	s.Hover(s.Y(-6), s.Shadow(s.BoxShadow{Y: 4, Blur: 9, Color: s.Palette.Text.Alpha(0.14)})))

// PlayingCard flips over on a click; cue Swipe.
func PlayingCard(k Card, up *ui.Signal[bool], o PlayingCardOptions) ui.Element {
	if up == nil {
		panic(fmt.Sprintf("game: PlayingCard %q needs a side", k.Rank))
	}
	validCard("PlayingCard", k)
	def(&o.Label, "%s of %s")
	def(&o.Down, "Face-down card")
	suitNames(&o.Suits)
	const half = 210 * time.Millisecond
	c, later := ui.Current(), timer()
	width, side := ui.NewAnimated(1, ui.Animation{}), ui.NewSignal(up.Peek())
	var flipped time.Time
	// The shown face turns over once the card is edge-on.
	ui.Watch(up.Get, func(to, _ bool) {
		wait := half - c.Now().Sub(flipped)
		if wait <= 0 || c.Preferences().ReduceMotion {
			side.Set(to)
			return
		}
		later(wait, func() { side.Set(up.Peek()) })
	})
	b := ui.ButtonBase().BaseStyle(s.Size(112, 160)).Style(playingLook, s.Radius(kit.Radius(1.2)),
		ui.LivePose(func() s.Transform { return s.Transform{ScaleX: max(0.03, width.Get())} })).
		Checked(up).Label(either(up.Get, fmt.Sprintf(o.Label, k.Rank, o.Suits[k.Suit]), o.Down))
	b.OnClick(func() {
		flipped = c.Now()
		up.Set(!up.Peek())
		width.Play([]ui.Keyframe{{Value: 1}, {At: half, Ease: ui.EaseIn}, {At: 2 * half, Value: 1, Ease: ui.EaseOut}})
		b.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("PlayingCard", "flipped", "up", up.Peek())
	})
	return b.Children(func() { ui.Show(side, func() { face(always(k), 28) }, back) })
}
