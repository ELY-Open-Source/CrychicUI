package social

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SocialNotification is one grouped social notification.
type SocialNotification struct {
	ID, Kind, Time string
	Actors         []string
}

// NotificationsFeedOptions word the groups; Like and Follow take the actors.
type NotificationsFeedOptions struct{ Likes, Follows, Like, Follow, Two, Many string }

func noticeID(n SocialNotification) string { return n.ID }

// NotificationsFeed groups likes and follows.
func NotificationsFeed[V ui.ListValue[SocialNotification]](notifications V, o NotificationsFeedOptions) ui.Element {
	const bad = "social: NotificationsFeed needs notifications"
	all := listed(notifications, noticeID, bad, func(all []SocialNotification) {
		for _, notice := range all {
			if notice.Time == "" || len(notice.Actors) == 0 || slices.Contains(notice.Actors, "") {
				panic(fmt.Sprintf("social: NotificationsFeed notice %q needs a time and actors", notice.ID))
			}
			if notice.Kind != "like" && notice.Kind != "follow" {
				panic(fmt.Sprintf("social: NotificationsFeed notice %q has unknown kind %q", notice.ID, notice.Kind))
			}
		}
		unique("NotificationsFeed", column(all, noticeID))
	})
	def(&o.Likes, "Likes")
	def(&o.Follows, "New followers")
	def(&o.Like, "%s liked your post")
	def(&o.Follow, "%s followed you")
	def(&o.Two, "%s and %s")
	def(&o.Many, "%s and %d others")
	return card().Role(ui.RoleGroup).Children(func() {
		arrive := kit.Stagger()
		groups := []struct {
			kind, title, format, mark string
			ink                       s.Color
		}{{"like", o.Likes, o.Like, "heart", s.Palette.Danger}, {"follow", o.Follows, o.Follow, "user-plus", s.Palette.Accent}}
		for g, group := range groups {
			section := ui.Column().BaseStyle(s.Padding(6)).Style(filled)
			if g > 0 {
				section.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
			}
			of := indexed(func() []SocialNotification {
				var own []SocialNotification
				for _, id := range all.Get().ids {
					if n := all.Get().at[id].item; n.Kind == group.kind {
						own = append(own, n)
					}
				}
				return own
			}, noticeID)
			section.Children(func() {
				ui.Show(func() bool { return len(of.Get().ids) > 0 }, func() {
					kit.Muted(group.title).BaseStyle(s.Padding(4, 8)).Style(size(0.72), bold)
				})
				each(of, func(_ string, at func() spot[SocialNotification]) {
					arrive(ui.Box().BaseStyle(rowBase).Style(filled, lit, recolor, s.Radius(kit.Radius(1)))).Children(func() {
						ui.Box().BaseStyle(centered, s.Size(32)).Style(kept, round, s.Background(group.ink.Alpha(0.14)), s.TextColor(group.ink)).
							Children(func() { glyph(group.mark, 16) })
						ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
							display.AvatarGroup(func() []display.AvatarGroupItem { return faces(at().item.Actors) }, display.AvatarGroupOptions{})
							ui.Spans(func() []ui.Span { return phrase(group.format, actors(at().item.Actors, o)) }).Style(size(0.82), filled)
						})
						kit.Muted(func() string { return at().item.Time }).Style(size(0.72), kept, s.AlignSelf(s.Start))
					})
				})
			})
		}
	})
}

// actors names one or two, else the first and others.
func actors(names []string, o NotificationsFeedOptions) string {
	switch len(names) {
	case 1:
		return names[0]
	case 2:
		return fmt.Sprintf(o.Two, names[0], names[1])
	}
	return fmt.Sprintf(o.Many, names[0], len(names)-1)
}

// phrase fills format's %s with who, set in bold.
func phrase(format, who string) []ui.Span {
	if strings.Count(format, "%s") != 1 {
		panic(fmt.Sprintf("social: NotificationsFeed format %q needs one %%s", format))
	}
	before, after, _ := strings.Cut(format, "%s")
	return []ui.Span{{Text: before}, {Text: who, Style: bold}, {Text: after}}
}
