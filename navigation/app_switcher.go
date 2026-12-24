package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	appsBase = s.Of(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(4))
	appTile  = s.Of(s.Direction(s.Vertical), s.Align(s.Center), s.Width(88), s.Gap(6), s.Padding(8))
	appLook  = s.Of(clear, s.Hover(lit), s.Focused(lit), s.Checked(tint))
	appOpen  = s.Of(center, s.Size(36, 36))
)

// AppSwitcher opens a grid of apps from an icon button.
func AppSwitcher(label string, apps []NavItem, picked *ui.Signal[string], open *ui.Signal[bool]) ui.Element {
	bad := fmt.Sprintf("navigation: AppSwitcher %q needs apps, a pick or -1, and open", label)
	if label == "" || len(apps) == 0 || picked == nil || open == nil {
		panic(bad)
	}
	for _, a := range apps {
		if a.Label == "" {
			panic(fmt.Sprintf("navigation: AppSwitcher %q apps need labels", label))
		}
		icon.Must(a.Icon)
	}
	kit.Unique(apps, navID, who("AppSwitcher", label))
	oneOrNone(bad, navIDs(apps), picked)
	m, size, r := dropdown("AppSwitcher", open), kit.Rem(0.8), kit.Radius(1)
	opening(m.Trigger.Tooltip(label).BaseStyle(appOpen), label, open.Get).Children(func() { glyph("grid-3x3") })
	popup(m, 0, func() {
		ui.Box().BaseStyle(appsBase).Children(func() {
			for i, a := range apps {
				tile := m.Item().Role(ui.RoleMenuItemRadio).Checked(func() bool { return picked.Get() == a.ID })
				kit.OnClick(kit.Press(tile.Label(a.Label).BaseStyle(appTile).Style(appLook, s.Radius(r))), sound.Select, func() {
					picked.Set(a.ID)
					kit.Log("AppSwitcher", "picked", "index", i)
				}).Children(func() {
					glyph(a.Icon)
					ui.Text(a.Label).Style(single, s.FontSize(size))
				})
			}
		})
	})
	return m.Trigger
}
