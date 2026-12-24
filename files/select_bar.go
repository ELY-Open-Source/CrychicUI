package files

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SelectAction is a bulk selection action.
type SelectAction uint8

// Bulk actions.
const (
	SelectNone SelectAction = iota
	SelectDownload
	SelectDelete
	SelectClear
)

// SelectBarOptions word the bar; Format takes the count.
type SelectBarOptions struct {
	Format, Download, Delete, Clear string
}

var (
	selectLook = s.Of(s.AlignSelf(s.Center), round, s.Background(s.Palette.Inverse), s.TextColor(s.Palette.InverseText),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.06)}))
	bulkLook = s.Of(round, s.Hover(s.Background(s.Palette.InverseText.Alpha(0.12))))
)

// SelectBar is a selection count with actions; cue Tap.
func SelectBar[N ui.FloatValue](count N, onAction func(SelectAction), o SelectBarOptions) ui.Element {
	const bad = "files: SelectBar needs a positive count and a known action, got %d"
	if kit.IsNil(count) {
		panic(fmt.Sprintf(bad, 0))
	}
	read := number(count)
	n := ui.NewMemo(func() int {
		v := int(read())
		if v <= 0 {
			panic(fmt.Sprintf(bad, v))
		}
		return v
	})
	n.Peek()
	if onAction == nil {
		panic("files: SelectBar requires non-nil onAction")
	}
	def(&o.Format, "%d selected")
	def(&o.Download, "Download")
	def(&o.Delete, "Delete")
	def(&o.Clear, "Clear")
	words := func() string { return fmt.Sprintf(o.Format, n.Get()) }
	root := ui.Box().BaseStyle(across, s.Gap(4), s.Padding(4, 4, 4, 8)).Style(selectLook).FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Label(words)
	danger := mixed(s.Palette.Danger, s.Palette.InverseText, func() float32 { return 0.25 })
	return kit.Arrive(root, kit.From{Y: 16, Scale: 0.96, Fade: 1}, 0).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8), s.Padding(0, 8, 0, 0)).Children(func() {
			mark("square-check", 16, s.TextColor(s.Palette.Accent))
			kit.Numeric(words).Style(s.FontSize(kit.Rem(0.85)), bold, whole)
		})
		ui.Box().BaseStyle(s.Height(20)).Style(s.Width(1), s.Background(s.Palette.InverseText.Alpha(0.2)))
		for _, it := range []struct {
			name, glyph string
			action      SelectAction
			ink         func() s.Color
		}{{o.Download, "download", SelectDownload, fixed(s.Palette.InverseText)}, {o.Delete, "trash-2", SelectDelete, danger},
			{o.Clear, "x", SelectClear, fixed(s.Palette.InverseText)}} {
			b := kit.Press(ui.ButtonBase().Label(it.name).BaseStyle(line, s.Gap(6), s.Padding(6, 10)).Style(bulkLook, s.TextColor(it.ink)))
			b.OnClick(func() {
				sound.Play(sound.Tap)
				kit.Log("SelectBar", "action", "action", int(it.action), "count", n.Peek())
				onAction(it.action)
			}).Children(func() {
				mark(it.glyph, 14)
				text(it.name, 0.8, whole)
			})
		}
	})
}
