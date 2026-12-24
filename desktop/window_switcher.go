package desktop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SwitchWindow is an open window; its ID lasts.
type SwitchWindow struct{ ID, App, Title, Icon string }

func switchID(w SwitchWindow) string { return w.ID }

// WindowSwitcherOptions word the next button.
type WindowSwitcherOptions struct{ Next string }

var (
	switcherBase = s.Of(centered, s.Gap(12), s.Padding(12))
	switcherLook = s.Of(edged, floating(0.16), s.Background(s.Palette.SurfaceHover.Alpha(0.96)))
	switchLook   = s.Of(eased, s.BorderWidth(2), s.BorderColor(s.Palette.Accent.Alpha(0)), hovers(s.Palette.Border, 0.5), checks,
		s.Checked(s.BorderColor(s.Palette.Accent)))
	nextBase = s.Of(middle, s.Gap(6), s.Padding(4, 12))
	nextLook = s.Of(pill, edged, surfaces(s.Palette.Background, s.Palette.Border))
)

// WindowSwitcher is an alt-tab strip; next cycles; cue Tick.
func WindowSwitcher[V ui.ListValue[SwitchWindow]](windows V, current *ui.Signal[string], o WindowSwitcherOptions) ui.Element {
	def(&o.Next, "Next window")
	bad := func(n int) string {
		return fmt.Sprintf("desktop: WindowSwitcher needs windows and a current one, got %d", n)
	}
	read := listed("WindowSwitcher", "windows", windows, func(all []SwitchWindow) {
		for _, w := range all {
			if w.Icon == "" || w.App == "" {
				panic(fmt.Sprintf("desktop: WindowSwitcher window %q needs an app and an icon", w.Title))
			}
		}
		unique("WindowSwitcher", column(all, func(w SwitchWindow) string { return w.Title }))
		unique("WindowSwitcher", column(all, switchID))
	})
	if current == nil {
		panic(bad(len(ui.Untrack(read))))
	}
	at := func() int { return place(read(), switchID, current.Get()) }
	ui.Effect(func() {
		if at() < 0 {
			panic(bad(len(read())))
		}
	})
	root := ui.Column().BaseStyle(switcherBase).Style(switcherLook, rounded(2)).Role(ui.RoleGroup)
	kit.Arrive(root, kit.From{Scale: 0.95, Fade: 1}, 0)
	choose := func(id string) {
		current.Set(id)
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("WindowSwitcher", "current", "index", ui.Untrack(at))
	}
	return root.Children(func() {
		ui.ScrollView().BaseStyle(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.MaxWidth(480)).Children(func() {
			ui.Row().BaseStyle(across, s.Gap(8)).Children(func() {
				each(read, switchID, func(id string, w func() SwitchWindow) {
					switchTile(w, func() bool { return current.Get() == id }).OnClick(func() {
						if current.Peek() != id {
							choose(id)
						}
					})
				})
			})
		})
		ui.DynamicOn(func() string {
			w, _ := find(read(), switchID, current.Get())
			return w.Title
		}, func(title string) {
			kit.Arrive(kit.Muted(title).BaseStyle(s.MaxWidth(400)).Style(rem(0.78), single), kit.From{Y: 4, Fade: 1}, 0)
		})
		kit.Press(ui.ButtonBase().BaseStyle(nextBase).Label(o.Next).Style(nextLook).
			Disabled(func() bool { return len(read()) < 2 })).OnClick(func() {
			all := ui.Untrack(read)
			choose(all[(ui.Untrack(at)+1)%len(all)].ID)
		}).Children(func() {
			ui.Text(o.Next).BaseStyle(s.MaxWidth(160)).Style(rem(0.74), bold, hugging)
			glyph("arrow-right", 12)
		})
	})
}

func switchTile(w func() SwitchWindow, on func() bool) ui.Element {
	b := ui.ButtonBase().BaseStyle(middle, s.Padding(8)).Label(func() string { return w().Title }).Checked(on).Style(switchLook, rounded(1.5))
	return b.Children(func() {
		ui.Column().BaseStyle(centered, s.Gap(6)).Children(func() {
			thumb := ui.Box().BaseStyle(middle, size(22, 15)).Style(rounded(1), paper, edged)
			thumb.Draw(func(p *ui.Painter, r ui.Rect) {
				space := p.Theme().Space
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: space(2.5)}, s.Palette.SurfaceHover, 0)
				for k := range 3 {
					p.Fill(ui.Rect{X: r.X + space(2), Y: r.Y + space(4) + float32(k)*space(2), W: r.W * (0.7 - 0.15*float32(k)), H: space(0.75)},
						s.Palette.Border, 999)
				}
			}).Children(func() {
				tile(func() string { return w().Icon }, s.Palette.Accent, 8).Style(paper, edged)
			})
			ui.Text(func() string { return w().App }).BaseStyle(s.MaxWidth(88)).Style(rem(0.72), bold, single)
		})
	})
}
