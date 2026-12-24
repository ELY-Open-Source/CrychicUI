package color

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RecentColorsOptions tune RecentColors.
type RecentColorsOptions struct {
	// Max caps the swatches shown; 8 when zero.
	Max int
	// Empty shows before any color is chosen.
	Empty string
}

// recentKey tells apart repeated colors by their order.
type recentKey struct {
	col s.Color
	n   int
}

// sliding moves neighbors aside as a color comes or goes.
var sliding = s.Of(s.Enter(s.X(-32), s.Opacity(0)), s.Exit(s.Scale(0.6), s.Opacity(0)),
	ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond},
		Colors: true, Opacity: true, Pose: true, Position: true}))

// RecentColors shows colors newest first; a new one slides in.
func RecentColors[V ui.ListValue[s.Color]](label string, colors V, value *ui.Signal[s.Color], o RecentColorsOptions) ui.Element {
	if o.Max == 0 {
		o.Max = 8
	}
	if label == "" || value == nil || o.Max < 1 {
		panic("color: RecentColors needs a label, a color and Max >= 1")
	}
	list := followAll(colors)
	if list == nil {
		panic(fmt.Sprintf("color: RecentColors %q requires non-nil colors", label))
	}
	def(&o.Empty, "No recent colors")
	recent := func() []recentKey {
		all := list.Get()
		keys := make([]recentKey, min(len(all), o.Max))
		for i := range keys {
			keys[i] = recentKey{all[i], i - slices.Index(all, all[i])}
		}
		return keys
	}
	root := ui.Row().BaseStyle(row, s.Gap(6), s.MinHeight(32)).Style(start).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		ui.Show(func() bool { return len(list.Get()) == 0 }, func() { kit.Muted(o.Empty).Style(kit.Enter) })
		ui.For(recent, func(k recentKey) recentKey { return k }, func(k recentKey) {
			pick(follow(k.col), value, func() {
				root.SetChanged()
				kit.Log("RecentColors", "picked", "index", slices.Index(recent(), k))
			}).BaseStyle(ringBase, s.Size(32, 32)).Style(sliding)
		})
	})
}
