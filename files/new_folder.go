package files

import (
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NewFolderOptions word the new folder row.
type NewFolderOptions struct {
	Label, Placeholder, Create, Invalid string
}

// NewFolder names and submits a new folder; cue Pop.
func NewFolder(name *ui.Signal[string], onCreate func(name string), o NewFolderOptions) ui.Element {
	if name == nil {
		panic("files: NewFolder needs a bound name")
	}
	if onCreate == nil {
		panic("files: NewFolder requires non-nil onCreate")
	}
	def(&o.Label, "New folder")
	def(&o.Placeholder, "Folder name")
	def(&o.Create, "Create")
	def(&o.Invalid, `Names cannot contain / or \`)
	slashed := func() bool { return strings.ContainsAny(name.Get(), `/\`) }
	valid := func() bool { return strings.TrimSpace(name.Get()) != "" && !slashed() }
	root := card().BaseStyle(s.Gap(6), s.Padding(10, 10, 10, 12)).Role(ui.RoleGroup).Label(o.Label)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(10)).Style(filled).Children(func() {
			ui.Box().BaseStyle(center, s.Size(32, 32)).Style(s.Radius(kit.Radius(1)), s.Background(s.Palette.Warning.Alpha(0.14)), s.TextColor(s.Palette.Warning)).
				Children(func() { mark("folder-plus", 16) })
			var in, create ui.Element
			submit := func() {
				if !ui.Untrack(valid) {
					return
				}
				sound.Play(sound.Pop)
				kit.Log("NewFolder", "created", "runes", utf8.RuneCountInString(name.Peek()))
				onCreate(name.Peek())
				// Create turns off under the focus.
				if create.Focused() && !ui.Untrack(valid) {
					in.Focus()
				}
			}
			in = ui.TextInput(name).OnSubmit(submit).Label(o.Placeholder).Placeholder(o.Placeholder).Style(s.Grow(1)).
				OnChange(func() { root.SetChanged() })
			create = solid(o.Create, submit).Disabled(func() bool { return !valid() })
		})
		ui.Show(slashed, func() {
			ui.Box().BaseStyle(across, s.Gap(6), s.Padding(0, 0, 0, 42)).Style(kit.Enter).Children(func() {
				mark("circle-x", 12, s.TextColor(s.Palette.Danger))
				text(o.Invalid, 0.75, s.TextColor(s.Palette.Danger))
			})
		})
	})
}
