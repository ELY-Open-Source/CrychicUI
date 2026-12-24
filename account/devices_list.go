package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Device is one remembered device; Icon is optional.
type Device struct {
	ID, Name, Last, Icon string
}

// DevicesListOptions word the card; Seen and Label are formats.
type DevicesListOptions struct{ Title, Remove, Empty, Seen, Label string }

// DevicesList removes devices; cue Delete.
func DevicesList(devices *ui.Signal[[]Device], o DevicesListOptions) ui.Element {
	if devices == nil {
		panic("account: DevicesList needs devices")
	}
	all := listed("DevicesList", devices.Get, func(d Device) string { return d.ID }, func(list []Device) {
		for _, d := range list {
			if d.Name == "" || d.Last == "" {
				panic(fmt.Sprintf("account: DevicesList %q needs a name and last seen", d.ID))
			}
		}
	})
	def(&o.Title, "Devices")
	def(&o.Remove, "Remove")
	def(&o.Empty, "No remembered devices")
	def(&o.Seen, "Last seen %s")
	def(&o.Label, "%s %s")
	root := card().Role(ui.RoleList)
	return root.Children(func() {
		counted("laptop", o.Title, all.size)
		list(all.empty, "laptop", o.Empty, func(stagger func(ui.Element) ui.Element) {
			all.each(func(id string, item func() Device) {
				stagger(listRow()).Children(func() {
					tile(func() string {
						mark := item().Icon
						def(&mark, "laptop")
						return mark
					}, always(s.Palette.Accent), 9)
					lines(func() {
						headline(func() string { return item().Name })
						meta(func() string { return fmt.Sprintf(o.Seen, item().Last) }).Style(filled)
					})
					label := func() string { return fmt.Sprintf(o.Label, o.Remove, item().Name) }
					roundButton(label, removing, func() { glyph("trash-2", 16) }).OnClick(func() {
						remove(devices, all.index(id))
						root.SetChanged()
						sound.Play(sound.Delete)
						kit.Log("DevicesList", "removed", "count", len(devices.Peek()))
					})
				})
			})
		})
	})
}
