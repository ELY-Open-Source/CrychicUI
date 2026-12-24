package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Feature is one page of a WhatsNew.
type Feature struct{ ID, Icon, Title, Text string }

// WhatsNewOptions tune a WhatsNew.
type WhatsNewOptions struct {
	Back, Next, Done string
	// OnChange runs as the user turns the page.
	OnChange func()
	// OnClose runs as the user closes it, with Done too.
	OnClose func()
}

// WhatsNew pages through new features in a modal.
func WhatsNew(title string, features []Feature, page *ui.Signal[string], open *ui.Signal[bool], o WhatsNewOptions) {
	bad := fmt.Sprintf("overlay: WhatsNew %q needs features, a page and open", title)
	if title == "" || len(features) == 0 || page == nil || open == nil {
		panic(bad)
	}
	for _, f := range features {
		if f.Title == "" {
			panic(fmt.Sprintf("overlay: WhatsNew %q features need titles", title))
		}
		icon.Must(f.Icon)
	}
	ids := idsOf(features, func(f Feature) string { return f.ID })
	identified(fmt.Sprintf("overlay: WhatsNew %q", title), ids)
	oneOf(bad, ids, page, false)
	def(&o.Back, "Back")
	def(&o.Next, "Next")
	def(&o.Done, "Done")
	p := turning("WhatsNew", ids, page, sound.Swipe, o.OnChange)
	moved(open.Get, "WhatsNew")
	dialog(open, o.OnClose, title, 440, func() {
		kit.Muted(title).Style(bold, s.FontSize(kit.Rem(0.8)))
		kit.Slide(p.index, func(i int) {
			f := features[i]
			ui.Column().BaseStyle(s.Gap(8), s.Padding(8, 0)).Style(filled).Children(func() {
				badge(f.Icon, 48, s.Radius(kit.Radius(1)), atStart)
				ui.Text(f.Title).Style(bold, s.FontSize(kit.Rem(1.2)))
				kit.Muted(f.Text)
			})
		}).Style(filled)
		ui.Box().BaseStyle(line, s.Gap(8)).Style(filled).Children(func() {
			ui.Box().BaseStyle(line, s.Gap(6)).Style(growing).Children(func() {
				sized := ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Size: true})
				short, long := kit.Space(2), kit.Space(6)
				for i := range features {
					on := func() bool { return i == p.index() }
					ui.Box().BaseStyle(s.Height(8)).Style(sized, round, lit(on), s.Width(func() float32 {
						if on() {
							return long()
						}
						return short()
					}))
				}
			})
			p.buttons(o.Back, o.Next, func() { button.Solid(o.Done, closer(open, o.OnClose)) })
		})
	})
}
