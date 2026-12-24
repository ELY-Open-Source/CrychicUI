package files

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StarredOptions name the star toggles.
type StarredOptions struct{ Star, Unstar string }

var starLook = s.Of(round, s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover)),
	s.Checked(s.TextColor(s.Palette.Warning), s.Background(s.Palette.Warning.Alpha(0.14))))

// Starred lists files with popping star toggles; cue Toggle.
func Starred[V ui.ListValue[FileItem]](label string, list V, starred *ui.Signal[[]string], o StarredOptions) ui.Element {
	all := filed("Starred", label, list)
	subset(all, starred, fmt.Sprintf("files: Starred %q needs one flag per file", label))
	def(&o.Star, "Star")
	def(&o.Unstar, "Unstar")
	root, stagger := card().Role(ui.RoleList).Label(label), kit.Stagger()
	return root.Children(func() {
		kit.CardHead("star", label, func() {
			kit.Numeric(func() string { return strconv.Itoa(len(starred.Get())) }).Style(s.FontSize(kit.Rem(0.75)), s.TextColor(s.Palette.Warning), bold)
		})
		ui.Column().BaseStyle(s.Padding(4)).Style(filled).Children(func() {
			rows(all, func(id string, now *ui.Memo[FileItem]) {
				row := ui.Box().BaseStyle(across, s.Gap(10), s.Padding(4, 4, 4, 8)).Style(filled, s.Radius(kit.Radius(1)))
				stagger(row).Children(func() {
					fileTile(now.Get, kit.Space(7))
					ui.Column().Style(grown).Children(func() {
						text(func() string { return now.Get().Name }, 0.85, filled, single)
						folderLine(now.Get, 0.7)
					})
					on := func() bool { return slices.Contains(starred.Get(), id) }
					name := func() string {
						if on() {
							return o.Unstar + " " + now.Get().Name
						}
						return o.Star + " " + now.Get().Name
					}
					b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Checked(on).BaseStyle(center, s.Size(32, 32)).Style(starLook))
					pop := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
					flip(root, b, starred, id, func(on bool) {
						kit.Log("Starred", "toggled", "index", all.Peek().place(id), "starred", on)
					}).Children(func() {
						mark("star", 16, s.Scale(func() float32 { return 1 + 0.15*pop.Get()*(1-pop.Get())*4 }))
					})
				})
			})
		})
	})
}
