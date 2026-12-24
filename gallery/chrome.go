package gallery

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var modes = []string{"System", "Light", "Dark"}

// BaseStyle drops a Row's own, so bars repeat it.
var (
	bar     = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12))
	bold    = s.FontWeight(s.Bold)
	fixed16 = s.Size(16, 16)
	rowLook = s.Of(s.Width(s.Fill), s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
)

func (a *App) topBar() {
	on := ui.NewSignal(sound.Enabled())
	ui.Row().BaseStyle(bar, s.Padding(8, 16)).Style(s.Width(s.Fill)).Children(func() {
		ui.Text("CrychicUI").Style(bold, s.FontSize(kit.Rem(1.15)))
		ui.Spacer()
		ui.SearchField(a.query).Label("Search components").Style(s.Width(240))
		ui.Segmented(a.mode, modes...).Label("Appearance").OnChange(func() {
			slog.Debug("crychic: gallery appearance", "mode", modes[a.mode.Peek()])
		})
		ui.Icon(func() *ui.SVG {
			if on.Get() {
				return icon.Must("volume-2")
			}
			return icon.Must("volume-x")
		}).Style(fixed16)
		ui.Switch(on, "").Label("Sound").OnChange(func() {
			sound.SetEnabled(on.Peek())
			slog.Debug("crychic: gallery sound", "on", on.Peek())
		})
	})
}

// sidebarPath is the sidebar item that path belongs to.
func sidebarPath(path string) string {
	if parts := strings.Split(path, "/"); len(parts) > 2 && parts[1] == "c" {
		return "/c/" + parts[2]
	}
	return "/"
}

func (a *App) sidebar() {
	at := ui.NewSignal("")
	ui.Watch(func() string { return sidebarPath(a.router.Path()) }, func(v, _ string) { at.Set(v) })
	ui.Sidebar(at, func() {
		ui.SidebarItem("/", icon.Must("house"), "Home")
		ui.SidebarSection("Components", nil, func() {
			for _, k := range Categories {
				ui.SidebarItem("/c/"+k.Key, icon.Must(k.Icon), k.Name).Children(func() {
					ui.Badge(fmt.Sprint(len(inCategory(k.Key))))
				})
			}
		})
	}).Style(s.Width(220)).OnChange(func() { a.Go(at.Peek()) })
}

func (a *App) statusBar() {
	c := ui.Current()
	cues := ui.NewSignal(recentCues(8))
	ui.OnCleanup(sound.OnPlay(func() {
		c.Post(func() { cues.Set(recentCues(8)) })
	}))
	ui.Row().BaseStyle(bar, s.Padding(6, 16)).Style(s.Width(s.Fill)).Children(func() {
		kit.Muted("Log")
		ui.Text(func() string { return strings.Join(a.events.Get(), "  ·  ") }).Style(s.MaxLines(1), s.Grow(1), s.Shrink(1))
		kit.Muted("Cues")
		ui.Text(cues).Style(s.MaxLines(1))
	})
}

// recentCues names the last n cues.
func recentCues(n int) string {
	var out []string
	r := sound.Recent()
	for _, q := range r[max(0, len(r)-n):] {
		out = append(out, q.String())
	}
	return strings.Join(out, " ")
}

func (a *App) results() {
	found := ui.NewMemoFunc(func() []*Entry { return matches(a.query.Get()) }, nil)
	ui.ScrollView().Style(s.Grow(1)).Children(func() {
		ui.Column().BaseStyle(s.Gap(4), s.Padding(24)).Style(s.Width(s.Fill)).Children(func() {
			ui.Text(func() string { return fmt.Sprintf("%d results", len(found.Get())) }).Style(bold)
			ui.For(found, func(e *Entry) int { return e.ID }, func(e *Entry) { a.entryRow(*e) })
		})
	})
}

func (a *App) entryRow(e Entry) {
	ui.Row().BaseStyle(bar, s.Padding(8, 12)).Style(rowLook, s.Radius(kit.Radius(1))).
		Role(ui.RoleButton).Focusable().Label(e.Name).OnClick(func() { a.Go(e.Path()) }).Children(func() {
		kit.Muted(fmt.Sprintf("%04d", e.ID)).Style(s.Width(kit.Rem(3)))
		ui.Text(e.Name).Style(bold, s.Width(kit.Rem(12)))
		kit.Muted(e.Summary).Style(s.MaxLines(1), s.Grow(1), s.Shrink(1))
	})
}
