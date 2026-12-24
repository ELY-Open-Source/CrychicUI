package home

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Pollutant is one reading; Value shows as given.
type Pollutant struct{ ID, Name, Value, Unit string }

// AirQualityOptions word the card; Bands are good, moderate, poor, hazardous.
type AirQualityOptions struct {
	Title, Index string
	Bands        [4]string
	// Pollutants follows; nil shows none.
	Pollutants func() []Pollutant
}

var (
	airBase  = s.Of(row, s.Gap(16), s.Padding(12))
	dialBase = s.Of(middle, s.Size(104, 104))
	cellBase = s.Of(s.Gap(1), s.Padding(6, 8))
)

func airBand(aqi int) int {
	switch {
	case aqi > 200:
		return 3
	case aqi > 100:
		return 2
	case aqi > 50:
		return 1
	}
	return 0
}

// AirQuality shows the air quality index on a ring.
func AirQuality(aqi func() int, o AirQualityOptions) ui.Element {
	def(&o.Title, "Air quality")
	def(&o.Index, "AQI")
	if aqi == nil {
		panic(fmt.Sprintf("home: AirQuality %q requires non-nil aqi", o.Title))
	}
	for i, s := range [...]string{"Good", "Moderate", "Poor", "Hazardous"} {
		def(&o.Bands[i], s)
	}
	if o.Pollutants == nil {
		o.Pollutants = always[[]Pollutant](nil)
	}
	index := ui.NewMemo(func() int {
		v := aqi()
		if v < 0 || v > 500 {
			panic(fmt.Sprintf("home: AirQuality %q needs an index of 0 to 500, got %d", o.Title, v))
		}
		return v
	})
	list := listed(o.Pollutants, func(p Pollutant) string { return p.ID }, fmt.Sprintf("home: AirQuality %q", o.Title), func(all []Pollutant) {
		for _, p := range all {
			if strings.TrimSpace(p.Value) == "" {
				panic(fmt.Sprintf("home: AirQuality pollutant %q needs a value", p.Name))
			}
		}
		unique("AirQuality", column(all, func(p Pollutant) string { return p.Name }))
	})
	band := func() int { return airBand(index.Get()) }
	inks := [4]func() s.Color{always(s.Palette.Success), always(s.Palette.Warning), always(s.Palette.Danger),
		mix(s.Palette.Danger, s.Palette.Text, 0.3)}
	return card().Role(ui.RoleGroup).Children(func() {
		kit.CardHead("wind", o.Title, nil)
		ui.Row().BaseStyle(airBase).Style(filled).Children(func() {
			dial := ui.Box().BaseStyle(dialBase).Style(kept).Role(ui.RoleMeter).Label(o.Title).
				Range(0, 500, func() float64 { return float64(index.Get()) })
			at := grow(700*time.Millisecond, func() float32 { return min(1, float32(index.Get())/300) })
			ink := ui.AnimateColorTo(func() s.Color { return inks[band()]() }, ui.Snappy)
			dial.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				w := r.W / 13
				cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
				p.StrokePath(ring(cx, cy, rr), w, s.Palette.SurfaceHover)
				if k := at.Peek(); k > 0.005 {
					p.StrokePath(arc(cx, cy, rr, 0, 360*k), w, ink.Peek())
				}
			}))
			repaint(dial, at.Get)
			repaint(dial, ink.Get)
			dial.Children(func() {
				ui.Column().Style(s.Align(s.Center)).Children(func() {
					kit.Numeric(func() string { return fmt.Sprint(index.Get()) }).Style(s.FontSize(kit.Rem(1.5)), bold, kept)
					word(o.Index, 0.66).Style(muted)
				})
			})
			ui.Column().BaseStyle(s.Gap(8)).Style(rest).Children(func() {
				ui.Row().Children(func() {
					ui.DynamicOn(band, func(b int) {
						badge(inks[b], 10, func() { word(o.Bands[b], 0.78).Style(bold) })
					})
				})
				ui.Box().BaseStyle(pairBase, s.Gap(6)).Style(filled).Children(func() {
					stagger := kit.Stagger()
					list.each(func(_ string, item func() Pollutant) {
						cell := ui.Column().BaseStyle(cellBase).Style(s.MinWidth(0), s.Radius(kit.Radius(1)), soft)
						stagger(cell).Children(func() {
							line(func() string { return item().Name }, 0.66).Style(muted, filled)
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(4)).Style(filled).Children(func() {
								line(func() string { return item().Value }, 0.82).Style(bold)
								line(func() string { return item().Unit }, 0.6).BaseStyle(s.MaxWidth(48)).Style(muted, kept)
							})
						})
					})
				})
			})
		})
	})
}
