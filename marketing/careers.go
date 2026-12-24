package marketing

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Opening is one open role.
type Opening struct{ ID, Title, Team, Place, Kind string }

// CareersOptions word the list; Team holds the filter.
type CareersOptions struct {
	Title, All, Empty, Count, One string
	Team                          *ui.Signal[string]
}

var (
	teamBase = s.Of(across, s.Justify(s.Center), s.Padding(4, 12))
	teamLook = s.Of(kept, pill, muted, s.Hover(s.TextColor(s.Palette.Text), s.Background(s.Palette.SurfaceHover)),
		s.Checked(s.TextColor(s.Palette.AccentText), s.Background(s.Palette.Accent)))
	roleBase = s.Of(across, s.Gap(12), s.Padding(12))
	raised   = s.Of(muted, snappy, s.GroupHover(s.X(2), s.Y(-2)))
)

// Careers lists roles by team, opened by ID; cue Tap.
func Careers[V ui.ListValue[Opening]](roles V, opened *ui.Signal[string], o CareersOptions) ui.Element {
	def(&o.Title, "Open roles")
	def(&o.All, "All teams")
	def(&o.Empty, "No open roles right now")
	def(&o.Count, "%d open roles")
	def(&o.One, "%d open role")
	bad := fmt.Sprintf("marketing: Careers %q needs an opened role among its roles", o.Title)
	read := kit.List[Opening](roles)
	if read == nil || opened == nil {
		panic(bad)
	}
	if o.Team == nil {
		o.Team = ui.NewSignal("")
	}
	id := func(r Opening) string { return r.ID }
	list := listed(read, id, func(all []Opening) {
		for _, r := range all {
			if blank(r.Team) || blank(r.Place) || blank(r.Kind) {
				panic(fmt.Sprintf("marketing: Careers %q role %q needs a team, a place and a kind", o.Title, r.Title))
			}
		}
		distinct("Careers", o.Title, all, func(r Opening) string { return r.Title }, id)
		if at := opened.Get(); at != "" && !slices.Contains(column(all, id), at) {
			panic(bad)
		}
	})
	teams := func() []string {
		var names []string
		for _, r := range list.all.Get() {
			if !slices.Contains(names, r.Team) {
				names = append(names, r.Team)
			}
		}
		return names
	}
	shown := listed(func() []Opening {
		var some []Opening
		for _, r := range list.all.Get() {
			if at := o.Team.Get(); at == "" || r.Team == at {
				some = append(some, r)
			}
		}
		return some
	}, id, func([]Opening) {})
	root := card(s.Gap(12), s.Padding(16)).Role(ui.RoleGroup)
	ui.Watch(func() bool { return o.Team.Get() == "" || slices.Contains(teams(), o.Team.Get()) }, func(known, _ bool) {
		if !known {
			o.Team.Set("")
			root.SetChanged()
			kit.Log("Careers", "filter reset")
		}
	})
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			glyph("briefcase", 16).Style(muted)
			say(o.Title, 0.98, bold, restLine)
			kit.Chip(func() string { return counted(len(shown.all.Get()), o.One, o.Count) }, s.Palette.Accent)
		})
		ui.Box().BaseStyle(wrapping, s.Gap(6)).Style(filled).Children(func() {
			ui.For(func() []string { return append([]string{""}, teams()...) }, func(team string) string { return team },
				func(team string) { teamChip(root, team, o, func() int { return slices.Index(teams(), team) + 1 }) })
		})
		ui.Column().BaseStyle(s.Gap(4)).Style(filled).Children(func() {
			ui.Show(func() bool { return len(shown.all.Get()) == 0 }, func() { empty("briefcase", o.Empty) })
			arrive := kit.Stagger()
			shown.each(func(id string, role func() Opening) {
				on := func() bool { return opened.Get() == id }
				b := kit.Press(ui.ButtonBase().BaseStyle(roleBase).Style(filled, edged, s.Radius(kit.Radius(1)), picked, rowLook(on)).
					Label(func() string { return role().Title }).Checked(on).Group())
				kit.OnClick(b, sound.Tap, func() {
					kit.Log("Careers", "opened", "index", shown.index(id))
					if opened.Peek() != id {
						opened.Set(id)
						root.SetChanged()
					}
				})
				arrive(b).Children(func() { roleRow(role) })
			})
		})
	})
}

// teamChip filters by a team; the empty one shows all.
func teamChip(root ui.Element, team string, o CareersOptions, index func() int) {
	name := team
	def(&name, o.All)
	b := kit.Press(ui.ButtonBase().BaseStyle(teamBase).Style(teamLook).Label(name).Checked(func() bool { return o.Team.Get() == team }))
	b.OnClick(func() {
		if o.Team.Peek() == team {
			return
		}
		o.Team.Set(team)
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("Careers", "filtered", "index", index())
	}).Children(func() { say(name, 0.76, bold, kept, line).BaseStyle(s.MaxWidth(160)) })
}

// roleRow is a title over team, place and kind.
func roleRow(role func() Opening) {
	ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
		say(func() string { return role().Title }, 0.88, bold, fullLine)
		ui.Box().BaseStyle(across, s.Gap(6)).Style(filled, s.MinWidth(0)).Children(func() {
			say(func() string { return role().Team }, 0.72, bold, accented, kept, line).BaseStyle(s.MaxWidth(120))
			dot()
			glyph("map-pin", 12).Style(muted)
			mute(func() string { return role().Place }, 0.72, line)
			dot()
			mute(func() string { return role().Kind }, 0.72, kept, line)
		})
	})
	glyph("arrow-up-right", 16).Style(raised)
}
