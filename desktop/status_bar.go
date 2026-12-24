package desktop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatusItem is a fact; Tone: muted, good, warning, bad.
type StatusItem struct {
	// ID stays the same for the life of a fact.
	ID, Icon, Text string
	Tone           int
}

func statusID(it StatusItem) string { return it.ID }

var (
	statusBase = s.Of(across, s.Gap(12), s.Padding(4, 12))
	statusLook = s.Of(filled, s.Wrap(true), bar, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
)

// StatusBar is a window's status bar, items left and right.
func StatusBar[L, R ui.ListValue[StatusItem]](left L, right R) ui.Element {
	check := func(all []StatusItem) {
		for _, it := range all {
			if blank(it.Text) || it.Tone < 0 || it.Tone > 3 {
				panic(fmt.Sprintf("desktop: StatusBar item %q needs text and tone 0 to 3", it.Text))
			}
		}
		unique("StatusBar", column(all, statusID))
	}
	start, end := listed("StatusBar", "left", left, check), listed("StatusBar", "right", right, check)
	root := ui.Box().BaseStyle(statusBase).Style(statusLook).Role(ui.RoleStatus)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		each(start, statusID, statusFact)
		ui.Box().Style(s.Grow(1))
		each(end, statusID, statusFact)
	})
}

// statusFact never shrinks; a full line wraps.
func statusFact(_ string, item func() StatusItem) {
	ink := func() s.Color {
		return [...]s.Color{s.Palette.TextMuted, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}[item().Tone]
	}
	ui.Row().BaseStyle(across, s.Gap(4)).Style(kept).Children(func() {
		ui.Show(func() bool { return item().Icon != "" }, func() {
			glyph(func() string { return item().Icon }, 12).Style(s.TextColor(ink))
		}, func() {
			ui.Box().BaseStyle(size(1.5, 1.5)).Style(kept, pill, s.Background(ink)).Hidden(func() bool { return item().Tone == 0 })
		})
		kit.Muted(func() string { return item().Text }).ContentTransition(fades).BaseStyle(s.MaxWidth(160)).Style(rem(0.7), hugging)
	})
}
