package files

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConflictChoice is a conflict resolution.
type ConflictChoice uint8

// Conflict resolutions.
const (
	ConflictNone ConflictChoice = iota
	KeepMine
	KeepTheirs
	KeepBoth
)

// ConflictOptions word the two copies and the choices.
type ConflictOptions struct {
	Yours, Theirs, Mine, KeepTheirs, Both string
	FormatDate                            func(t time.Time) string
}

var (
	copyLook = s.Of(snappy, s.Grow(1), s.Basis(0), s.MinWidth(0), edged, s.Background(s.Palette.Surface))
	copyOn   = s.Of(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.08)))
	keepLook = s.Of(s.Grow(1), s.Basis(0), plainLook,
		s.Checked(s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
)

// Conflict compares two copies, keeping one or both; cue Select.
func Conflict(label string, mine, theirs FileItem, choice *ui.Signal[ConflictChoice], o ConflictOptions) ui.Element {
	validFile("Conflict", mine)
	validFile("Conflict", theirs)
	bad := fmt.Sprintf("files: Conflict %q needs a label and a known choice", label)
	if label == "" {
		panic(bad)
	}
	known(choice, KeepBoth, bad)
	def(&o.Yours, "Your copy")
	def(&o.Theirs, "Their copy")
	def(&o.Mine, "Keep mine")
	def(&o.KeepTheirs, "Keep theirs")
	def(&o.Both, "Keep both")
	if o.FormatDate == nil {
		o.FormatDate = func(t time.Time) string { return t.Format("Jan 2, 15:04") }
	}
	root := kit.Arrive(card(), kit.From{Y: 4, Fade: 1}, 0).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		kit.CardHead("git-compare", label, nil)
		ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(8), s.Padding(12)).Style(filled).Children(func() {
			copyCard(o.Yours, mine, KeepMine, choice, o)
			copyCard(o.Theirs, theirs, KeepTheirs, choice, o)
		})
		keeps := ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(8), s.Padding(0, 12, 12, 12)).Style(filled)
		keeps.FocusGroup(ui.Horizontal).Role(ui.RoleRadioGroup).Label(label).Children(func() {
			for _, it := range []struct {
				choice      ConflictChoice
				name, glyph string
			}{{KeepMine, o.Mine, "user"}, {KeepTheirs, o.KeepTheirs, "cloud"}, {KeepBoth, o.Both, "copy"}} {
				b := ui.ButtonBase().Label(it.name).Checked(is(choice, it.choice)).Role(ui.RoleRadio).
					BaseStyle(center, s.Gap(6), s.Padding(6, 8)).Style(keepLook, s.Radius(kit.Radius(1)))
				pick(root, kit.Press(b), choice, it.choice, sound.Select, func() {
					kit.Log("Conflict", "resolved", "choice", int(it.choice))
				}).Children(func() {
					mark(it.glyph, 14)
					text(it.name, 0.8, bold, whole)
				})
			}
		})
	})
}

// copyCard is one copy, accented while it is kept.
func copyCard(name string, f FileItem, keep ConflictChoice, choice *ui.Signal[ConflictChoice], o ConflictOptions) {
	on := func() bool { return choice.Get() == keep || choice.Get() == KeepBoth }
	ui.Column().BaseStyle(s.Gap(6), s.Padding(10)).Style(copyLook, s.Radius(kit.Radius(1)), s.When(on, copyOn)).Children(func() {
		muted(name, 0.7, bold)
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			fileTile(fixed(f), kit.Space(7))
			ui.Column().Style(grown).Children(func() {
				text(f.Name, 0.8, bold, filled, single)
				ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(4)).Children(func() {
					sizeText(fixed(f.Size), 0.7)
					between(0.7)
					muted(o.FormatDate(f.Modified), 0.7, whole)
				})
			})
		})
	})
}
