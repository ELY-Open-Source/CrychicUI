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
		ui.Column().BaseStyle(s.Padding(4)).Style(filled).Children(func() {
			folderTree(root, func() []string { return all.Get().ids }, target, o.Title, stagger, func(folder string) int {
				return all.Peek().place(folder)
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

// folderTree nests each path under its nearest listed folder.
func folderTree(root ui.Element, paths func() []string, target *ui.Signal[string], title string,
	stagger func(ui.Element) ui.Element, place func(string) int) {
	// kids lists each folder's subfolders; "" holds the roots.
	kids := ui.NewMemoFunc(func() map[string][]string {
		ids, out := paths(), map[string][]string{}
		for _, path := range ids {
			up := path
			for i := strings.LastIndexByte(up, '/'); i >= 0; i = strings.LastIndexByte(up, '/') {
				if up = up[:i]; slices.Contains(ids, up) {
					break
				}
			}
			if up == path || !slices.Contains(ids, up) {
				up = ""
			}
			out[up] = append(out[up], path)
		}
		return out
	}, nil)
	open := ui.NewSet(ui.Untrack(paths)...)
	ui.WatchFunc(paths, func(ids, _ []string) { open.Replace(ids...) }, nil)
	start := target.Peek()
	if roots := ui.Untrack(kids.Get)[""]; start == "" && len(roots) > 0 {
		start = roots[0]
	}
	cursor := ui.NewSignal(start)
	ui.Watch(target.Get, func(folder, _ string) {
		if folder == "" {
			return
		}
		cursor.Set(folder)
		for _, path := range paths() {
			if strings.HasPrefix(folder, path+"/") {
				open.Add(path)
			}
		}
	})
	// The target is the selection, whatever the list chooses.
	picked := ui.NewSet[string]()
	ui.WatchFunc(func() []string {
		picked.Keys()
		return []string{target.Get()}
	}, func(ids, _ []string) { picked.Replace(ids...) }, nil)
	choose := func(folder string) {
		cursor.Set(folder)
		if target.Peek() == folder {
			return
		}
		target.Set(folder)
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("MoveDialog", "target", "index", place(folder))
	}
	tree := ui.TreeBase(func() []string { return kids.Get()[""] }, same, func(folder string) []string { return kids.Get()[folder] },
		func(folder string, r ui.TreeRow) {
			depth, on := strings.Count(folder, "/"), is(target, folder)
			cursorTint := s.When(r.Focused, s.Background(s.Palette.Accent.Alpha(0.14)))
			kit.Press(r.Element().Checked(on)).Style(cursorTint).OnClick(func() { choose(folder) })
			row := ui.Row().BaseStyle(line, s.Gap(8), s.Padding(5, 8, 5, 8+20*float32(depth))).
				Style(filled, rowLook, s.Radius(kit.Radius(1))).Role(ui.RoleNone).Checked(on)
			stagger(row).Children(func() {
				fold := r.Arrow().Style(s.Size(14, 14), whole)
				if r.HasChildren() {
					fold.Children(func() {
						mark("chevron-right", 14, s.TextColor(s.Palette.TextMuted), s.When(r.Expanded, s.Rotate(90)))
					})
				}
				swap(folderGlyph(on), 16, s.TextColor(func() s.Color {
					if on() {
						return s.Palette.Accent
					}
					return s.Palette.Warning
				}))
				text(folder[strings.LastIndex(folder, "/")+1:], 0.85, grown, single, s.When(on, bold))
			})
		})
	tree.Expanded(open).SelectMany(picked).Select(cursor).RowLabel(same).OnActivate(choose).Label(title).Style(filled)
	tree.Multiselectable(false)
	tree.SelectionColor(s.Palette.Accent.Alpha(0))
	tree.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeySpace || k.Mods != 0 || !tree.Focused() {
			return false
		}
		if at := cursor.Peek(); slices.Contains(ui.Untrack(paths), at) {
			choose(at)
		}
		return true
	})
}
