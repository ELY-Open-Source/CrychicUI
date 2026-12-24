package game

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Level is one level tile; Stars is 0 to 3.
type Level struct {
	ID, Name string
	Stars    int
	Locked   bool
}

// LevelPickOptions word the grid; Label and Locked take the name.
type LevelPickOptions struct {
	Title, Label, Locked, Total string
	Columns                     int
}

// LevelPick is a grid of starred levels; cue Select.
func LevelPick[L ui.ListValue[Level]](levels L, picked *ui.Signal[string], o LevelPickOptions) ui.Element {
	def(&o.Title, "Levels")
	bad := fmt.Sprintf("game: LevelPick %q needs levels and a pick in range", o.Title)
	read, id := kit.List[Level](levels), func(l Level) string { return l.ID }
	if picked == nil || read == nil || o.Columns < 0 {
		panic(bad)
	}
	now := checked(read, id, fmt.Sprintf("game: LevelPick %q", o.Title), func(all []Level) {
		at := slices.IndexFunc(all, func(l Level) bool { return l.ID == picked.Get() })
		if len(all) == 0 || at < 0 && picked.Get() != "" {
			panic(bad)
		}
		for _, l := range all {
			if l.Stars < 0 || l.Stars > 3 || l.Locked && l.Stars > 0 {
				panic(fmt.Sprintf("game: LevelPick %q needs 0 to 3 stars, and none while locked", l.Name))
			}
		}
		unique("LevelPick", names(all, func(l Level) string { return l.Name }))
		if at >= 0 && all[at].Locked {
			panic(fmt.Sprintf("game: LevelPick %q pick %q is locked", o.Title, all[at].Name))
		}
	})
	def(&o.Label, "Level %s")
	def(&o.Locked, "Level %s, locked")
	def(&o.Total, "%d / %d")
	if o.Columns == 0 {
		o.Columns = 4
	}
	root := card().Role(ui.RoleGroup).Label(o.Title)
	return root.Children(func() {
		kit.CardHead("map", o.Title, func() {
			ui.Box().BaseStyle(across, s.Gap(4)).Children(func() {
				stars(always(1), 3)
				kit.Muted(func() string {
					total := 0
					for _, l := range now.Get() {
						total += l.Stars
					}
					return fmt.Sprintf(o.Total, total, 3*len(now.Get()))
				}).Style(rem(0.72), bold, kept)
			})
		})
		ui.Box().BaseStyle(s.Columns(s.Repeat(o.Columns, s.Fr(1))), s.Gap(8), s.Padding(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, id, func(id string, at func() int, level func() Level) {
				arrive(levelTile(level, func() bool { return picked.Get() == id })).Label(func() string {
					if level().Locked {
						return fmt.Sprintf(o.Locked, level().Name)
					}
					return fmt.Sprintf(o.Label, level().Name)
				}).OnClick(func() {
					if picked.Peek() == id || ui.Untrack(level).Locked {
						return
					}
					picked.Set(id)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("LevelPick", "picked", "index", ui.Untrack(at))
				})
			})
		})
	})
}

// levelTile is a level's name and stars, or a lock.
func levelTile(level func() Level, on func() bool) ui.Element {
	locked, lit := func() bool { return level().Locked }, s.Palette.Accent.Alpha(0.12)
	b := kit.Press(ui.ButtonBase().BaseStyle(centered, s.Gap(4)).Style(s.AspectRatio(1), s.Radius(kit.Radius(1.2)), s.BorderWidth(1),
		s.BorderColor(either(on, s.Palette.Accent, s.Palette.Border)),
		fill(either(on, lit, s.Palette.SurfaceHover.Alpha(0.6)), either(on, lit, s.Palette.SurfaceHover)))).
		Disabled(locked).Checked(on)
	return b.Children(func() {
		ui.Show(locked, func() { glyph("lock", 18).Style(inked(s.Palette.TextMuted)) }, func() {
			ui.Text(func() string { return level().Name }).BaseStyle(s.MaxWidth(64)).
				Style(rem(1.05), bold, s.SingleLine(true), s.TextColor(either(on, s.Palette.Accent, s.Palette.Text)))
			stars(func() int { return level().Stars }, 2.5)
		})
	})
}
