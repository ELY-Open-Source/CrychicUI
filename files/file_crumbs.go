package files

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileCrumbsOptions name the crumb menu action.
type FileCrumbsOptions struct{ Open string }

var menuCrumbLook = s.Of(s.Hover(s.Background(s.Palette.SurfaceHover)), s.Checked(s.Background(s.Palette.Accent.Alpha(0.1))))

// FileCrumbs shows path crumbs with folder menus; cue Open.
func FileCrumbs[V ui.ListValue[string]](label string, parts V, at *ui.Signal[int], o FileCrumbsOptions) ui.Element {
	path := crumbs("FileCrumbs", label, parts, at)
	def(&o.Open, "Open")
	root, stagger := ui.Box().BaseStyle(crumbsBase).Style(filled).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label), kit.Stagger()
	return root.Children(func() {
		ui.For(path, func(c crumb) string { return c.key }, func(c crumb) {
			ui.Box().BaseStyle(line, s.Gap(2)).Children(func() {
				chevron(c.depth)
				on := is(at, c.depth)
				b := ui.ButtonBase().Label(c.name).Checked(on).Group().BaseStyle(crumbBase, s.Padding(4, 6)).Style(menuCrumbLook, s.Radius(kit.Radius(1)))
				stagger(kit.Press(b)).Children(func() {
					mark("folder", 14, s.TextColor(s.Palette.Warning))
					text(c.name, 0.85, whole, single, s.When(on, bold)).BaseStyle(s.MaxWidth(144))
					mark("chevron-down", 12, snappy, s.TextColor(s.Palette.TextMuted), s.Opacity(0.4), s.GroupHover(s.Opacity(1)))
				}).Menu(func(m *ui.Menu) {
					m.Item(o.Open).OnClick(func() {
						if at.Peek() == c.depth {
							return
						}
						at.Set(c.depth)
						root.SetChanged()
						sound.Play(sound.Open)
						kit.Log("FileCrumbs", "opened", "depth", c.depth)
					})
				})
			})
		})
	})
}
