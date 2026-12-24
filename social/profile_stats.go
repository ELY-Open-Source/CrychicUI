package social

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProfileStatsOptions are the profile count labels.
type ProfileStatsOptions struct{ Posts, Followers, Following string }

// ProfileStats rolls post, follower, and following counts.
func ProfileStats(posts, followers, following func() int, o ProfileStatsOptions) ui.Element {
	needed(posts, "ProfileStats", "posts")
	needed(followers, "ProfileStats", "followers")
	needed(following, "ProfileStats", "following")
	def(&o.Posts, "Posts")
	def(&o.Followers, "Followers")
	def(&o.Following, "Following")
	number := numbers()
	return card(s.Direction(s.Horizontal)).Role(ui.RoleGroup).Children(func() {
		stats := []struct {
			label string
			value func() int
		}{{o.Posts, posts}, {o.Followers, followers}, {o.Following, following}}
		for i, stat := range stats {
			n := counted(stat.value, "social: ProfileStats counts must not be negative")
			cell := ui.Column().BaseStyle(s.Align(s.Center), s.Gap(2), s.Padding(12, 8)).Style(flexible, s.Basis(0))
			if i > 0 {
				cell.Style(s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border))
			}
			kit.Arrive(cell, kit.From{Y: spaces(1), Fade: 1}, time.Duration(i)*60*time.Millisecond).Children(func() {
				kit.Numeric(func() string { return number(n.Get()) }).Style(size(1.2), bold, filled, middle)
				kit.Muted(stat.label).BaseStyle(s.MaxWidth(120)).Style(size(0.75), s.SingleLine(true))
			})
		}
	})
}

// counted follows a count, panicking with bad below zero.
func counted(count func() int, bad string) *ui.Memo[int] {
	return datum(count, func(n int) {
		if n < 0 {
			panic(bad)
		}
	})
}
