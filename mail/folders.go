package mail

import (
	"cmp"
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Folder is a folder and unread count; Icon optional.
type Folder struct {
	ID, Name, Icon string
	Count          int
}

// Folders selects mail folders with counts; cue Select.
func Folders[V ui.ListValue[Folder]](folders V, selected *ui.Signal[string]) ui.Element {
	const want = "mail: Folders needs folders and selection"
	read, id := kit.List[Folder](folders), func(f Folder) string { return f.ID }
	if read == nil || selected == nil {
		panic(want)
	}
	list := listed(read, id, func(all []Folder) {
		if len(all) == 0 {
			panic(want)
		}
		for _, folder := range all {
			if folder.Name == "" || folder.Count < 0 {
				panic(fmt.Sprintf("mail: Folders has an invalid folder %q", folder.ID))
			}
		}
		unique("Folders", column(all, id))
	})
	root := ui.Column().BaseStyle(s.Gap(2)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		stagger := kit.Stagger()
		list.each(func(id string, folder func() Folder) {
			name, on := func() string { return folder().Name }, func() bool { return selected.Get() == id }
			r := row(name, on, choose(root, selected, id, func() { kit.Log("Folders", "selected", "index", list.index(id)) }))
			stagger(r.Style(s.TextColor(s.Palette.Text), s.Checked(s.TextColor(s.Palette.Accent)))).Children(func() {
				bar(s.Gap(10)).Style(filled).Children(func() {
					ui.Icon(func() *ui.SVG { return icon.Must(cmp.Or(folder().Icon, "folder")) }).Style(s.Size(16), kept)
					text(name, 0.85, rest, cut, s.When(on, bold))
					ui.Show(func() bool { return folder().Count > 0 }, func() {
						kit.Chip(func() string { return fmt.Sprint(folder().Count) }, pick(on, s.Palette.Accent, s.Palette.TextMuted))
					})
				})
			})
		})
	})
}
