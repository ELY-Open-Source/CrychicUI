package health

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BodyMapOptions word the figure; Names run head to left leg.
type BodyMapOptions struct {
	Title, Prompt string
	Names         [7]string
}

// Front view: the person's right is the viewer's left.
var bodyShapes = [7]struct{ x, y, w, h float32 }{
	{17, 0, 10, 10}, {12, 12, 20, 14}, {13, 27, 18, 13}, {4, 12, 7, 26}, {33, 12, 7, 26}, {13, 41, 8.5, 28}, {22.5, 41, 8.5, 28},
}

var regionLook = s.Of(s.Position(s.Absolute), s.Background(s.Palette.SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	s.Hover(s.Background(s.Palette.Border)),
	s.Checked(s.Background(s.Palette.Danger.Alpha(0.75)), s.BorderColor(s.Palette.Danger)))

// BodyMap picks a region on a front-facing figure; cue Select.
func BodyMap(region *ui.Signal[int], o BodyMapOptions) ui.Element {
	def(&o.Title, "Where does it hurt?")
	bad := fmt.Sprintf("health: BodyMap %q needs a region of -1 to 6", o.Title)
	if region == nil {
		panic(bad)
	}
	def(&o.Prompt, "Tap an area")
	for i, n := range [...]string{"Head", "Chest", "Abdomen", "Right arm", "Left arm", "Right leg", "Left leg"} {
		def(&o.Names[i], n)
	}
	picked := ui.NewMemo(func() int {
		at := region.Get()
		if at < -1 || at > 6 {
			panic(bad)
		}
		return at
	})
	root := card(stackBase, s.Align(s.Center)).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Text(o.Title).Style(rem(0.9), bold, fullLine)
		ui.Box().BaseStyle(s.Size(176, 280)).Style(kept).Role(ui.RoleRadioGroup).Label(o.Title).Children(func() {
			for i, at := range bodyShapes {
				radius := s.Radius(kit.Space(3))
				if i == 0 {
					radius = s.Radius(999)
				}
				b := kit.Press(ui.ButtonBase().BaseStyle(s.Size(s.Length(4*at.w), s.Length(4*at.h))).
					Style(regionLook, radius, s.Left(kit.Space(at.x)), s.Top(kit.Space(at.y))).
					Role(ui.RoleRadio).Label(o.Names[i]).Checked(func() bool { return picked.Get() == i }))
				kit.Arrive(b, kit.From{Scale: 0.8, Fade: 1}, 0).OnClick(func() {
					if region.Peek() == i {
						return
					}
					region.Set(i)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("BodyMap", "picked", "region", i)
				})
			}
		})
		ui.DynamicOn(picked.Get, func(at int) {
			if at >= 0 {
				kit.Arrive(kit.Chip(o.Names[at], s.Palette.Danger), popping, 0)
			} else {
				kit.Muted(o.Prompt).Style(rem(0.78), kept)
			}
		})
	})
}
