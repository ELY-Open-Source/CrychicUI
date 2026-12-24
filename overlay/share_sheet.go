package overlay

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShareTarget is a label and Lucide icon.
type ShareTarget struct{ ID, Label, Icon string }

// ShareSheetOptions tune a ShareSheet.
type ShareSheetOptions struct {
	Copy, Copied string
	// OnCopy runs as the user copies the link.
	OnCopy func()
	// OnAction runs with the ID of the target chosen.
	OnAction func(id string)
	// OnClose runs as the user closes it without sharing.
	OnClose func()
}

// ShareSheet offers targets and a link to copy.
func ShareSheet(title, link string, targets []ShareTarget, chosen *ui.Signal[string], open *ui.Signal[bool], o ShareSheetOptions) {
	bad := fmt.Sprintf("overlay: ShareSheet %q needs a link, targets, a choice or -1, and open", title)
	if title == "" || link == "" || len(targets) == 0 || chosen == nil || open == nil {
		panic(bad)
	}
	for _, t := range targets {
		if t.Label == "" {
			panic(fmt.Sprintf("overlay: ShareSheet %q targets need labels", title))
		}
		icon.Must(t.Icon)
	}
	ids := idsOf(targets, func(t ShareTarget) string { return t.ID })
	identified(fmt.Sprintf("overlay: ShareSheet %q", title), ids)
	oneOf(bad, ids, chosen, true)
	def(&o.Copy, "Copy link")
	def(&o.Copied, "Copied")
	c, copied, stop := ui.Current(), ui.NewSignal(false), func() {}
	ui.OnCleanup(func() { stop() })
	copyLink := func() {
		c.WriteClipboard(link)
		copied.Set(true)
		stop()
		stop = c.After(1500*time.Millisecond, func() { copied.Set(false) })
		sound.Play(sound.Pop)
		kit.Log("ShareSheet", "copied")
		call(o.OnCopy)
	}
	moved(open.Get, "ShareSheet")
	side(open, o.OnClose, title, bottom, rising, func() {
		ui.Text(title).Style(bold, s.FontSize(kit.Rem(1.1)))
		ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(12)).Style(filled).FocusGroup(ui.Horizontal).Children(func() {
			for i, t := range targets {
				b := kit.Press(ui.ButtonBase().BaseStyle(s.Align(s.Center), s.Gap(6), s.Width(72), s.Padding(4)).Label(t.Label))
				b.Style(hovered, s.Radius(kit.Radius(1))).OnClick(func() {
					chosen.Set(t.ID)
					open.Set(false)
					sound.Play(sound.Pop)
					kit.Log("ShareSheet", "shared", "index", i)
					tell(o.OnAction, t.ID)
				}).Children(func() {
					badge(t.Icon, 48, round)
					ui.Text(t.Label).Style(single, s.FontSize(kit.Rem(0.8)))
				})
			}
		})
		ui.Box().BaseStyle(line, s.Gap(8), s.Padding(4, 4, 4, 12)).Style(filled, edged, s.Radius(kit.Radius(1))).Children(func() {
			kit.Muted(link).Style(growing, single)
			kit.Press(ui.ButtonBase().BaseStyle(centered, s.Padding(6, 12)).Label(o.Copy)).Style(hovered, s.Radius(kit.Radius(1))).
				OnClick(copyLink).Children(func() {
				ui.Text(func() string {
					if copied.Get() {
						return o.Copied
					}
					return o.Copy
				}).ContentTransition(ui.ContentTransition{}).Style(single)
			})
		})
	})
}
