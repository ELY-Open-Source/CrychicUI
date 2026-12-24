package marketing

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RoadStage places a roadmap item.
type RoadStage int

const (
	RoadPlanned RoadStage = iota
	RoadBuilding
	RoadShipped
)

// RoadItem is one roadmap card; zero Votes hides the count.
type RoadItem struct {
	ID, Title, Text string
	Stage           RoadStage
	Votes           int
}

// PublicRoadmapOptions word the board; Vote is the singular.
type PublicRoadmapOptions struct {
	Title, Text, Empty, Vote, Votes string
	Stages                          [3]string
}

// PublicRoadmap shows planned, in progress and done.
func PublicRoadmap(items []RoadItem, o PublicRoadmapOptions) ui.Element {
	def(&o.Empty, "Nothing here yet")
	def(&o.Vote, "%d vote")
	def(&o.Votes, "%d votes")
	for i, d := range [3]string{"Planned", "In progress", "Done"} {
		def(&o.Stages[i], d)
	}
	var lanes [3][]RoadItem
	for _, it := range items {
		if it.Stage < RoadPlanned || it.Stage > RoadShipped || it.Votes < 0 {
			panic(fmt.Sprintf("marketing: PublicRoadmap %q item %q needs a known stage and votes of 0 or more", o.Title, it.Title))
		}
		lanes[it.Stage] = append(lanes[it.Stage], it)
	}
	distinct("PublicRoadmap", o.Title, items, func(it RoadItem) string { return it.Title }, func(it RoadItem) string { return it.ID })
	marks := [3]string{"circle-dashed", "loader-circle", "circle-check"}
	tints := [3]s.Color{s.Palette.TextMuted, s.Palette.Accent, s.Palette.Success}
	return section(16).Children(func() {
		heading(always(o.Title), o.Text)
		ui.Box().BaseStyle(wrapping, s.Gap(12), s.Align(s.Start)).Style(filled).Children(func() {
			for i, lane := range lanes {
				ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(flexible, s.Basis(kit.Space(40)), s.Radius(kit.Radius(1.5)),
					s.Background(s.Palette.SurfaceHover.Alpha(0.6))).Children(func() {
					ui.Box().BaseStyle(across, s.Gap(8), s.Padding(0, 0, 4, 0)).Style(filled).Children(func() {
						glyph(marks[i], 16).Style(s.TextColor(tints[i]))
						say(o.Stages[i], 0.84, bold, restLine)
						kit.Chip(strconv.Itoa(len(lane)), tints[i])
					})
					if len(lane) == 0 {
						mute(o.Empty, 0.78, midText).BaseStyle(s.Padding(16, 0))
						return
					}
					ui.Column().BaseStyle(s.Gap(8)).Style(filled).Children(func() { roadCards(lane, o) })
				})
			}
		})
	})
}

func roadCards(lane []RoadItem, o PublicRoadmapOptions) {
	arrive := kit.Stagger()
	for _, it := range lane {
		box := ui.Column().BaseStyle(s.Gap(4), s.Padding(12)).
			Style(filled, s.Radius(kit.Radius(1)), edged, s.Background(s.Palette.Background))
		arrive(box).Children(func() {
			say(it.Title, 0.84, bold, filled)
			if it.Text != "" {
				mute(it.Text, 0.76, filled)
			}
			if it.Votes > 0 {
				ui.Box().BaseStyle(across, s.Gap(4)).Style(filled, s.MinWidth(0)).Children(func() {
					glyph("thumbs-up", 12).Style(muted)
					mute(counted(it.Votes, o.Vote, o.Votes), 0.7, restLine)
				})
			}
		})
	}
}
