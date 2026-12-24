package files

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MoveDialogOptions word the dialog.
type MoveDialogOptions struct {
	Title, Move string
	// To words the chosen target, "%s" taking its path.
	To string
}

// MoveDialog chooses a target folder from a tree; cue Drop.
func MoveDialog[V ui.ListValue[string]](label string, folders V, target *ui.Signal[string], onMove func(folder string), o MoveDialogOptions) ui.Element {
	bad := fmt.Sprintf("files: MoveDialog %q needs folders and a target or -1", label)
	read := kit.List[string](folders)
	if read == nil {
		panic(bad)
	}
	all := follow("MoveDialog", label, bad, func() []string {
		now := read()
		for i, f := range now {
			if f == "" || slices.Contains(now[:i], f) || strings.HasPrefix(f, "/") || strings.HasSuffix(f, "/") {
				panic(fmt.Sprintf("files: MoveDialog %q needs unique relative folder paths", label))
			}
		}
		return now
	}, same, func([]string) {})
	oneOf(all, target, bad)
	if onMove == nil {
		panic(fmt.Sprintf("files: MoveDialog %q requires non-nil onMove", label))
	}
	def(&o.Title, "Choose a destination")
	def(&o.Move, "Move")
	def(&o.To, "Move to %s")
	root, stagger := card().Role(ui.RoleDialog).Label(label), kit.Stagger()
	return kit.Arrive(root, kit.From{Y: 8, Scale: 0.98, Fade: 1}, 0).Children(func() {
		kit.CardHead("folder-input", o.Title, nil)
		ui.Column().BaseStyle(s.Padding(4)).Style(filled).FocusGroup(ui.Vertical).Role(ui.RoleTree).Label(o.Title).Children(func() {
			ui.For(func() []string { return all.Get().ids }, same, func(folder string) {
				depth, on := strings.Count(folder, "/"), is(target, folder)
				row := ui.ButtonBase().Label(folder).Checked(on).Role(ui.RoleTreeItem).Level(depth+1).
					BaseStyle(line, s.Gap(8), s.Padding(5, 8, 5, 8+20*float32(depth))).Style(rowLook, s.Radius(kit.Radius(1)))
				pick(root, row, target, folder, sound.Select, func() { kit.Log("MoveDialog", "target", "index", all.Peek().place(folder)) })
				stagger(kit.Press(row)).Children(func() {
					swap(folderGlyph(on), 16, s.TextColor(func() s.Color {
						if on() {
							return s.Palette.Accent
						}
						return s.Palette.Warning
					}))
					text(folder[strings.LastIndex(folder, "/")+1:], 0.85, grown, single, s.When(on, bold))
				})
			})
		})
		ui.Box().BaseStyle(across, s.Gap(8), s.Padding(8, 12)).Style(filled, above, s.Background(s.Palette.Surface)).Children(func() {
			muted(func() string {
				if target.Get() == "" {
					return ""
				}
				return fmt.Sprintf(o.To, target.Get())
			}, 0.8, grown, single).ContentTransition(ui.ContentTransition{})
			solid(o.Move, func() {
				sound.Play(sound.Drop)
				kit.Log("MoveDialog", "moved", "target", all.Peek().place(target.Peek()))
				onMove(target.Peek())
			}).Disabled(func() bool { return target.Get() == "" })
		})
	})
}
