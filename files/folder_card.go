package files

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FolderCardOptions word the item count, "%d" taking it.
type FolderCardOptions struct{ Item, Items string }

var folderLook = s.Of(filled, s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
	s.Hover(s.Background(s.Palette.SurfaceHover)), s.Checked(s.BorderColor(s.Palette.Warning)))

// FolderCard opens a folder showing its item count; cue Open.
func FolderCard[N ui.FloatValue](name string, count N, opened *ui.Signal[bool], o FolderCardOptions) ui.Element {
	bad := fmt.Sprintf("files: FolderCard %q needs a name, count and state", name)
	if name == "" || kit.IsNil(count) || opened == nil {
		panic(bad)
	}
	n := checked(number(count), func(v float64) bool { return v >= 0 }, bad)
	def(&o.Item, "%d item")
	def(&o.Items, "%d items")
	root := ui.ButtonBase().Label(name).Checked(opened).Group().BaseStyle(line, s.Gap(12), s.Padding(12)).Style(folderLook, s.Radius(kit.Radius(1)))
	pick(root, root, opened, true, sound.Open, func() { kit.Log("FolderCard", "opened", "items", int(n.Peek())) })
	return kit.Arrive(kit.Lift(kit.Press(root)), kit.From{Y: 8, Fade: 1}, 0).Children(func() {
		ui.Box().BaseStyle(center, s.Size(44, 44)).Style(s.Radius(kit.Radius(1)), s.Background(s.Palette.Warning.Alpha(0.14)), s.TextColor(s.Palette.Warning)).
			Children(func() { swap(folderGlyph(opened.Get), 22) })
		ui.Column().BaseStyle(s.Gap(2)).Style(grown).Children(func() {
			ui.Text(name).Style(bold, filled, single)
			muted(func() string {
				if n.Get() == 1 {
					return fmt.Sprintf(o.Item, 1)
				}
				return fmt.Sprintf(o.Items, int(n.Get()))
			}, 0.8)
		})
		mark("chevron-right", 16, snappy, s.TextColor(s.Palette.TextMuted), s.GroupHover(s.X(4)))
	})
}

// folderGlyph is a folder, open while on.
func folderGlyph(on func() bool) func() string {
	return func() string {
		if on() {
			return "folder-open"
		}
		return "folder"
	}
}
