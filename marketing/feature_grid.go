package marketing

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Feature is an icon, a title and a line.
type Feature struct{ ID, Icon, Title, Text string }

// FeatureGridOptions word the grid; zero Columns is two.
type FeatureGridOptions struct {
	Title, Text string
	Columns     int
}

// FeatureGrid lays features out in a grid; they stagger in.
func FeatureGrid(features []Feature, o FeatureGridOptions) ui.Element {
	if o.Columns == 0 {
		o.Columns = 2
	}
	if len(features) == 0 || o.Columns < 1 || o.Columns > 4 {
		panic(fmt.Sprintf("marketing: FeatureGrid %q needs features and 1 to 4 columns", o.Title))
	}
	for _, f := range features {
		if f.Icon == "" {
			panic(fmt.Sprintf("marketing: FeatureGrid feature %q needs an icon", f.Title))
		}
	}
	distinct("FeatureGrid", o.Title, features, func(f Feature) string { return f.Title }, func(f Feature) string { return f.ID })
	return section(16).Children(func() {
		heading(always(o.Title), o.Text)
		ui.Box().BaseStyle(s.Columns(s.Repeat(o.Columns, s.Fr(1))), s.Gap(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			for i, f := range features {
				ink := inks[i%len(inks)]
				edge, fill := mixed(s.Palette.Border, ink, 0.5), mixed(s.Palette.Background, ink, 0.04)
				cell := ui.Column().BaseStyle(s.Gap(8), s.Padding(16)).
					Style(s.MinWidth(0), s.Radius(kit.Radius(1.5)), edged, snappy, s.Background(s.Palette.Background),
						s.Dynamic(func() s.Attr { return s.Hover(s.BorderColor(edge()), s.Background(fill())) }))
				arrive(cell).Children(func() {
					tile(f.Icon, ink, 10)
					say(f.Title, 0.92, bold, filled)
					mute(f.Text, 0.8, filled)
				})
			}
		})
	})
}
