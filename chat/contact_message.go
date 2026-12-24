package chat

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContactMessageOptions name the add button.
type ContactMessageOptions struct {
	Add, Added string
}

var (
	addBase = s.Of(across, kept, s.Gap(6), s.Padding(6, 12))
	addLook = s.Of(pill, blushing, s.BorderWidth(1), s.BorderColor(s.Palette.Accent),
		s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
)

// ContactMessage is a contact card in a bubble with add.
func ContactMessage(name string, image func() *ui.Bitmap, added *ui.Signal[bool], o ContactMessageOptions) ui.Element {
	if name == "" || added == nil {
		panic(fmt.Sprintf("chat: ContactMessage %q needs a name and added", name))
	}
	def(&o.Add, "Add")
	def(&o.Added, "Added")
	label := pick(added.Get, o.Added, o.Add)
	root := kit.Arrive(shellRow(12), rising, 0)
	return root.Children(func() {
		display.Avatar(name, image)
		ui.Text(name).Style(bold, flexible)
		pressable(addBase, label, addLook).Checked(added).OnClick(func() {
			added.Set(!added.Peek())
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("ContactMessage", "added", "on", added.Peek())
		}).Children(func() {
			swapping(pick(added.Get, "check", "user-plus"))
			fading(label).Style(bold, rem(0.9))
		})
	})
}
