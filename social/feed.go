package social

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FeedOptions are the feed labels.
type FeedOptions struct{ New string }

func postID(p PostData) string { return p.ID }

// Feed lists posts and reveals new posts; cue Notify.
func Feed[V ui.ListValue[PostData]](posts V, fresh *ui.Signal[bool], o FeedOptions) ui.Element {
	const bad = "social: Feed needs posts and state"
	if fresh == nil {
		panic(bad)
	}
	all := listed(posts, postID, bad, func(all []PostData) {
		for _, post := range all {
			validPost("Feed", post)
		}
		unique("Feed", column(all, postID))
	})
	def(&o.New, "New posts")
	root := ui.Column().BaseStyle(s.Gap(10)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Column().BaseStyle(s.Align(s.Center)).Style(filled).Children(func() {
			ui.Show(fresh, func() {
				away := s.Of(s.Y(-spaces(3)), s.Opacity(0))
				pill := ui.ButtonBase().BaseStyle(buttonRow, s.Gap(6), s.Padding(6, 14)).Label(o.New)
				kit.Press(pill.Style(round, solid, s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.Palette.Text.Alpha(0.16)}), s.Enter(away), s.Exit(away)))
				kit.OnClick(pill, sound.Notify, func() {
					fresh.Set(false)
					kit.Log("Feed", "revealed", "count", len(all.Peek().ids))
					root.SetChanged()
				}).Children(func() {
					glyph("arrow-up", 14)
					ui.Text(o.New).Style(size(0.8), bold, kept)
				})
			})
		})
		ui.Column().BaseStyle(s.Gap(10)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			each(all, func(_ string, at func() spot[PostData]) {
				arrive(ui.Column().BaseStyle(s.Gap(10), s.Padding(12)).Style(filled, edge, s.Radius(kit.Radius(1)), s.Background(s.Palette.Background))).
					Children(func() { postBody(func() PostData { return at().item }) })
			})
		})
	})
}
