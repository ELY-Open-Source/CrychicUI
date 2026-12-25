package overlay

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Notice is one notification.
type Notice struct {
	ID, Title, Text string
	Unread          bool
}

// NoticeGroup is a titled group of notices.
type NoticeGroup struct {
	ID, Title string
	Notices   []Notice
}

// NotificationPanelOptions tune a NotificationPanel.
type NotificationPanelOptions struct {
	// Empty shows when there are no notices.
	Empty string
}

// inbox is what a NotificationPanel shows of its groups.
type inbox struct {
	groups, notices map[string][]string
	titles          map[string]string
	byID            map[string]Notice
	unread          int
}

// NotificationPanel is a bell opening grouped notices.
func NotificationPanel[V ui.ListValue[NoticeGroup]](label string, groups V, open *ui.Signal[bool], o NotificationPanelOptions) ui.Element {
	name := fmt.Sprintf("overlay: NotificationPanel %q", label)
	if label == "" || open == nil {
		panic(name + " needs open")
	}
	def(&o.Empty, "You're all caught up")
	read := kit.List[NoticeGroup](groups)
	box := ui.NewMemoFunc(func() inbox { return sorted(name, read) }, nil)
	unread := func() int { return box.Get().unread }
	moved(open.Get, "NotificationPanel", sound.Open)
	root := ui.Box().Style(atStart)
	changed := func() { root.SetChanged() }
	return root.Children(func() {
		bell := square(label, 36).Style(hovered, s.Radius(kit.Radius(1)), s.When(open, s.Background(s.Palette.SurfaceHover)))
		bell.OnClick(func() {
			open.Set(!open.Peek())
			changed()
		}).Children(func() {
			glyph("bell")
			ui.Show(func() bool { return unread() > 0 }, func() {
				count := ui.Box().BaseStyle(s.Padding(0, 4)).Style(s.Position(s.Absolute), s.Top(kit.Space(0.5)), s.InsetEnd(kit.Space(0.5)), round,
					s.Background(s.Palette.Danger), s.TextColor(s.Palette.AccentText), s.FontSize(kit.Rem(0.65)))
				kit.Arrive(count, kit.From{Scale: 0.4, Fade: 1}, 0).Children(func() {
					kit.Numeric(func() string { return strconv.Itoa(unread()) }).Style(bold)
				})
			})
		})
		ui.PopoverBase(bell, bound(open, changed), func(panel ui.Element) {
			pop(panel, 0.95, s.Width(336), s.Padding(8), s.Gap(4)).Label(label)
			enter(panel)
			ui.Show(func() bool { return len(box.Get().byID) == 0 }, func() {
				kit.Muted(o.Empty).BaseStyle(s.Padding(12))
			})
			ui.For(func() []string { return box.Get().groups[""] }, same, func(id string) { noticeGroup(box, id) })
		}, below(4))
	})
}

// sorted checks groups and sorts them for the panel.
func sorted(name string, read func() []NoticeGroup) inbox {
	b := inbox{groups: map[string][]string{}, notices: map[string][]string{}, titles: map[string]string{}, byID: map[string]Notice{}}
	if read == nil {
		return b
	}
	all := read()
	identified(name, idsOf(all, func(g NoticeGroup) string { return g.ID }))
	var ids []string
	for _, g := range all {
		if g.Title == "" {
			panic(name + " groups need titles")
		}
		b.titles[g.ID] = g.Title
		if len(g.Notices) > 0 {
			b.groups[""] = append(b.groups[""], g.ID)
		}
		for _, n := range g.Notices {
			ids = append(ids, n.ID)
			b.notices[g.ID] = append(b.notices[g.ID], n.ID)
			b.byID[n.ID] = n
			if n.Unread {
				b.unread++
			}
		}
	}
	identified(name, ids)
	return b
}

func noticeGroup(box *ui.Memo[inbox], id string) {
	ui.Column().BaseStyle(s.Gap(4)).Style(filled).Children(func() {
		kit.Muted(func() string { return box.Get().titles[id] }).BaseStyle(s.Padding(4, 8)).Style(bold, s.FontSize(kit.Rem(0.75)))
		ui.For(func() []string { return box.Get().notices[id] }, same, func(id string) {
			notice := func() Notice { return box.Get().byID[id] }
			ui.Box().BaseStyle(atTop, s.Gap(8), s.Padding(6, 8)).Style(filled, s.Radius(kit.Radius(1))).Children(func() {
				ui.Box().BaseStyle(s.Size(8, 8), s.Margin(6, 0, 0, 0), s.NoShrink(true)).Style(snappy, round, s.Background(s.Palette.Accent.Alpha(0)),
					s.When(func() bool { return notice().Unread }, s.Background(s.Palette.Accent)))
				ui.Column().BaseStyle(s.Gap(2)).Style(growing).Children(func() {
					ui.Text(func() string { return notice().Title }).Style(bold)
					kit.Muted(func() string { return notice().Text }).Style(s.FontSize(kit.Rem(0.85)))
				})
			})
		})
	})
}
