package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Share is one named fraction; Icon is a Lucide name.
type Share struct {
	ID, Name, Icon string
	Share          float64
}

// TrafficOptions word the card.
type TrafficOptions struct{ Title string }

var sourceBase = s.Of(across, s.Gap(10), s.Padding(6, 8))

// Traffic shows sources as one split bar and ranked rows.
func Traffic[V ui.ListValue[Share]](sources V, o TrafficOptions) ui.Element {
	def(&o.Title, "Traffic sources")
	list := listed(items[Share](sources), func(v Share) string { return v.ID }, fmt.Sprintf("dashboard: Traffic %q", o.Title), func(all []Share) {
		if len(all) == 0 {
			panic("dashboard: Traffic needs sources")
		}
		total := 0.0
		for _, v := range all {
			if v.Share < 0 || v.Share > 1 || !finite(v.Share) {
				panic(fmt.Sprintf("dashboard: Traffic source %q needs a share in [0,1]", v.Name))
			}
			total += v.Share
		}
		unique("Traffic", column(all, func(v Share) string { return v.Name }))
		if total > 1.0001 {
			panic("dashboard: Traffic shares exceed one")
		}
	})
	return card().Children(func() {
		kit.CardHead("globe", o.Title, nil)
		stack(bodyBase).Children(func() {
			splitBar(o.Title, func() []float32 {
				shares := make([]float32, len(list.all.Get()))
				for i, v := range list.all.Get() {
					shares[i] = float32(v.Share)
				}
				return shares
			})
			stack(s.Gap(4)).Children(func() {
				arrive := kit.Stagger()
				list.each(func(_ string, source func() Share, place func() int) {
					ink := paletteOf(place)
					row := ui.Box().BaseStyle(sourceBase).Style(filled, s.Radius(kit.Radius(1)), lit)
					arrive(row).Children(func() {
						ui.DynamicOn(func() string { return source().Icon }, func(name string) {
							if name != "" {
								glyph(name, 16).Style(s.TextColor(ink))
							} else {
								ui.Box().BaseStyle(s.Size(10)).Style(kept, pill, s.Background(ink))
							}
						})
						ui.Text(func() string { return source().Name }).Style(rem(0.85), restLine)
						kit.Numeric(func() string { return percent(source().Share) }).Style(rem(0.85), bold, kept)
					})
				})
			})
		})
	})
}
