package files

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// flash is how long a rename glows.
const flash = 900 * time.Millisecond

var renameLook = s.Of(filled, smooth, edged, s.Background(s.Palette.Background))

// RenameRow edits a name in place and glows; cue Success.
func RenameRow(name *ui.Signal[string]) ui.Element {
	const bad = "files: RenameRow needs a bound nonempty name"
	blank := func(v string) bool { return strings.TrimSpace(v) == "" }
	if name == nil {
		panic(bad)
	}
	needs(func() bool { return !blank(name.Get()) }, bad)
	c, last := ui.Current(), name.Peek()
	ui.Watch(name.Get, func(now, _ string) { last = now })
	glow, stop := ui.NewSignal(false), func() {}
	ui.OnCleanup(func() { stop() })
	root := ui.Box().Group().BaseStyle(across, s.Gap(10), s.Padding(8, 12)).
		Style(renameLook, s.Radius(kit.Radius(1)), s.When(glow, s.Background(s.Palette.Success.Alpha(0.14))))
	return root.Children(func() {
		fileTile(func() FileItem { return FileItem{Name: name.Get()} }, kit.Space(8))
		ui.EditableText(name).Label(name).Style(grown).OnChange(func() {
			if blank(name.Peek()) {
				name.Set(last)
				kit.Log("RenameRow", "empty rejected")
				return
			}
			glow.Set(true)
			stop()
			stop = c.After(flash, func() { glow.Set(false) })
			root.SetChanged()
			sound.Play(sound.Success)
			kit.Log("RenameRow", "renamed", "runes", utf8.RuneCountInString(name.Peek()))
		})
		mark("pencil", 14, snappy, s.TextColor(s.Palette.TextMuted), s.Opacity(0.4), s.GroupHover(s.Opacity(1)))
	})
}
