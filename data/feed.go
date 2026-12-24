package data

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Post is a feed card; ID tells cards apart.
type Post struct{ ID, Title, Text string }

var feedMoves = s.Of(ui.Animate(&ui.Transition{Animation: ui.Snappy, Opacity: true, Pose: true, Position: true, Size: true}),
	s.Overflow(s.Clip), s.Enter(s.Y(-16), s.Opacity(0)), s.Exit(s.Collapse(true)))

// Feed shows cards newest first; new ones slide in.
func Feed[V ui.ListValue[Post]](label string, posts V) ui.Element {
	if label == "" {
		panic("data: Feed needs a label")
	}
	name := who("Feed", label)
	id := func(p Post) string { return p.ID }
	f := follow(name, "data: Feed needs a label", posts, id, func(all []Post) {
		for _, p := range all {
			if p.Title == "" {
				panic(name + " posts need titles")
			}
		}
		unique("Feed", label, all, id)
	})
	ui.WatchFunc(f.places, func(now, was map[string]int) {
		fresh := 0
		for id := range now {
			if _, ok := was[id]; !ok {
				fresh++
			}
		}
		if was != nil && fresh > 0 {
			sound.Play(sound.Notify)
			kit.Log("Feed", "arrived", "count", fresh)
		}
	}, nil)
	return ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleList).Label(label).Children(func() {
		f.rows(func(p Post) {
			kit.Card().BaseStyle(s.Gap(4), s.Padding(12)).Style(filled, feedMoves).Role(ui.RoleGroup).Label(p.Title).Children(func() {
				ui.Text(p.Title).Style(bold)
				if p.Text != "" {
					kit.Muted(p.Text)
				}
			})
		})
	})
}
