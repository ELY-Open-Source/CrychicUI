package social

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Topic is one ranked trending topic; Category is optional.
type Topic struct {
	ID, Tag, Category string
	Posts             int
}

// TrendingOptions word the card; Posts formats the grouped count.
type TrendingOptions struct{ Title, Posts string }

func topicID(t Topic) string { return t.ID }

// Trending ranks trending topics.
func Trending[V ui.ListValue[Topic]](topics V, o TrendingOptions) ui.Element {
	all := listed(topics, topicID, "social: Trending needs topics", func(all []Topic) {
		for _, topic := range all {
			if topic.Posts < 0 {
				panic(fmt.Sprintf("social: Trending topic %q has negative posts", topic.Tag))
			}
		}
		unique("Trending", column(all, func(t Topic) string { return t.Tag }))
		unique("Trending", column(all, topicID))
	})
	def(&o.Title, "Trending")
	def(&o.Posts, "%s posts")
	number := numbers()
	return card().Role(ui.RoleList).Children(func() {
		kit.CardHead("trending-up", o.Title, nil)
		ui.Column().BaseStyle(s.Padding(6)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			each(all, func(_ string, at func() spot[Topic]) {
				row := ui.Box().BaseStyle(rowBase, s.Gap(12)).Style(filled, lit, recolor, s.Radius(kit.Radius(1)))
				arrive(row).Children(func() {
					kit.Numeric(func() string { return fmt.Sprint(at().index + 1) }).BaseStyle(s.Width(20)).
						Style(size(1.05), bold, kept, muted, s.When(func() bool { return at().index < 3 }, accented))
					ui.Column().BaseStyle(s.Gap(1)).Style(flexible).Children(func() {
						ui.Show(func() bool { return at().item.Category != "" }, func() {
							kit.Muted(func() string { return at().item.Category }).Style(size(0.7), fullLine)
						})
						ui.Text(func() string { return at().item.Tag }).Style(size(0.88), bold, fullLine)
						kit.Numeric(func() string { return fmt.Sprintf(o.Posts, number(at().item.Posts)) }).Style(size(0.72), muted)
					})
					ui.Show(func() bool { return at().index == 0 }, func() { glyph("flame", 16).Style(s.TextColor(s.Palette.Danger)) })
				})
			})
		})
	})
}
