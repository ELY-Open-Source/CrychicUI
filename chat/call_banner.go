package chat

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CallBannerOptions name the join and leave buttons.
type CallBannerOptions struct {
	Join, Leave string
}

var (
	bannerBase = s.Of(across, s.Gap(12), s.Padding(8, 12))
	bannerLook = s.Of(filled, bordered, surface)
	beaconLook = s.Of(kept, pill, s.TextColor(s.Palette.Success), s.Background(s.Palette.Success.Alpha(0.15)))
	joinBase   = s.Of(centered, kept, s.Padding(6, 12))
	joinLook   = s.Of(pill, solid, s.Checked(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)))
)

// CallBanner is a "call in progress" bar with join.
func CallBanner(title string, joined *ui.Signal[bool], o CallBannerOptions) ui.Element {
	if title == "" || joined == nil {
		panic(fmt.Sprintf("chat: CallBanner %q needs a title and joined", title))
	}
	def(&o.Join, "Join")
	def(&o.Leave, "Leave")
	label := pick(joined.Get, o.Leave, o.Join)
	root := ui.Box().BaseStyle(bannerBase).Style(bannerLook, rounded()).Role(ui.RoleGroup).Label(title)
	return root.Children(func() {
		phase := looping(1500 * time.Millisecond)
		ui.Box().BaseStyle(tileBase).Style(beaconLook, ui.LiveOpacity(func() float32 {
			return 0.6 + 0.4*float32(math.Sin(2*math.Pi*float64(phase.Get())))
		})).Children(func() { glyph("phone") })
		ui.Text(title).Style(bold, restLine)
		pressable(joinBase, label, joinLook).Checked(joined).OnClick(func() {
			joined.Set(!joined.Peek())
			root.SetChanged()
			sound.Play(sound.Tap)
			kit.Log("CallBanner", "joined", "on", joined.Peek())
		}).Children(func() { fading(label).Style(bold) })
	})
}
