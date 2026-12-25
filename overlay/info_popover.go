package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InfoPopover is an "i" button opening a short text.
func InfoPopover[B ui.StringValue](label string, text B, open *ui.Signal[bool]) ui.Element {
	if label == "" || blank(text) || open == nil {
		panic(fmt.Sprintf("overlay: InfoPopover %q needs text and open", label))
	}
	moved(open.Get, "InfoPopover", sound.Open)
	root := ui.Box().Style(atStart)
	changed := func() { root.SetChanged() }
	return root.Children(func() {
		b := square(label, 28).Style(hovered, round, s.When(open, s.Background(s.Palette.SurfaceHover))).OnClick(func() {
			open.Set(!open.Peek())
			changed()
		}).Children(func() {
			glyph("info").Style(snappy, s.TextColor(s.Palette.TextMuted), s.When(open, s.TextColor(s.Palette.Accent)))
		})
		ui.PopoverBase(b, bound(open, changed), func(panel ui.Element) {
			pop(panel, 0.95, s.MaxWidth(256), s.Padding(12))
			// Its text names it; the button keeps the label.
			panel.LabelledBy(ui.Text(text))
			enter(panel)
		}, below(6))
	})
}
