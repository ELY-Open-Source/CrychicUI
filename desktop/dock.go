package desktop

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DockApp is a dock app; a positive Badge shows.
type DockApp struct {
	// ID stays the same for the life of an app.
	ID, Name, Icon string
	Running        bool
	Badge          int
}

func dockID(a DockApp) string { return a.ID }

var (
	dockBase  = s.Of(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(6), s.Padding(6))
	dockItem  = s.Of(s.Direction(s.Vertical), centered, s.Justify(s.Start), size(11, 13))
	badgeBase = s.Of(middle, size(5.5, 4))
	badgeLook = s.Of(s.Position(s.Absolute), pill, s.Background(s.Palette.Danger))
)

// Dock magnifies under the pointer; clicks report; cue Tap.
func Dock[V ui.ListValue[DockApp]](apps V, opened *ui.Signal[string]) ui.Element {
	const bad = "desktop: Dock needs apps and an opened name"
	if opened == nil {
		panic(bad)
	}
	read := listed("Dock", "apps", apps, func(all []DockApp) {
		for _, a := range all {
			if a.Icon == "" || a.Badge < 0 {
				panic(fmt.Sprintf("desktop: Dock app %q needs an icon and a badge of 0 or more", a.Name))
			}
		}
		unique("Dock", column(all, func(a DockApp) string { return a.Name }))
		unique("Dock", column(all, dockID))
		if len(all) == 0 {
			panic(bad)
		}
	})
	root := ui.Box().BaseStyle(dockBase).Style(raised, s.Radius(kit.Space(4))).Role(ui.RoleToolbar)
	kit.Arrive(root, kit.From{Y: 16, Fade: 1}, 0)
	hover := ui.NewSignal("")
	return root.Children(func() {
		each(read, dockID, func(id string, app func() DockApp) {
			up, bounce := pulse(180*time.Millisecond, false)
			step := kit.Space(3)
			scale := ui.AnimateTo(func() float32 {
				all := read()
				over := place(all, dockID, hover.Get())
				if over < 0 {
					return 1
				}
				switch place(all, dockID, id) - over {
				case 0:
					return 1.35
				case -1, 1:
					return 1.15
				}
				return 1
			}, ui.Snappy)
			lift := ui.AnimateTo(func() float32 { return -step() * unit(up.Get()) }, ui.Bouncy)
			b := ui.ButtonBase().BaseStyle(dockItem).Label(func() string { return app().Name }).
				Style(s.Origin(0.5, 1), ui.LivePose(ui.AnimatedPose{Scale: scale, Y: lift}))
			b.OnHover(func(in bool) {
				if in {
					hover.Set(id)
				} else if hover.Peek() == id {
					hover.Set("")
				}
			}).OnClick(func() {
				opened.Set(id)
				bounce()
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("Dock", "opened", "index", ui.Untrack(func() int { return place(read(), dockID, id) }))
			}).Children(func() { dockFace(app) })
		})
	})
}

func dockFace(app func() DockApp) {
	ui.Box().BaseStyle(size(11, 11)).Children(func() {
		tile(func() string { return app().Icon }, s.Palette.Accent, 11).Style(paper, edged, rounded(2))
		ui.Show(func() bool { return app().Badge > 0 }, func() {
			ui.Box().BaseStyle(badgeBase).Style(badgeLook, s.Right(kit.Space(-1.5)), s.Top(kit.Space(-1.5))).Children(func() {
				ui.Text(func() string { return strconv.Itoa(min(app().Badge, 99)) }).ContentTransition(fades).
					Style(rem(0.6), bold, s.TextColor(s.Palette.AccentText), hugging)
			})
		})
	})
	ui.Box().BaseStyle(size(1, 1), s.Margin(3, 0, 0, 0)).Style(pill, s.Background(s.Palette.Text.Alpha(0)),
		s.When(func() bool { return app().Running }, s.Background(s.Palette.Text.Alpha(0.6))))
}
