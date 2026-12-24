package desktop

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	spacesBase = s.Of(across, s.Gap(8), s.Padding(6, 10))
	spaceBase  = s.Of(middle, s.Padding(4, 0))
	spaceDot   = s.Of(pill, s.Background(s.Palette.TextMuted.Alpha(0.4)), s.GroupHover(s.Background(s.Palette.TextMuted.Alpha(0.8))),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Size: true}))
	spaceOn = s.Of(s.Background(s.Palette.Accent), s.GroupHover(s.Background(s.Palette.Accent)))
)

// Spaces are workspace dots; the current one widens; cue Select.
func Spaces[V ui.ListValue[string]](names V, current *ui.Signal[string]) ui.Element {
	bad := func(n int) string {
		return fmt.Sprintf("desktop: Spaces needs workspaces and a current one, got %d", n)
	}
	read := listed("Spaces", "names", names, func(all []string) { unique("Spaces", all) })
	if current == nil {
		panic(bad(len(ui.Untrack(read))))
	}
	ui.Effect(func() {
		if all := read(); !slices.Contains(all, current.Get()) {
			panic(bad(len(all)))
		}
	})
	root := ui.Box().BaseStyle(spacesBase).Style(pill, bar, edged).Role(ui.RoleTabList)
	kit.Arrive(root, kit.From{Scale: 0.9, Fade: 1}, 0)
	return root.Children(func() {
		ui.Row().BaseStyle(across, s.Gap(4)).Children(func() {
			ui.For(read, same, func(name string) {
				on := func() bool { return current.Get() == name }
				narrow, wide := kit.Space(2.5), kit.Space(8)
				ui.ButtonBase().BaseStyle(spaceBase).Label(name).Role(ui.RoleTab).Checked(on).Group().OnClick(func() {
					if current.Peek() == name {
						return
					}
					current.Set(name)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Spaces", "current", "index", slices.Index(ui.Untrack(read), name))
				}).Children(func() {
					ui.Box().BaseStyle(s.Height(10)).Style(spaceDot, s.When(on, spaceOn), s.Width(func() float32 {
						if on() {
							return wide()
						}
						return narrow()
					}))
				})
			})
		})
		ui.DynamicOn(current.Get, func(name string) {
			kit.Arrive(ui.Text(name).BaseStyle(s.MaxWidth(144)).Style(rem(0.74), bold, hugging), kit.From{X: 4, Fade: 1}, 0)
		})
	})
}
