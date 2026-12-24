package geo

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ClusterOptions word the cluster; Label formats the count.
type ClusterOptions struct{ Label, More string }

// Cluster is grouped pins with their count.
func Cluster[V s.IntValue](count V, o ClusterOptions) ui.Element {
	def(&o.Label, "%d places")
	def(&o.More, "999+")
	read := whole(count)
	n := checked(func() int {
		v := read()
		if v < 2 {
			panic(fmt.Sprintf("geo: Cluster %q needs at least 2 places, got %d", o.Label, v))
		}
		return v
	})
	c := ui.Current()
	// units is the disc's width.
	units := func() float32 {
		switch v := n.Get(); {
		case v >= 100:
			return 14
		case v >= 10:
			return 12
		}
		return 10
	}
	wide := func(more float32) func() float32 {
		return func() float32 { return c.Theme().Space(units() + more) }
	}
	root := ui.Box().BaseStyle(centered).Style(kept, s.Size(wide(6))).Role(ui.RoleGroup).
		Label(func() string { return fmt.Sprintf(o.Label, n.Get()) })
	kit.Arrive(root, kit.From{Scale: 0.4, Fade: 1}, 0)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		var ring ui.Path
		p.FillPath(ring.Circle(r.X+r.W/2, r.Y+r.H/2, r.W/2), s.Palette.Accent.Alpha(0.18))
	})
	return root.Children(func() {
		ui.Box().BaseStyle(centered).Style(s.Size(wide(0)), pill, s.Background(s.Palette.Accent),
			s.BorderWidth(2), s.BorderColor(s.Palette.Background)).Children(func() {
			kit.Numeric(func() string {
				if n.Get() > 999 {
					return o.More
				}
				return strconv.Itoa(n.Get())
			}).Style(bold, kept, s.SingleLine(true), s.TextColor(s.Palette.AccentText), s.MaxWidth(wide(-2)),
				s.FontSize(func() float32 { return c.Theme().Rem(0.62 + units()*0.012) }))
		})
	})
}
