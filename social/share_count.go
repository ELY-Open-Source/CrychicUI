package social

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShareCountOptions: One and Label format the grouped count.
type ShareCountOptions struct{ One, Label string }

// ShareCount rolls a share count.
func ShareCount(count func() int, o ShareCountOptions) ui.Element {
	needed(count, "ShareCount", "count")
	n := counted(count, "social: ShareCount must not be negative")
	def(&o.One, "%s share")
	def(&o.Label, "%s shares")
	number := numbers()
	format := pick(func() bool { return n.Get() == 1 }, o.One, o.Label)
	root := ui.Box().BaseStyle(across, s.Gap(8), s.Padding(4, 12, 4, 4)).Style(s.AlignSelf(s.Start), round, s.Background(s.Palette.Accent.Alpha(0.08)))
	return kit.Arrive(root, kit.From{Scale: 0.9, Fade: 1}, 0).Children(func() {
		ui.Box().BaseStyle(centered, s.Size(28)).Style(kept, round, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)).
			Children(func() { glyph("share-2", 14) })
		kit.Numeric(func() string { return fmt.Sprintf(format(), number(n.Get())) }).Style(size(0.85), bold, accented, kept)
	})
}
