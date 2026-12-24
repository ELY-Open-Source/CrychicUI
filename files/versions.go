package files

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VersionItem describes one stored file version.
type VersionItem struct {
	ID, Author string
	Modified   time.Time
	Size       int64
	Current    bool
}

// VersionsOptions word the versions.
type VersionsOptions struct {
	Restore, Current string
	FormatDate       func(t time.Time) string
}

// Versions shows file versions on a rail; cue Success.
func Versions[V ui.ListValue[VersionItem]](label string, versions V, onRestore func(id string), o VersionsOptions) ui.Element {
	bad := fmt.Sprintf("files: Versions %q needs versions and a restore index or -1", label)
	if onRestore == nil {
		panic(fmt.Sprintf("files: Versions %q requires non-nil onRestore", label))
	}
	all := follow("Versions", label, bad, versions, func(v VersionItem) string { return v.ID }, func(now []VersionItem) {
		seen := map[string]bool{}
		for _, v := range now {
			if v.ID == "" || seen[v.ID] || v.Size < 0 {
				panic(fmt.Sprintf("files: Versions %q needs unique IDs and sizes not below zero", label))
			}
			seen[v.ID] = true
		}
	})
	def(&o.Restore, "Restore")
	def(&o.Current, "Current")
	if o.FormatDate == nil {
		o.FormatDate = func(t time.Time) string { return t.Format("Jan 2, 15:04") }
	}
	root, stagger := card().BaseStyle(s.Padding(4, 0)).Role(ui.RoleList).Label(label), kit.Stagger()
	return root.Children(func() {
		rows(all, func(id string, now *ui.Memo[VersionItem]) {
			stagger(ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(12), s.Padding(0, 12)).Style(filled)).Children(func() {
				rail(all, id, now)
				ui.Box().BaseStyle(across, s.Gap(10), s.Padding(8, 0)).Style(grown).Children(func() {
					versionText(now, o)
					ui.Show(func() bool { return !now.Get().Current }, func() {
						restore(fixed(o.Restore+" "+id), o.Restore, "history", func() {
							sound.Play(sound.Success)
							kit.Log("Versions", "restored", "index", all.Peek().place(id))
							onRestore(id)
						})
					})
				})
			})
		})
	})
}

// rail is a version's dot on the line through all.
func rail(all *ui.Memo[table[VersionItem]], id string, now *ui.Memo[VersionItem]) {
	joined := func(on func(place, last int) bool) s.Attr {
		return s.Background(func() s.Color {
			t := all.Get()
			return s.Palette.Border.Alpha(unit(on(t.place(id), len(t.ids)-1)))
		})
	}
	ui.Column().BaseStyle(s.Align(s.Center), s.Width(16)).Style(whole).Children(func() {
		ui.Box().BaseStyle(s.Height(12)).Style(s.Width(1), joined(func(place, _ int) bool { return place > 0 }))
		ui.Box().BaseStyle(s.Size(10, 10)).Style(whole, round, s.BorderWidth(kit.Space(0.5)), s.BorderColor(s.Palette.Background),
			s.Background(func() s.Color {
				if now.Get().Current {
					return s.Palette.Accent
				}
				return s.Palette.TextMuted
			}))
		ui.Box().Style(s.Width(1), s.Grow(1), joined(func(place, last int) bool { return place < last }))
	})
}

// versionText is a version's name, author, date and size.
func versionText(now *ui.Memo[VersionItem], o VersionsOptions) {
	author := func() string { return now.Get().Author }
	ui.Column().BaseStyle(s.Gap(2)).Style(grown).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8)).Children(func() {
			text(func() string { return now.Get().ID }, 0.8, mono, bold, whole)
			ui.Show(func() bool { return now.Get().Current }, func() { kit.Chip(o.Current, s.Palette.Accent) })
		})
		ui.Box().BaseStyle(across, s.Gap(6)).Children(func() {
			ui.Show(func() bool { return author() != "" }, func() {
				display.Avatar(author, nil).Style(s.Size(kit.Space(4.5)), s.FontSize(kit.Rem(0.5)), whole)
				muted(author, 0.75, whole)
				between(0.75)
			})
			muted(func() string { return o.FormatDate(now.Get().Modified) }, 0.75, whole)
			between(0.75)
			sizeText(func() int64 { return now.Get().Size }, 0.75)
		})
	})
}
