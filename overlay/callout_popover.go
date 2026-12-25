package overlay

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CalloutPopover is a popover edged in a tone.
func CalloutPopover[B ui.StringValue](anchor ui.Element, open *ui.Signal[bool], tone feedback.Tone, title string, text B) ui.Element {
	if open == nil || title == "" {
		panic(fmt.Sprintf("overlay: CalloutPopover %q needs open", title))
	}
	nonNil("CalloutPopover", "anchor", anchor)
	nonNil("CalloutPopover", "text", text)
	ink, name := toned(tone)
	read := str(text)
	moved(open.Get, "CalloutPopover", sound.Open)
	ui.PopoverBase(anchor, bound(open, func() { anchor.SetChanged() }), func(panel ui.Element) {
		pop(panel, 0.92, s.Direction(s.Horizontal), s.Width(304)).Role(ui.RoleGroup).Label(title).Style(s.Overflow(s.Clip))
		enter(panel)
		kit.Arrive(ui.Box().BaseStyle(s.Width(4), s.NoShrink(true)).Style(s.Background(ink)), kit.From{Fade: 1}, 120*time.Millisecond)
		ui.Column().BaseStyle(s.Padding(12, 16), s.Gap(6)).Style(growing).Children(func() {
			ui.Box().BaseStyle(line, s.Gap(8)).Children(func() {
				glyph(name).Style(s.TextColor(ink))
				ui.Text(title).Style(bold)
			})
			ui.Show(func() bool { return read() != "" }, func() { kit.Muted(text) })
		})
	}, below(8))
	return anchor
}
