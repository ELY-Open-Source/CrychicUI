package layout

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PageHeaderOptions tune a PageHeader.
type PageHeaderOptions struct {
	// Subtitle follows; nil or empty shows none.
	Subtitle func() string
	// Actions fill the header's end when set.
	Actions func()
}

// PageHeader shows a title, subtitle and actions; title slides in.
func PageHeader[V ui.StringValue](title V, o PageHeaderOptions) ui.Element {
	need("PageHeader", "title", title)
	return ui.Box().BaseStyle(rowed, s.Gap(16), s.Padding(16, 0)).Style(s.Width(s.Fill)).Children(func() {
		ui.Column().BaseStyle(s.Gap(4)).Style(equal).Children(func() {
			head := ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(kit.Rem(1.6)))
			kit.Arrive(head, kit.From{X: -8, Fade: 1}, 0)
			if o.Subtitle != nil {
				ui.Show(func() bool { return o.Subtitle() != "" }, func() {
					kit.Arrive(kit.Muted(o.Subtitle), kit.From{X: -8, Fade: 1}, 60*time.Millisecond)
				})
			}
		})
		if o.Actions != nil {
			ui.Box().BaseStyle(rowed, s.Gap(8)).Children(o.Actions)
		}
	})
}
