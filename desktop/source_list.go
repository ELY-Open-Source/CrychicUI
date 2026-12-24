package desktop

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SourceItem is a sidebar entry; a positive Count shows.
type SourceItem struct {
	// ID stays the same for the life of an entry.
	ID, Name, Icon string
	Count          int
}

// SourceGroup is a titled run of entries; its ID lasts.
type SourceGroup struct {
	ID, Title string
	Items     []SourceItem
}

func sourceID(it SourceItem) string { return it.ID }

func sourceGroupID(g SourceGroup) string { return g.ID }

var (
	sourcesBase = s.Of(s.Gap(12), s.Padding(8))
	sourceBase  = s.Of(middle, s.Padding(5, 8))
	sourceLook  = s.Of(filled, eased, hovers(s.Palette.Border, 0.5), s.Checked(s.Background(s.Palette.Accent.Alpha(0.16))))
)

// SourceList is a grouped sidebar list; cue Select.
func SourceList[V ui.ListValue[SourceGroup]](groups V, current *ui.Signal[string]) ui.Element {
	const bad = "desktop: SourceList needs a current item among its items"
	if current == nil {
		panic(bad)
	}
	read := listed("SourceList", "groups", groups, func(all []SourceGroup) {
		var names, ids []string
		for _, g := range all {
			for _, it := range g.Items {
				if it.Icon == "" || it.Count < 0 {
					panic(fmt.Sprintf("desktop: SourceList item %q needs an icon and a count of 0 or more", it.Name))
				}
				names, ids = append(names, it.Name), append(ids, it.ID)
			}
		}
		unique("SourceList", column(all, func(g SourceGroup) string { return g.Title }))
		unique("SourceList", column(all, sourceGroupID))
		unique("SourceList", names)
		unique("SourceList", ids)
	})
	ui.Effect(func() {
		now := current.Get()
		for _, g := range read() {
			if place(g.Items, sourceID, now) >= 0 {
				return
			}
		}
		panic(bad)
	})
	root := ui.Column().BaseStyle(sourcesBase).Style(filled, bar).Role(ui.RoleList)
	kit.Arrive(root, kit.From{X: -12, Fade: 1}, 0)
	return root.Children(func() {
		each(read, sourceGroupID, func(_ string, group func() SourceGroup) {
			ui.Column().BaseStyle(s.Gap(2)).Style(filled).Children(func() {
				kit.Muted(func() string { return group().Title }).BaseStyle(s.Padding(0, 8, 2, 8)).Style(rem(0.68), bold, fullLine)
				stagger := kit.Stagger()
				each(func() []SourceItem { return group().Items }, sourceID, func(id string, item func() SourceItem) {
					stagger(sourceRow(item, func() bool { return current.Get() == id })).OnClick(func() {
						if current.Peek() == id {
							return
						}
						current.Set(id)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("SourceList", "picked")
					})
				})
			})
		})
	})
}

func sourceRow(item func() SourceItem, on func() bool) ui.Element {
	name := func() string { return item().Name }
	b := ui.ButtonBase().BaseStyle(sourceBase).Label(name).Role(ui.RoleListItem).Checked(on).Style(sourceLook, rounded(1))
	return b.Children(func() {
		ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			glyph(func() string { return item().Icon }, 16).Style(muted, eased, s.When(on, s.TextColor(s.Palette.Accent)))
			ui.Text(name).Style(rem(0.8), restLine)
			ui.Show(func() bool { return item().Count > 0 }, func() {
				kit.Muted(func() string { return strconv.Itoa(item().Count) }).ContentTransition(fades).Style(rem(0.7), kept)
			})
		})
	})
}
