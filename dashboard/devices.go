package dashboard

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeviceShare is one device share; Icon overrides the default.
type DeviceShare struct {
	ID, Kind, Icon string
	Share          float64
}

// DevicesOptions word the card.
type DevicesOptions struct{ Title string }

var (
	devicesBase = s.Of(across, s.Gap(8))
	deviceBase  = s.Of(s.Align(s.Center), s.Gap(4), s.Padding(12, 4))
)

// Devices shows device shares as tiles over one split bar.
func Devices[V ui.ListValue[DeviceShare]](shares V, o DevicesOptions) ui.Element {
	def(&o.Title, "Devices")
	list := listed(items[DeviceShare](shares), func(d DeviceShare) string { return d.ID }, fmt.Sprintf("dashboard: Devices %q", o.Title), func(all []DeviceShare) {
		if len(all) == 0 || len(all) > 4 {
			panic("dashboard: Devices needs 1–4 shares")
		}
		total := 0.0
		for _, d := range all {
			if d.Share < 0 || d.Share > 1 || !finite(d.Share) {
				panic(fmt.Sprintf("dashboard: Devices %q needs a share in [0,1]", d.Kind))
			}
			total += d.Share
		}
		unique("Devices", column(all, func(d DeviceShare) string { return d.Kind }))
		if total > 1.0001 {
			panic("dashboard: Devices shares exceed one")
		}
	})
	return card().Children(func() {
		kit.CardHead("monitor-smartphone", o.Title, nil)
		stack(bodyBase).Children(func() {
			ui.Box().BaseStyle(devicesBase).Style(filled).Children(func() {
				arrive := kit.Stagger()
				list.each(func(_ string, device func() DeviceShare, place func() int) {
					ink := paletteOf(place)
					box := ui.Column().BaseStyle(deviceBase).Style(share, s.Radius(kit.Radius(1)), s.Background(s.Palette.Surface), eased,
						s.Dynamic(func() s.Attr { return s.Hover(s.Background(ink().Alpha(0.1))) }))
					arrive(box).Children(func() {
						tile(func() string { return deviceGlyph(device()) }, ink)
						kit.Numeric(func() string { return percent(device().Share) }).Style(rem(1.2), bold, kept)
						kit.Muted(func() string { return device().Kind }).BaseStyle(s.MaxWidth(120)).Style(rem(0.75), s.SingleLine(true))
					})
				})
			})
			splitBar(o.Title, func() []float32 {
				all := make([]float32, len(list.all.Get()))
				for i, d := range list.all.Get() {
					all[i] = float32(d.Share)
				}
				return all
			})
		})
	})
}

// deviceGlyph is a device's own icon or its kind's.
func deviceGlyph(d DeviceShare) string {
	if d.Icon != "" {
		return d.Icon
	}
	switch strings.ToLower(d.Kind) {
	case "desktop":
		return "monitor"
	case "mobile":
		return "smartphone"
	case "tablet":
		return "tablet"
	}
	return "monitor-smartphone"
}
