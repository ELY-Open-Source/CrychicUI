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

// SlotMachineOptions word the machine; Rand returns 0 to n-1.
type SlotMachineOptions struct {
	Spin, Win string
	Rand      func(n int) int
}

// SlotMachine spins three reels; each stop plays Tick.
func SlotMachine(symbols []string, reels *ui.Signal[[3]int], o SlotMachineOptions) ui.Element {
	def(&o.Spin, "Spin")
	n := len(symbols)
	if reels == nil || n < 3 || n > 10 {
		panic(fmt.Sprintf("game: SlotMachine %q needs 3 to 10 symbols and reels", o.Spin))
	}
	unique("SlotMachine", symbols)
	now := ui.NewMemo(func() [3]int {
		all := reels.Get()
		for i, r := range all {
			if r < 0 || r >= n {
				panic(fmt.Sprintf("game: SlotMachine %q reel %d shows %d of %d symbols", o.Spin, i, r, n))
			}
		}
		return all
	})
	def(&o.Win, "Three of a kind!")
	if o.Rand == nil {
		o.Rand = chance()
	}
	from, spins, stopped := ui.Untrack(now.Get), ui.NewSignal(0), 3
	var rolls [3]*ui.Animated
	for i := range rolls {
		rolls[i] = ui.NewAnimated(1, ui.Animation{})
	}
	type stops struct{ spin, still int }
	still := ui.NewMemo(func() stops {
		v := stops{spin: spins.Get()}
		for _, u := range rolls {
			if u.Get() < 1 {
				break
			}
			v.still++
		}
		return v
	})
	ui.Watch(still.Get, func(v, _ stops) {
		for ; stopped < v.still; stopped++ {
			sound.Play(sound.Tick)
		}
	})
	busy := func() bool { return still.Get().still < 3 }
	root := card(stageBase).Role(ui.RoleGroup)
	return root.Children(func() {
		frame := ui.Box().BaseStyle(across, s.Gap(8), s.Padding(12)).
			Style(s.Radius(kit.Radius(1.5)), s.Background(blend(s.Palette.Text, s.Palette.Background, 0.12)))
		frame.Children(func() {
			for i, u := range rolls {
				reel(symbols, func() float64 {
					to := now.Get()[i]
					travel := float64((2+i)*n + (to-from[i]+n)%n)
					return float64(from[i]) + travel*(1-math.Pow(1-float64(u.Get()), 3))
				}).Label(func() string { return symbols[now.Get()[i]] })
			}
		})
		ui.Show(func() bool { v := now.Get(); return !busy() && v[0] == v[1] && v[1] == v[2] }, func() {
			kit.Arrive(kit.Chip(o.Win, s.Palette.Success), kit.From{Scale: 0.6, Fade: 1}, 0)
		})
		action(o.Spin, "cherry", func() {
			if ui.Untrack(busy) {
				return
			}
			var to [3]int
			for i := range to {
				r := o.Rand(n)
				if r < 0 || r >= n {
					panic(fmt.Sprintf("game: SlotMachine %q Rand gave %d for %d symbols", o.Spin, r, n))
				}
				to[i] = r
			}
			from, stopped = reels.Peek(), 0
			reels.Set(to)
			for i, u := range rolls {
				u.Jump(0)
				u.Play([]ui.Keyframe{{}, {At: time.Duration(900+350*i) * time.Millisecond, Value: 1}})
			}
			spins.Set(spins.Peek() + 1)
			root.SetChanged()
			kit.Log("SlotMachine", "spun", "reels", to)
		}).Busy(busy)
	})
}

// reel is a window on symbols rolling by at.
func reel(symbols []string, at func() float64) ui.Element {
	size := kit.Space(16)
	pos := ui.NewMemo(at)
	window := ui.Box().BaseStyle(s.Size(64, 80)).Style(kept, s.Overflow(s.Clip), s.Radius(kit.Radius(1)), s.Background(s.Palette.Background)).
		Role(ui.RoleImage)
	return window.Children(func() {
		for k := range 2 {
			ui.Box().BaseStyle(centered, s.Size(64)).Style(placed, s.Left(0), s.Top(kit.Space(2)), ui.LivePose(func() s.Transform {
				return s.Transform{Y: (float32(k) - float32(pos.Get()-math.Floor(pos.Get()))) * size()}
			})).Children(func() {
				glyph(func() string { return symbols[(int(pos.Get())+k)%len(symbols)] }, 16).
					Style(s.Size(kit.Space(16*0.55)), inked(s.Palette.Text))
			})
		}
	})
}
