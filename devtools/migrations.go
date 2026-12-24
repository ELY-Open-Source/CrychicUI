package devtools

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Migration is one schema change; At is when applied.
type Migration struct {
	ID, Name, At string
	Applied      bool
}

// MigrationsOptions word the panel; Applied and Pending take counts.
type MigrationsOptions struct{ Title, Applied, Pending, Next string }

// Migrations shows applied and pending schema changes.
func Migrations[V ui.ListValue[Migration]](migrations V, o MigrationsOptions) ui.Element {
	def(&o.Title, "Migrations")
	read, id := listed[Migration](migrations), func(m Migration) string { return m.ID }
	count := func(all []Migration) (n int) {
		for _, m := range all {
			if m.Applied {
				n++
			}
		}
		return n
	}
	now := checked(func() []Migration {
		all := read()
		if len(all) == 0 {
			panic(fmt.Sprintf("devtools: Migrations %q needs migrations", o.Title))
		}
		for i, m := range all {
			if m.Name == "" || m.Applied && m.At == "" {
				panic(fmt.Sprintf("devtools: Migrations %q needs a name, and a time once applied", m.ID))
			}
			if m.Applied && i > count(all[:i]) {
				panic(fmt.Sprintf("devtools: Migrations %q is applied after a pending one", m.ID))
			}
		}
		unique("Migrations", column(all, id))
		return all
	})
	def(&o.Applied, "%d applied")
	def(&o.Pending, "%d pending")
	def(&o.Next, "Next")
	applied := func() int { return count(now.Get()) }
	pending := func() int { return len(now.Get()) - applied() }
	return card(ui.RoleList).Children(func() {
		kit.CardHead("layers", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Applied, applied()) }, s.Palette.Success)
			ui.Show(func() bool { return pending() > 0 }, func() {
				kit.Chip(func() string { return fmt.Sprintf(o.Pending, pending()) }, s.Palette.Warning)
			})
		})
		ui.Column().BaseStyle(s.Padding(8, 12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, id, func(k string, m func() Migration) {
				at := place(now.Get, id, k)
				row := ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(12)).Style(filled)
				arrive(row).Children(func() {
					migrationRail(m, at, now.Get)
					migrationWords(k, m, func() bool { return !m().Applied && at() == applied() }, o)
				})
			})
		})
	})
}

// migrationRail is a mark and the line below it.
func migrationRail(m func() Migration, at func() int, all func() []Migration) {
	ui.Column().BaseStyle(s.Width(20), s.Align(s.Center)).Style(kept).Children(func() {
		ui.Show(func() bool { return m().Applied }, func() {
			kit.Arrive(glyph("circle-check", 18).Style(s.TextColor(s.Palette.Success)), kit.From{Scale: 0.5, Fade: 1},
				time.Duration(max(0, ui.Untrack(at)))*60*time.Millisecond)
		}, func() {
			glyph("circle-dashed", 18).Style(s.TextColor(s.Palette.Warning))
		})
		ui.Show(func() bool { return at() < len(all())-1 }, func() {
			ui.Box().BaseStyle(s.MinHeight(12)).Style(s.Width(1), s.Grow(1), s.Background(func() s.Color {
				if m().Applied && nth(all(), at()+1).Applied {
					return s.Palette.Success.Alpha(0.5)
				}
				return s.Palette.Border
			}))
		})
	})
}

// migrationWords is a migration's name, ID and time.
func migrationWords(id string, m func() Migration, next func() bool, o MigrationsOptions) {
	ui.Column().BaseStyle(wordBase, s.Padding(0, 0, 12, 0)).Style(flexible).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			ui.Text(func() string { return m().Name }).Style(rem(0.82), bold, restLine)
			ui.Show(next, func() { kit.Chip(o.Next, s.Palette.Warning) })
		})
		ui.Box().BaseStyle(metaBase).Style(filled).Children(func() {
			kit.Muted(id).Style(mono, rem(0.68), thin)
			ui.Show(func() bool { return m().Applied }, func() {
				dot()
				kit.Muted(func() string { return m().At }).Style(rem(0.68), kept)
			})
		})
	})
}
