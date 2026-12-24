package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	idCardBase = s.Of(s.Gap(12), s.Padding(16))
	idHeadBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12))
)

// IDCard pairs an avatar and name with field rows.
func IDCard[N ui.StringValue, V ui.ListValue[KeyValuePair]](name N, image func() *ui.Bitmap, fields V) ui.Element {
	if empty[KeyValuePair](fields) {
		panic("display: IDCard needs fields")
	}
	who := text(name, "IDCard", "name")
	all := follow(named("IDCard", ui.Untrack(who)), fields, KeyValuePair.id)
	root := kit.Card().BaseStyle(idCardBase).Style(s.Width(s.Fill))
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
		ui.Box().BaseStyle(idHeadBase).Children(func() {
			avatarCircle(who, image, 40)
			ui.Text(who).Style(s.FontWeight(s.Bold), s.FontSize(kit.Rem(1.25)))
		})
		ui.Column().BaseStyle(s.Gap(8)).Children(func() {
			rows(all, func(_ int, at func() spot[KeyValuePair]) {
				KeyValue(func() string { return at().item.Key }, func() string { return at().item.Value })
			})
		})
	})
}
