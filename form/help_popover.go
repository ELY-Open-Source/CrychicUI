package form

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HelpPopoverOptions tune a HelpPopover.
type HelpPopoverOptions struct {
	// OnClick runs as the button opens or closes the help.
	OnClick func()
}

// HelpPopover is a "?" button opening help in a popover.
func HelpPopover(label, help string, o HelpPopoverOptions) ui.Element {
	if label == "" || help == "" {
		panic("form: HelpPopover needs a label and help")
	}
	open := ui.NewSignal(false)
	b := kit.Press(ui.ButtonBase().Label(label).BaseStyle(centered, s.Size(24, 24))).
		Style(s.Radius(999), s.TextColor(s.Palette.TextMuted), s.Hover(s.TextColor(s.Palette.Accent)),
			s.When(open, s.TextColor(s.Palette.Accent)))
	b.OnClick(func() {
		open.Set(!open.Peek())
		if open.Peek() {
			sound.Play(sound.Open)
			kit.Log("HelpPopover", "open")
		}
		if o.OnClick != nil {
			o.OnClick()
		}
	}).Children(func() { ui.Icon(icon.Must("circle-question-mark")).Style(small) })
	ui.Popover(b, open, func(p ui.Element) {
		// A hidden text names it, unseen by Find.
		p.LabelledBy(ui.Text(label).Hidden(true)).TabStop(false).AutoFocus(ui.FocusOptions{NoRing: true})
		ui.Text(help).Style(s.MaxWidth(kit.Rem(18)))
	})
	return b
}
