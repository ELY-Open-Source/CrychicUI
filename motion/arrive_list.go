package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	chipBase = s.Padding(8, 12)
	chipLook = s.Of(s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	arriving = s.Of(moving(ui.Snappy, nil), s.Enter(s.Y(-16), s.Opacity(0)), s.Exit(s.Collapse(true), s.Opacity(0)))
)

// ArriveList slides new items in; the rest make room.
func ArriveList[V ui.ListValue[Item]](items V) ui.Element {
	read := list[Item]("ArriveList", items)
	all := follow("ArriveList", func() []Item {
		rows := read()
		distinct("ArriveList", rows)
		return rows
	}, itemID)
	var seen map[string]spot[Item]
	ui.WatchFunc(all.Get, func(now, _ listed[Item, string]) {
		fresh := 0
		for _, id := range now.keys {
			if _, ok := seen[id]; !ok {
				fresh++
			}
		}
		if seen != nil && fresh > 0 {
			sound.Play(sound.Notify)
			kit.Log("ArriveList", "arrived", "count", fresh)
		}
		seen = now.at
	}, nil)
	return ui.Column().BaseStyle(s.Gap(8)).Children(func() {
		each(all, func(_ string, at func() spot[Item]) {
			ui.Box().BaseStyle(chipBase).Style(chipLook, arriving, s.Radius(kit.Radius(1))).Children(func() {
				ui.Text(func() string { return at().item.Text })
			})
		})
	})
}
