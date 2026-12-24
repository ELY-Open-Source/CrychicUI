package mail

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	videoBase = s.Of(middle, s.Height(120))
	nameBase  = s.Of(across, s.Gap(4), s.Padding(2, 8))
	nameLook  = s.Of(s.Position(s.Absolute), pill, s.Background(s.Palette.Text.Alpha(0.55)), s.TextColor(s.Palette.Background))
)

// VideoGrid shows participant tiles and speaker rings.
func VideoGrid[V ui.ListValue[Participant]](participants V) ui.Element {
	const want = "mail: VideoGrid needs participants"
	read := kit.List[Participant](participants)
	if read == nil {
		panic(want)
	}
	list := listed(read, participantID, func(all []Participant) {
		if len(all) == 0 {
			panic(want)
		}
		for _, p := range all {
			if p.Name == "" {
				panic(fmt.Sprintf("mail: VideoGrid participant %q needs a name", p.ID))
			}
		}
		unique("VideoGrid", column(all, participantID))
	})
	columns := func() s.TrackList {
		switch n := len(list.all.Get()); {
		case n == 1:
			return s.Repeat(1, s.Fr(1))
		case n <= 4:
			return s.Repeat(2, s.Fr(1))
		}
		return s.Repeat(3, s.Fr(1))
	}
	return ui.Box().BaseStyle(s.Gap(8)).Style(filled, s.Columns(columns)).Role(ui.RoleGroup).Children(func() {
		stagger := kit.Stagger()
		list.each(func(_ string, p func() Participant) {
			face := ui.Box().BaseStyle(videoBase).Style(s.MinWidth(0), eased, s.Radius(kit.Radius(1)), s.BorderWidth(kit.Space(0.5)),
				s.BorderColor(speakerInk(p)), s.Background(mix(s.Palette.Text, s.Palette.Accent, 0.12)))
			size, widest, inset := face.Size(), kit.Space(30), kit.Space(10)
			// Insets, pill padding, icon and gap around the name.
			room := func() float32 { return min(widest(), max(0, size.Get().Width-inset()-12)) }
			stagger(face).Children(func() {
				name := func() string { return p().Name }
				avatar(name, 14)
				ui.Box().BaseStyle(nameBase).Style(nameLook, s.Left(kit.Space(2)), s.Bottom(kit.Space(2))).Children(func() {
					ui.Show(func() bool { return p().Muted }, func() {
						glyph("mic-off", 12).Style(s.TextColor(mix(s.Palette.Danger, s.Palette.Background, 0.3)))
					}, func() {
						ui.Show(func() bool { return p().Speaking }, func() { glyph("audio-lines", 12) })
					})
					text(name, 0.72, bold, kept, cut, s.MaxWidth(room))
				})
			})
		})
	})
}
