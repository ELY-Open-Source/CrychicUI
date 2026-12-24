package desktop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Network is a Wi-Fi network; Bars is 0 to 3.
type Network struct {
	// ID stays the same for the life of a network.
	ID, Name string
	Bars     int
	Secure   bool
}

func networkID(n Network) string { return n.ID }

func (n Network) mark() string {
	return [4]string{"wifi-zero", "wifi-low", "wifi-high", "wifi"}[n.Bars]
}

// WifiItemOptions word the item, its menu and the empty state.
type WifiItemOptions struct{ Label, Title, Empty string }

var (
	networkLook = s.Of(filled, hovers(s.Palette.SurfaceHover, 1), s.Focused(s.Background(s.Palette.SurfaceHover)))
	signalLook  = s.Of(kept, pill, bar, s.TextColor(s.Palette.Text))
)

// WifiItem is a Wi-Fi menu; opening reports; cue Select.
func WifiItem[V ui.ListValue[Network]](networks V, current *ui.Signal[string], o WifiItemOptions) ui.Element {
	def(&o.Label, "Wi-Fi")
	def(&o.Title, "Networks")
	def(&o.Empty, "No networks found")
	bad := fmt.Sprintf("desktop: WifiItem %q needs a current network, or none", o.Label)
	if current == nil {
		panic(bad)
	}
	read := listed("WifiItem", "networks", networks, func(all []Network) {
		for _, n := range all {
			if n.Bars < 0 || n.Bars > 3 {
				panic(fmt.Sprintf("desktop: WifiItem network %q needs 0 to 3 bars", n.Name))
			}
		}
		unique("WifiItem", column(all, func(n Network) string { return n.Name }))
		unique("WifiItem", column(all, networkID))
	})
	ui.Effect(func() {
		if id := current.Get(); id != "" && place(read(), networkID, id) < 0 {
			panic(bad)
		}
	})
	root := ui.Column().Style(s.Align(s.Start)).Role(ui.RoleGroup)
	kit.Arrive(root, kit.From{Y: -4, Fade: 1}, 0)
	return root.Children(func() {
		m, open := menu(root, "WifiItem")
		kit.Press(m.Trigger.BaseStyle(middle, s.Padding(4, 6)).Label(o.Label).
			Style(rounded(1), triggerLook, s.When(open, triggerOpen))).Children(func() {
			glyph(func() string {
				if n, ok := find(read(), networkID, current.Get()); ok {
					return n.mark()
				}
				return "wifi-off"
			}, 16)
		})
		menuPanel(m, 240, func() {
			kit.Muted(o.Title).BaseStyle(s.Padding(4, 8)).Style(rem(0.72), bold)
			ui.Show(func() bool { return len(read()) == 0 }, func() {
				ui.Row().BaseStyle(across, s.Gap(8), s.Padding(8)).Style(filled).Children(func() {
					glyph("wifi-off", 14).Style(muted)
					kit.Muted(o.Empty).Style(rem(0.8), rest)
				})
			})
		}, func() {
			each(read, networkID, func(id string, n func() Network) {
				networkRow(m, n, func() bool { return current.Get() == id }, func() {
					if current.Peek() == id {
						return
					}
					current.Set(id)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("WifiItem", "joined", "index", place(ui.Untrack(read), networkID, id))
				})
			})
		})
	})
}

func networkRow(m *ui.MenuParts, n func() Network, on func() bool, join func()) {
	name := func() string { return n().Name }
	item := kit.Press(m.Item().BaseStyle(itemBase, s.Gap(8)).Role(ui.RoleMenuItemRadio).Label(name).Checked(on).Style(networkLook, rounded(1)))
	item.OnClick(join).Children(func() {
		ui.Box().BaseStyle(middle, size(6, 6)).Style(signalLook, s.When(on, dotOn)).Children(func() {
			glyph(func() string { return n().mark() }, 14)
		})
		ui.Text(name).Style(rem(0.82), restLine)
		ui.Show(func() bool { return n().Secure }, func() { glyph("lock", 12).Style(muted) })
	})
}
