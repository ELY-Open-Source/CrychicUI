package data

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Version is a named, dated save with a note.
type Version struct{ ID, Name, When, Note string }

// VersionListOptions tune a VersionList.
type VersionListOptions struct {
	// Restore names the button; Current marks the live one.
	Restore, Current string
}

// VersionList lists versions; restoring makes one current.
func VersionList[V ui.ListValue[Version]](label string, versions V, current *ui.Signal[string], o VersionListOptions) ui.Element {
	name := who("VersionList", label)
	bad := name + " needs versions and a current one"
	if label == "" || current == nil {
		panic(bad)
	}
	f := some(name, bad, versions, func(v Version) string { return v.ID }, func(all []Version) {
		unique("VersionList", label, all, func(v Version) string { return v.Name })
	})
	needs(bad, func() bool {
		_, ok := f.places()[current.Get()]
		return ok
	})
	def(&o.Restore, "Restore")
	def(&o.Current, "Current")
	root := ruledFrame(label)
	return root.Children(func() {
		f.rows(func(v Version) {
			on := func() bool { return current.Get() == v.ID }
			row := ui.Row().BaseStyle(rowBase, s.Padding(10, 12)).Style(filled, snappy, s.When(on, s.Background(s.Palette.Accent.Alpha(0.08))))
			kit.Arrive(row, kit.From{Y: 8, Fade: 1}, f.after(v.ID, 40*time.Millisecond)).Children(func() {
				ui.Column().BaseStyle(stackBase).Style(rest).Children(func() {
					ui.Row().BaseStyle(across, s.Gap(8)).Children(func() {
						ui.Text(v.Name).Style(bold)
						kit.Muted(v.When)
					})
					if v.Note != "" {
						kit.Muted(v.Note)
					}
				})
				ui.Show(on, func() {
					ui.Text(o.Current).BaseStyle(s.Padding(2, 8)).Style(rem(0.8), bold, s.TextColor(s.Palette.Success), s.Radius(999),
						s.Background(s.Palette.Success.Alpha(0.12)))
				}, func() {
					b := kit.Press(ui.ButtonBase().BaseStyle(centered, s.Padding(4, 10)).Label(o.Restore+" "+v.Name)).Style(edge, rounded(1), lights)
					b.OnClick(func() {
						choose(root, current, v.ID, sound.Success, func() { kit.Log("VersionList", "restored", "index", f.index(v.ID)) })
					}).Children(func() { ui.Text(o.Restore).Style(rem(0.85)) })
				})
			})
		})
	})
}
