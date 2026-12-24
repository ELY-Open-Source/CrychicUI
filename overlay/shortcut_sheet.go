package overlay

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Shortcut is an action and the keys that run it.
type Shortcut struct {
	Label string
	Keys  []string
}

// ShortcutGroup is a titled group of shortcuts.
type ShortcutGroup struct {
	Title     string
	Shortcuts []Shortcut
}

// ShortcutSheetOptions tune a ShortcutSheet.
type ShortcutSheetOptions struct {
	// Close names the close button.
	Close string
	// OnClose runs as the user closes it.
	OnClose func()
}

// ShortcutSheet lists shortcuts by group in a dialog.
func ShortcutSheet(title string, groups []ShortcutGroup, open *ui.Signal[bool], o ShortcutSheetOptions) {
	if title == "" || len(groups) == 0 || open == nil {
		panic(fmt.Sprintf("overlay: ShortcutSheet %q needs groups and open", title))
	}
	for _, g := range groups {
		if g.Title == "" || len(g.Shortcuts) == 0 {
			panic(fmt.Sprintf("overlay: ShortcutSheet %q groups need titles and shortcuts", title))
		}
		for _, k := range g.Shortcuts {
			if k.Label == "" || len(k.Keys) == 0 {
				panic(fmt.Sprintf("overlay: ShortcutSheet %q shortcuts need labels and keys", title))
			}
		}
	}
	def(&o.Close, "Close")
	moved(open.Get, "ShortcutSheet", sound.Open, sound.Close)
	dialog(open, o.OnClose, title, 600, func() {
		heading(title, o.Close, closer(open, o.OnClose))
		list := ui.Column().BaseStyle(s.MaxHeight(440)).Style(filled, s.Overflow(s.Scroll), s.Radius(kit.Radius(1)))
		// Focusable, so that the keyboard scrolls it.
		list.Role(ui.RoleGroup).Label(title).Focusable().FocusRingOffset(-2).Children(func() {
			ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(24), s.NoShrink(true)).Style(filled).Children(func() {
				for i, g := range groups {
					col := ui.Column().BaseStyle(s.Width(240), s.Gap(8))
					kit.Arrive(col, kit.From{Y: 8, Fade: 1}, time.Duration(i)*40*time.Millisecond).Children(func() { shortcuts(g) })
				}
			})
		})
	})
}

func shortcuts(g ShortcutGroup) {
	kit.Muted(g.Title).Style(bold, s.FontSize(kit.Rem(0.75)))
	for _, k := range g.Shortcuts {
		ui.Box().BaseStyle(line, s.Gap(8)).Style(filled).Children(func() {
			ui.Text(k.Label).Style(growing)
			ui.Box().BaseStyle(line, s.Gap(4)).Children(func() {
				for _, key := range k.Keys {
					typography.Kbd(key, false)
				}
			})
		})
	}
}
