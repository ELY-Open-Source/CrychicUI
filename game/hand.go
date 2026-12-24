package game

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HandOptions word the cards; Label takes rank and suit.
type HandOptions struct {
	Label string
	Suits [4]string
}

// A fanned card is 18 by 26 spaces, 10 apart.
const fanW, fanH, fanStep = 18, 26, 10

// fan is a hand's left inset and size, in spaces.
type fan struct{ left, w, h float32 }

// fanned sizes the box to every rotated, dropped card.
func fanned(n int) fan {
	mid := float64(n-1) / 2
	lo, hi, bottom := float32(math.Inf(1)), float32(math.Inf(-1)), float32(0)
	for i := range n {
		off := float64(i) - mid
		sin, cos := math.Sincos(off * 6 * math.Pi / 180)
		sin = math.Abs(sin)
		cx := float32(i)*fanStep + fanW/2
		hw := float32(fanW/2*cos + fanH/2*sin)
		hh := float32(fanW/2*sin + fanH/2*cos)
		lo, hi = min(lo, cx-hw), max(hi, cx+hw)
		bottom = max(bottom, 8+fanH/2+float32(off*off)*0.6+hh)
	}
	return fan{2 - lo, hi - lo + 4, bottom + 2}
}

// Hand fans cards; hover lifts; clicks pick one; cue Swipe.
func Hand[L ui.ListValue[Card]](cards L, picked *ui.Signal[string], o HandOptions) ui.Element {
	const bad = "game: Hand needs 1 to 13 cards and a pick in range"
	read, id := kit.List[Card](cards), func(k Card) string { return k.ID }
	if picked == nil || read == nil {
		panic(bad)
	}
	now := checked(read, id, "game: Hand", func(all []Card) {
		at := picked.Get()
		if len(all) == 0 || len(all) > 13 || at != "" && !slices.ContainsFunc(all, func(k Card) bool { return k.ID == at }) {
			panic(bad)
		}
		for _, k := range all {
			validCard("Hand", k)
		}
		unique("Hand", names(all, func(k Card) string { return fmt.Sprint(k.Rank, "/", k.Suit) }))
	})
	def(&o.Label, "%s of %s")
	suitNames(&o.Suits)
	c := ui.Current()
	size := ui.NewMemo(func() fan { return fanned(len(now.Get())) })
	spaces := func(n func() float32) func() float32 { return func() float32 { return c.Theme().Space(n()) } }
	root := ui.Box().Style(s.Width(spaces(func() float32 { return size.Get().w })), s.Height(spaces(func() float32 { return size.Get().h }))).
		Role(ui.RoleGroup)
	return root.Children(func() {
		rows(now.Get, id, func(id string, at func() int, k func() Card) {
			on := func() bool { return picked.Get() == id }
			b := fanCard(func() float32 { return float32(at()) - float32(len(now.Get())-1)/2 }, on, time.Duration(ui.Untrack(at))*50*time.Millisecond)
			b.Style(s.Left(spaces(func() float32 { return size.Get().left + float32(at())*fanStep })))
			b.Label(func() string { return fmt.Sprintf(o.Label, k().Rank, o.Suits[k().Suit]) }).Children(func() { face(k, fanW) })
			b.OnClick(func() {
				if picked.Peek() == id {
					picked.Set("")
				} else {
					picked.Set(id)
				}
				root.SetChanged()
				sound.Play(sound.Swipe)
				kit.Log("Hand", "picked", "index", slices.IndexFunc(now.Peek(), func(k Card) bool { return k.ID == picked.Peek() }))
			})
		})
	})
}

// fanCard is a dealt card, off steps from the middle.
func fanCard(off func() float32, on func() bool, delay time.Duration) ui.Element {
	c, over := ui.Current(), ui.NewSignal(false)
	lift := ui.AnimateTo(func() float32 { return max(unit(over.Get())*0.6, unit(on())) }, ui.Snappy)
	deal := func(from, to float32, fade bool) *ui.Animated {
		return ui.Keyframes([]ui.Keyframe{{Value: from}, {At: 300 * time.Millisecond, Value: to, Ease: ui.EaseOut}},
			ui.KeyframeOptions{Delay: delay, NonMotion: fade})
	}
	drop := deal(1, 0, false)
	return ui.ButtonBase().BaseStyle(s.Size(4*fanW, 4*fanH)).Style(placed, s.Top(kit.Space(8)), eased, s.Radius(kit.Radius(1)),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Checked(s.BorderColor(s.Palette.Accent)),
		s.Shadow(func() s.BoxShadow {
			k := lift.Get()
			return s.BoxShadow{Y: 1 + 3*k, Blur: 3 + 6*k, Color: s.Palette.Text.Alpha(0.08 + 0.06*k)}
		}),
		ui.LiveOpacity(deal(0, 1, true)),
		ui.LivePose(func() s.Transform {
			x, k, d := off(), lift.Get(), drop.Get()
			return s.Transform{Y: c.Theme().Space(x*x*0.6 - 7*k + 10*d), Rotate: x*6*(1-k*0.7) - x*12*d}
		})).Checked(on).OnHover(over.Set)
}
