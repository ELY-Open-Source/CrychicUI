package agent

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BranchesOptions word the position and buttons.
type BranchesOptions struct {
	Format      string
	Back, Forth string
}

// Branches switches between answers with a position.
func Branches(current *ui.Signal[int], total func() int, o BranchesOptions) ui.Element {
	need("Branches", "total", total)
	bad := func(n int) string { return fmt.Sprintf("agent: Branches needs a position from 1 to %d", n) }
	if current == nil {
		panic(bad(ui.Untrack(total)))
	}
	now := valid(func() [2]int { return [2]int{current.Get(), total()} },
		func(v [2]int) bool { return v[1] >= 1 && v[0] >= 1 && v[0] <= v[1] }, func(v [2]int) string { return bad(v[1]) })
	def(&o.Format, "%d / %d")
	def(&o.Back, "Previous")
	def(&o.Forth, "Next")
	c := ui.Current()
	rtl := func() bool { return c.Direction() == ui.RightToLeft }
	place := func() string { return fmt.Sprintf(o.Format, now.Get()[0], now.Get()[1]) }
	root := ui.Row().BaseStyle(across, s.Gap(4)).Style(hugged).Role(ui.RoleGroup).Label(place)
	var back, forth ui.Element
	turn := func(d int) func() {
		return func() {
			at := current.Peek() + d
			if at < 1 || at > now.Peek()[1] {
				return
			}
			current.Set(at)
			// A button turning off hands its focus on.
			if at == 1 && back.Focused() {
				forth.Focus()
			}
			if at == now.Peek()[1] && forth.Focused() {
				back.Focus()
			}
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("Branches", "at", "index", at)
		}
	}
	return root.Children(func() {
		back = round(o.Back, pick(rtl, "chevron-right", "chevron-left")).Disabled(func() bool { return now.Get()[0] == 1 }).OnClick(turn(-1))
		kit.Numeric(place).Style(rem(0.85), muted)
		forth = round(o.Forth, pick(rtl, "chevron-left", "chevron-right")).Disabled(func() bool { return now.Get()[0] == now.Get()[1] }).OnClick(turn(1))
	})
}
