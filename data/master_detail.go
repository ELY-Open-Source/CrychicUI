package data

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MasterDetailOptions tune a MasterDetail.
type MasterDetailOptions struct {
	// Empty shows while nothing is chosen.
	Empty string
}

// MasterDetail lists items beside the chosen one's detail.
func MasterDetail[V ui.ListValue[string]](label string, items V, chosen *ui.Signal[string], detail func(item string), o MasterDetailOptions) ui.Element {
	bad := who("MasterDetail", label) + " needs items, a choice or -1, and a detail"
	if label == "" || chosen == nil || detail == nil {
		panic(bad)
	}
	f := texts("MasterDetail", label, bad, items)
	if len(ui.Untrack(f.all)) == 0 {
		panic(bad)
	}
	one(bad, f, chosen)
	def(&o.Empty, "Choose an item")
	root := ui.Box().Style(filled, edge, rounded(1), s.Overflow(s.Clip), s.Direction(s.Horizontal), s.Align(s.Stretch)).
		Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		ui.Column().BaseStyle(s.Width(224), s.Padding(4), s.Gap(2)).Style(kept, s.Background(s.Palette.Surface)).
			Role(ui.RoleList).Label(label).FocusGroup(ui.Vertical).Children(func() {
			f.rows(func(it string) {
				on := func() bool { return chosen.Get() == it }
				kit.Press(ui.ButtonBase().BaseStyle(across, s.Padding(8, 12)).Label(it).Checked(on)).
					Style(filled, rounded(1), lights, s.When(on, s.Background(s.Palette.Accent.Alpha(0.14)))).
					OnClick(func() {
						choose(root, chosen, it, sound.Select, func() { kit.Log("MasterDetail", "chose", "index", f.index(it)) })
					}).Children(func() { ui.Text(it).Style(single) })
			})
		})
		ui.Box().BaseStyle(s.Padding(16)).Style(rest).Children(func() {
			ui.DynamicOn(chosen.Get, func(it string) {
				ui.Column().BaseStyle(s.Gap(8)).Style(filled, fading).Children(func() {
					if it == "" {
						kit.Muted(o.Empty)
						return
					}
					detail(it)
				})
			})
		})
	})
}
