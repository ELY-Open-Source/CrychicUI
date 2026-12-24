package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	accountBase = s.Of(center, s.Padding(2))
	accountName = s.Padding(6, 12)
	halo        = s.Background(s.Palette.Accent.Alpha(0.3))
)

// AccountNav is an avatar opening an account menu.
func AccountNav(name string, image func() *ui.Bitmap, items []string, onPick func(item string), open *ui.Signal[bool]) ui.Element {
	if name == "" || len(items) == 0 || onPick == nil || open == nil {
		panic(fmt.Sprintf("navigation: AccountNav %q needs items, a pick or -1, and open", name))
	}
	kit.Unique(items, same, who("AccountNav", name))
	m := dropdown("AccountNav", open)
	kit.Press(m.Trigger.Label(name).Tooltip(name).BaseStyle(accountBase).
		Style(start, round, s.Background(s.Palette.Accent.Alpha(0)), s.Hover(halo), s.When(open, halo))).
		Children(func() { display.Avatar(name, image) })
	popup(m, 52, func() {
		ui.Text(name).BaseStyle(accountName).Style(bold, single)
		rule()
		for i, item := range items {
			linkRow(m, item, func() {
				onPick(item)
				kit.Log("AccountNav", "picked", "index", i)
			})
		}
	})
	return m.Trigger
}
