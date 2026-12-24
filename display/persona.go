package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var personaBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.AlignSelf(s.Start), s.Gap(12))

// Persona is an avatar, name and role fading in.
func Persona[N, R ui.StringValue](name N, role R, image func() *ui.Bitmap) ui.Element {
	who := text(name, "Persona", "name")
	need(role, named("Persona", ui.Untrack(who)), "role")
	root := ui.Box().BaseStyle(personaBase).Children(func() {
		avatarCircle(who, image, 32)
		ui.Column().BaseStyle(s.Gap(2)).Children(func() {
			ui.Text(who).Style(s.FontWeight(s.Bold))
			kit.Muted(role).Style(s.FontSize(kit.Rem(0.85)))
		})
	})
	return kit.Arrive(root, kit.From{Fade: 1}, 0)
}
