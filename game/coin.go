package game

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CoinOptions word the coin; Count takes side and tally.
type CoinOptions struct {
	Heads, Tails, Flip, Count string
	Rand                      func(n int) int
}

// Coin flips a coin edge over edge; cue Pop.
func Coin(heads *ui.Signal[bool], o CoinOptions) ui.Element {
	def(&o.Flip, "Flip")
	if heads == nil {
		panic(fmt.Sprintf("game: Coin %q needs a side", o.Flip))
	}
	def(&o.Heads, "Heads")
	def(&o.Tails, "Tails")
	def(&o.Count, "%s %d")
	if o.Rand == nil {
		o.Rand = chance()
	}
	tally, spin := ui.NewSignal([2]int{}), ui.NewAnimated(1, ui.Animation{})
	root := card(stageBase).Role(ui.RoleGroup)
	return root.Children(func() {
		coinDisc(heads, spin)
		shown(ui.Text(either(heads.Get, o.Heads, o.Tails)).Style(rem(1.1), bold, kept), func() bool { return spin.Get() >= 1 })
		ui.Box().BaseStyle(across, s.Gap(8)).Children(func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Count, o.Heads, tally.Get()[0]) }, s.Palette.Warning)
			kit.Chip(func() string { return fmt.Sprintf(o.Count, o.Tails, tally.Get()[1]) }, s.Palette.TextMuted)
		})
		action(o.Flip, "coins", func() {
			n := o.Rand(2)
			if n < 0 || n > 1 {
				panic(fmt.Sprintf("game: Coin %q Rand gave %d for 2 sides", o.Flip, n))
			}
			heads.Set(n == 0)
			all := tally.Peek()
			all[n]++
			tally.Set(all)
			spin.Jump(0)
			spin.Play([]ui.Keyframe{{}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("Coin", "flipped", "heads", heads.Peek())
		})
	})
}

// coinDisc is the coin, spin of six half turns along.
func coinDisc(heads *ui.Signal[bool], spin *ui.Animated) {
	height := kit.Space(8)
	coin := ui.Box().BaseStyle(centered, s.Size(96)).Style(kept, ui.LivePose(func() s.Transform {
		k := float64(spin.Get())
		// Six half turns land on the result face.
		return s.Transform{ScaleX: float32(math.Max(0.04, math.Abs(math.Cos(k*6*math.Pi)))), Y: -height() * float32(math.Sin(k*math.Pi))}
	}))
	coin.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2
		p.FillPath(ring(cx, cy, rr), s.Palette.Warning)
		p.FillPath(ring(cx, cy, rr*0.84), mixed(p.Theme(), s.Palette.Warning, s.Palette.Background, 0.25))
	})
	up := ui.NewMemo(func() bool {
		k := spin.Get()
		return heads.Get() != (k < 1 && int(float64(k)*6)%2 == 1)
	})
	coin.Children(func() {
		glyph(either(up.Get, "crown", "star"), 16).Style(s.Size(kit.Space(24*0.42)), s.TextColor(blend(s.Palette.Warning, s.Palette.Text, 0.45)))
	})
}
