package content

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Beat is a dated moment in a story.
type Beat struct {
	ID                string
	Date              time.Time
	Title, Text, Icon string
}

// StoryTimelineOptions set the date layout.
type StoryTimelineOptions struct{ Date string }

// StoryTimeline is dated beats along a rail, oldest first.
func StoryTimeline(beats []Beat, o StoryTimelineOptions) ui.Element {
	def(&o.Date, "Jan 2006")
	if len(beats) == 0 {
		panic("content: StoryTimeline needs beats")
	}
	for i, b := range beats {
		if blank(b.Title) || b.Icon == "" || b.Date.IsZero() {
			panic(fmt.Sprintf("content: StoryTimeline beat %q needs a title, an icon and a date", b.Title))
		}
		if i > 0 && b.Date.Before(beats[i-1].Date) {
			panic(fmt.Sprintf("content: StoryTimeline beat %q comes before the one above it", b.Title))
		}
	}
	unique("StoryTimeline", column(beats, func(b Beat) string { return b.ID }))
	return ui.Column().Style(filled).Role(ui.RoleList).Children(func() {
		arrive := kit.Stagger()
		for i, b := range beats {
			last, ink := i == len(beats)-1, s.Palette.TextMuted
			if last {
				ink = s.Palette.Accent
			}
			arrive(ui.Box().BaseStyle(evenly, s.Gap(12)).Style(filled).Role(ui.RoleListItem)).Children(func() {
				ui.Column().Style(kept, s.Align(s.Center)).Children(func() {
					kit.Arrive(tile(b.Icon, ink, 8).Style(pill), kit.From{Scale: 0.6, Fade: 1}, 0)
					if !last {
						rail()
					}
				})
				ui.Column().BaseStyle(s.Gap(4), s.Padding(2, 0, 20, 0)).Style(flexible).Children(func() {
					say(b.Date.Format(o.Date), 0.7, bold, accented, fullLine)
					say(b.Title, 0.9, bold, filled)
					if b.Text != "" {
						mute(b.Text, 0.8, filled, s.LineHeight(1.5))
					}
				})
			})
		}
	})
}
