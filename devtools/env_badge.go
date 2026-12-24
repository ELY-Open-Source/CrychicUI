package devtools

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EnvBadgeOptions name the four stages.
type EnvBadgeOptions struct{ Stages [4]string }

// EnvBadge is an environment pill colored by stage.
func EnvBadge(stage func() Stage, o EnvBadgeOptions) ui.Element {
	now := checked(func() Stage {
		v := orBad(stage)()
		validStage("EnvBadge", v)
		return v
	})
	for i, name := range [...]string{"Development", "Preview", "Staging", "Production"} {
		def(&o.Stages[i], name)
	}
	ink := func() s.Color { return stageInk(now.Get()) }
	root := ui.Box().BaseStyle(across, s.Gap(6), s.Padding(3, 10)).Style(kept, round, snappy, s.BorderWidth(1),
		s.Background(func() s.Color { return ink().Alpha(0.12) }), s.BorderColor(func() s.Color { return ink().Alpha(0.4) })).
		Role(ui.RoleStatus)
	return kit.Arrive(root, kit.From{Scale: 0.85, Fade: 1}, 0).Children(func() {
		ui.DynamicOn(now.Get, func(v Stage) {
			kit.Arrive(light(always(stageInk(v)), 2), kit.From{Scale: 2.4, Fade: 1}, 120*time.Millisecond)
			ui.Text(o.Stages[v]).Style(rem(0.75), bold, kept, s.TextColor(stageInk(v)))
		})
	})
}
