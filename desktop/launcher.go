package desktop

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LaunchApp is an app in the grid; its ID lasts.
type LaunchApp struct{ ID, Name, Icon, Category string }

func launchID(a LaunchApp) string { return a.ID }

// LauncherOptions word the search.
type LauncherOptions struct{ Placeholder, Empty string }

var (
	launchBase  = s.Of(middle, s.Padding(8, 4))
	seekBase    = s.Of(across, s.Gap(8), s.Padding(8, 12))
	launchGrid  = s.Of(filled, s.Columns(s.Repeat(4, s.Fr(1))))
	launcherPad = s.Of(s.Gap(16), s.Padding(20))
)

// Launcher is an app grid filtered by query; cue Select.
func Launcher[V ui.ListValue[LaunchApp]](apps V, query, picked *ui.Signal[string], o LauncherOptions) ui.Element {
	def(&o.Placeholder, "Search apps")
	def(&o.Empty, "No apps match")
	if query == nil || picked == nil {
		panic("desktop: Launcher needs a query and a picked app")
	}
	read := listed("Launcher", "apps", apps, func(all []LaunchApp) {
		for _, a := range all {
			if a.Icon == "" {
				panic(fmt.Sprintf("desktop: Launcher app %q needs an icon", a.Name))
			}
		}
		unique("Launcher", column(all, func(a LaunchApp) string { return a.Name }))
		unique("Launcher", column(all, launchID))
	})
	found := ui.NewMemoFunc(func() (shown []LaunchApp) {
		q := strings.TrimSpace(query.Get())
		for _, a := range read() {
			name, _ := kit.IndexFold(a.Name, q)
			category, _ := kit.IndexFold(a.Category, q)
			if q == "" || name >= 0 || category >= 0 {
				shown = append(shown, a)
			}
		}
		return shown
	}, nil)
	root := window(launcherPad).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Box().BaseStyle(seekBase).Style(filled, pill, bar, framed, s.BorderColor(s.Palette.SurfaceHover)).Children(func() {
			glyph("search", 16).Style(muted)
			search(root, "Launcher", o.Placeholder, query, 0.86)
		})
		ui.Show(func() bool { return len(found.Get()) == 0 }, func() { empty("search-x", o.Empty) }, func() {
			ui.Box().BaseStyle(s.Gap(8)).Style(launchGrid).Children(func() {
				stagger := kit.Stagger()
				each(found.Get, launchID, func(id string, app func() LaunchApp) {
					stagger(launchTile(app, func() bool { return picked.Get() == id })).OnClick(func() {
						if picked.Peek() == id {
							return
						}
						picked.Set(id)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Launcher", "picked")
					})
				})
			})
		})
	})
}

func launchTile(app func() LaunchApp, on func() bool) ui.Element {
	name := func() string { return app().Name }
	b := kit.Press(ui.ButtonBase().BaseStyle(launchBase).Label(name).Checked(on).
		Style(rounded(1.5), hovers(s.Palette.SurfaceHover, 1), checks))
	return b.Children(func() {
		ui.Column().BaseStyle(centered, s.Gap(6)).Style(s.MinWidth(0)).Children(func() {
			tile(func() string { return app().Icon }, s.Palette.Accent, 12).Style(rounded(2))
			ui.Text(name).BaseStyle(s.MaxWidth(88)).Style(rem(0.74), single, center)
		})
	})
}
