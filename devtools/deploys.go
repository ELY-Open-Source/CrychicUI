package devtools

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeployRecord is one past deploy.
type DeployRecord struct {
	ID, Version, Commit, Author, When string
	Current, Failed                   bool
}

// DeploysOptions word the panel; Label takes action and version.
type DeploysOptions struct{ Title, Current, Failed, Rollback, Label string }

// Deploys lists deploy history with rollback; cue Warning.
func Deploys[V ui.ListValue[DeployRecord]](deploys V, rollback *ui.Signal[string], o DeploysOptions) ui.Element {
	read, id := listed[DeployRecord](deploys), func(d DeployRecord) string { return d.ID }
	now := checked(func() []DeployRecord {
		all := read()
		if len(all) == 0 || rollback == nil {
			panic("devtools: Deploys needs deploys and a rollback target")
		}
		current := 0
		for _, d := range all {
			if d.Version == "" || d.Commit == "" || d.Author == "" || d.When == "" || d.Current && d.Failed {
				panic(fmt.Sprintf("devtools: Deploys %q needs a version, commit, author and time, and cannot be current and failed", d.ID))
			}
			if d.Current {
				current++
			}
		}
		unique("Deploys", column(all, id))
		if current != 1 {
			panic(fmt.Sprintf("devtools: Deploys needs one current deploy, has %d", current))
		}
		return all
	})
	def(&o.Title, "Deploys")
	def(&o.Current, "Current")
	def(&o.Failed, "Failed")
	def(&o.Rollback, "Roll back")
	def(&o.Label, "%s to %s")
	root := card(ui.RoleList)
	return root.Children(func() {
		kit.CardHead("history", o.Title, nil)
		ui.Column().BaseStyle(s.Padding(12, 16)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, id, func(k string, d func() DeployRecord) {
				at := place(now.Get, id, k)
				row := ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(12)).Style(filled)
				arrive(row).Children(func() {
					deployRail(d, func() bool { return at() == len(now.Get())-1 })
					ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(8), s.Align(s.Start), s.Padding(0, 0, 12, 0)).Style(flexible).Children(func() {
						deployWords(d)
						deployAction(d, o, func() {
							rollback.Set(k)
							root.SetChanged()
							sound.Play(sound.Warning)
							kit.Log("Deploys", "rollback", "index", ui.Untrack(at))
						})
					})
				})
			})
		})
	})
}

// deployRail is a dot and the line below it.
func deployRail(d func() DeployRecord, last func() bool) {
	ink := func() s.Color {
		switch v := d(); {
		case v.Current:
			return s.Palette.Success
		case v.Failed:
			return s.Palette.Danger
		}
		return s.Palette.TextMuted
	}
	ui.Column().BaseStyle(s.Width(12), s.Align(s.Center), s.Padding(6, 0, 0, 0)).Style(kept).Children(func() {
		edge := kit.Space(0.75)
		light(ink, 3).Style(s.BorderColor(s.Palette.Success.Alpha(0.3)),
			s.BorderWidth(func() float32 { return edge() * unit(d().Current) }))
		ui.Show(func() bool { return !last() }, func() {
			ui.Box().BaseStyle(s.MinHeight(12)).Style(s.Width(1), s.Grow(1), s.Background(s.Palette.Border))
		})
	})
}

// deployWords is a deploy's version, commit, author and time.
func deployWords(d func() DeployRecord) {
	ui.Column().BaseStyle(wordBase).Style(flexible).Children(func() {
		ui.Box().BaseStyle(metaBase).Style(filled).Children(func() {
			ui.Text(func() string { return d().Version }).Style(rem(0.85), bold, kept)
			ui.Text(func() string { return d().Commit }).Style(mono, rem(0.7), muted, thin)
		})
		ui.Box().BaseStyle(metaBase).Style(filled).Children(func() {
			kit.Muted(func() string { return d().Author }).Style(rem(0.75), thin)
			dot()
			kit.Muted(func() string { return d().When }).Style(rem(0.75), thin)
		})
	})
}

// deployAction is a state chip, or the rollback button.
func deployAction(d func() DeployRecord, o DeploysOptions, back func()) {
	ui.Show(func() bool { return d().Current }, func() {
		kit.Chip(o.Current, s.Palette.Success)
	}, func() {
		ui.Show(func() bool { return d().Failed }, func() {
			kit.Chip(o.Failed, s.Palette.Danger)
		}, func() {
			outline(func() string { return fmt.Sprintf(o.Label, o.Rollback, d().Version) }, o.Rollback, "undo-2", s.Palette.Warning, back)
		})
	})
}
