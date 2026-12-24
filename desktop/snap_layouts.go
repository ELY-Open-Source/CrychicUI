package desktop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Snap is a picked area: layout, then area number.
type Snap struct{ Layout, Zone int }

// SnapLayoutsOptions word the areas; Zone formats layout and area.
type SnapLayoutsOptions struct{ Zone string }

// snapZones are areas as fractions: x, y, w, h.
var snapZones = [][][4]float32{
	{{0, 0, 0.5, 1}, {0.5, 0, 0.5, 1}},
	{{0, 0, 0.66, 1}, {0.66, 0, 0.34, 1}},
	{{0, 0, 1.0 / 3, 1}, {1.0 / 3, 0, 1.0 / 3, 1}, {2.0 / 3, 0, 1.0 / 3, 1}},
	{{0, 0, 0.5, 0.5}, {0.5, 0, 0.5, 0.5}, {0, 0.5, 0.5, 0.5}, {0.5, 0.5, 0.5, 0.5}},
}

// A layout's size, inset and area gap, in units.
const snapW, snapH, snapPad, snapGap = 26, 16, 1, 0.75

var (
	snapBase = s.Of(s.Gap(8), s.Padding(12))
	zoneLook = s.Of(s.Position(s.Absolute), eased, s.Background(s.Palette.Border),
		s.Hover(s.Background(s.Palette.Accent.Alpha(0.5))), s.Checked(s.Background(s.Palette.Accent)))
)

// SnapLayouts picks an area of a window layout; cue Select.
func SnapLayouts(picked *ui.Signal[Snap], o SnapLayoutsOptions) ui.Element {
	def(&o.Zone, "Layout %d, area %d")
	if picked == nil {
		panic("desktop: SnapLayouts needs a known layout and area, got <nil>")
	}
	ui.Effect(func() {
		if p := picked.Get(); p.Layout < -1 || p.Layout >= len(snapZones) ||
			(p.Layout >= 0 && (p.Zone < 0 || p.Zone >= len(snapZones[p.Layout]))) {
			panic(fmt.Sprintf("desktop: SnapLayouts needs a known layout and area, got %v", &p))
		}
	})
	root := ui.Box().BaseStyle(snapBase).Style(halves, raised, rounded(2)).Role(ui.RoleGroup)
	kit.Arrive(root, kit.From{Scale: 0.95, Fade: 1}, 0)
	return root.Children(func() {
		stagger := kit.Stagger()
		for li, zones := range snapZones {
			frame := ui.Box().BaseStyle(size(snapW, snapH)).Style(rounded(1), paper, edged)
			stagger(frame).Children(func() {
				for zi, z := range zones {
					snapZone(z, fmt.Sprintf(o.Zone, li+1, zi+1), func() bool { return picked.Get() == Snap{li, zi} }).OnClick(func() {
						if picked.Peek() == (Snap{li, zi}) {
							return
						}
						picked.Set(Snap{li, zi})
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("SnapLayouts", "picked", "layout", li, "zone", zi)
					})
				}
			})
		}
	})
}

func snapZone(z [4]float32, label string, on func() bool) ui.Element {
	const w, h = snapW - 2*snapPad, snapH - 2*snapPad
	return ui.ButtonBase().Label(label).Checked(on).Style(zoneLook, rounded(0.5),
		s.Left(kit.Space(snapPad+z[0]*w+snapGap/2)), s.Top(kit.Space(snapPad+z[1]*h+snapGap/2)),
		s.Width(kit.Space(z[2]*w-snapGap)), s.Height(kit.Space(z[3]*h-snapGap)))
}
