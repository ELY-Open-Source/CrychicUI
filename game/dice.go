package game

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DiceOptions word the roller; Rand returns 0 to n-1.
type DiceOptions struct {
	Roll, Total string
	Rand        func(n int) int
}

// pips place each face's dots on a 3×3 grid.
var pips = [7][][2]int{{}, {{1, 1}}, {{0, 0}, {2, 2}}, {{0, 0}, {1, 1}, {2, 2}}, {{0, 0}, {2, 0}, {0, 2}, {2, 2}},
	{{0, 0}, {2, 0}, {1, 1}, {0, 2}, {2, 2}}, {{0, 0}, {2, 0}, {0, 1}, {2, 1}, {0, 2}, {2, 2}}}

// Dice rolls one to six dice that tumble; cue Drop.
func Dice(faces *ui.Signal[[]int], o DiceOptions) ui.Element {
	def(&o.Roll, "Roll")
	bad := fmt.Sprintf("game: Dice %q needs one to six dice", o.Roll)
	if faces == nil {
		panic(bad)
	}
	now := ui.NewMemoFunc(func() []int {
		all := faces.Get()
		if len(all) == 0 || len(all) > 6 {
			panic(bad)
		}
		for i, f := range all {
			if f < 1 || f > 6 {
				panic(fmt.Sprintf("game: Dice %q die %d shows %d, not 1 to 6", o.Roll, i, f))
			}
		}
		return all
	}, nil)
	def(&o.Total, "Total %d")
	if o.Rand == nil {
		o.Rand = chance()
	}
	rolls := ui.NewSignal(0)
	root := card(stageBase).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(12), s.Justify(s.Center)).Children(func() {
			places(always(0), func() int { return len(now.Get()) }, func(i int) {
				last := 1
				die(ui.NewMemo(func() int {
					// A die on its way out keeps its face.
					if all := now.Get(); i < len(all) {
						last = all[i]
					}
					return last
				}), rolls, time.Duration(i)*80*time.Millisecond)
			})
		})
		kit.Numeric(func() string {
			total := 0
			for _, f := range now.Get() {
				total += f
			}
			return fmt.Sprintf(o.Total, total)
		}).Style(rem(0.95), bold, kept)
		action(o.Roll, "dices", func() {
			all := slices.Clone(faces.Peek())
			for i := range all {
				n := o.Rand(6)
				if n < 0 || n > 5 {
					panic(fmt.Sprintf("game: Dice %q Rand gave %d for 6 faces", o.Roll, n))
				}
				all[i] = n + 1
			}
			faces.Set(all)
			rolls.Set(rolls.Peek() + 1)
			root.SetChanged()
			sound.Play(sound.Drop)
			kit.Log("Dice", "rolled", "dice", len(all))
		})
	})
}

// die is a face that tumbles after delay each roll.
func die(face *ui.Memo[int], rolls *ui.Signal[int], delay time.Duration) {
	tumble, rise := ui.NewAnimated(1, ui.Animation{}), kit.Space(6)
	ui.Watch(rolls.Get, func(_, _ int) {
		tumble.Jump(1)
		tumble.Play([]ui.Keyframe{{Value: 1}, {At: 650 * time.Millisecond, Ease: ui.EaseOut}}, ui.KeyframeOptions{Delay: delay})
	})
	d := ui.Box().BaseStyle(s.Size(60)).Style(kept, s.Radius(kit.Radius(1.4)), s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.Palette.Text.Alpha(0.08)}),
		ui.LivePose(func() s.Transform {
			k := tumble.Get()
			return s.Transform{Y: -rise() * k, Rotate: -540 * k, Scale: 1 + 0.15*k}
		})).Role(ui.RoleImage).Label(func() string { return fmt.Sprint(face.Get()) })
	repaint(d, face.Get)
	d.Draw(func(p *ui.Painter, r ui.Rect) {
		cell := r.W / 4
		for _, at := range pips[face.Peek()] {
			x, y := r.X+cell*float32(at[0]+1), r.Y+cell*float32(at[1]+1)
			p.FillPath(ring(x, y, cell*0.32), s.Palette.Text)
		}
	})
}
