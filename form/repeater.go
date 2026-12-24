package form

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RepeaterOptions tune a Repeater.
type RepeaterOptions struct {
	// Add is button copy; Remove formats the group number in.
	Add, Remove string
}

// Repeater adds and removes groups of fields, one per item.
func Repeater[T comparable](items *ui.Signal[[]T], group func(i func() int, item *ui.Signal[T]), o RepeaterOptions) ui.Element {
	if items == nil || group == nil {
		panic("form: Repeater needs items and a group")
	}
	def(&o.Add, "Add another")
	def(&o.Remove, "Remove group %d")
	root, list := stack(s.Gap(12)), rowsOf(whole(items))
	return root.Children(func() {
		list.each(func(key int, at func() int, item cell[T]) {
			own := ui.NewSignal(ui.Untrack(item.get))
			box := ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(12), s.Padding(16)).
				Style(filled, sliding, s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			box.Children(func() {
				ui.Column().BaseStyle(s.Gap(12)).Style(share).Children(func() { group(at, own) })
				cross(func() string { return fmt.Sprintf(o.Remove, at()+1) }, func() {
					list.drop(key)
					root.SetChanged()
					kit.Log("Repeater", "remove", "count", list.count())
				})
			})
			given := true // own's next change comes from items
			ui.Watch(item.get, func(v, _ T) {
				if v != own.Peek() {
					given = true
					own.Set(v)
				}
			})
			ui.Watch(own.Get, func(v, _ T) {
				if given {
					given = false
					return
				}
				item.set(v)
				root.SetChanged()
			})
		})
		plain(o.Add, sound.Pop, func() {
			var zero T
			list.add(zero)
			root.SetChanged()
			kit.Log("Repeater", "add", "count", list.count())
		}).Style(s.AlignSelf(s.Start))
	})
}
