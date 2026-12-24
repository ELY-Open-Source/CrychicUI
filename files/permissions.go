package files

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PermissionRole is a file access level.
type PermissionRole uint8

// Access levels.
const (
	Viewer PermissionRole = iota
	Editor
	Owner
)

// PermissionsOptions name the roles and say what each may do.
type PermissionsOptions struct {
	Viewer, Editor, Owner             string
	ViewerNote, EditorNote, OwnerNote string
}

var (
	roleLook = s.Of(boxLook, filled, s.Checked(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.08))))
	roleTile = s.Of(snappy, s.Background(s.Palette.TextMuted.Alpha(0.12)), s.TextColor(s.Palette.TextMuted))
	roleOn   = s.Of(s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))
	ringLook = s.Of(snappy, round, s.BorderColor(s.Palette.Border))
	dotLook  = s.Of(round, s.Background(s.Palette.Accent), ui.Animate(&ui.Transition{Animation: ui.Bouncy}), s.Scale(0))
)

// Permissions picks owner, editor or viewer; cue Select.
func Permissions(label string, role *ui.Signal[PermissionRole], o PermissionsOptions) ui.Element {
	bad := fmt.Sprintf("files: Permissions %q needs a label and a known role", label)
	if label == "" {
		panic(bad)
	}
	known(role, Owner, bad)
	def(&o.Viewer, "Viewer")
	def(&o.Editor, "Editor")
	def(&o.Owner, "Owner")
	def(&o.ViewerNote, "Can view and comment")
	def(&o.EditorNote, "Can edit and share")
	def(&o.OwnerNote, "Full control, including deleting")
	root, stagger := ui.Column().BaseStyle(s.Gap(6)).Style(filled).FocusGroup(ui.Vertical).Role(ui.RoleRadioGroup).Label(label), kit.Stagger()
	return root.Children(func() {
		for _, it := range []struct {
			role              PermissionRole
			name, note, glyph string
		}{{Owner, o.Owner, o.OwnerNote, "crown"}, {Editor, o.Editor, o.EditorNote, "pencil"}, {Viewer, o.Viewer, o.ViewerNote, "eye"}} {
			on := is(role, it.role)
			row := ui.ButtonBase().Label(it.name).Description(it.note).Checked(on).Role(ui.RoleRadio).
				BaseStyle(line, s.Gap(12), s.Padding(10, 12)).Style(roleLook, s.Radius(kit.Radius(1)))
			pick(root, row, role, it.role, sound.Select, func() { kit.Log("Permissions", "selected", "role", int(it.role)) })
			stagger(kit.Press(row)).Children(func() {
				ui.Box().BaseStyle(center, s.Size(32, 32)).Style(roleTile, s.Radius(kit.Radius(1)), s.When(on, roleOn)).
					Children(func() { mark(it.glyph, 16) })
				ui.Column().Style(grown).Children(func() {
					text(it.name, 0.9, bold)
					muted(it.note, 0.8)
				})
				ui.Box().BaseStyle(center, s.Size(18, 18)).Style(ringLook, s.BorderWidth(kit.Space(0.5)), s.When(on, s.BorderColor(s.Palette.Accent))).Children(func() {
					ui.Box().BaseStyle(s.Size(9, 9)).Style(dotLook, s.When(on, s.Scale(1)))
				})
			})
		}
	})
}
