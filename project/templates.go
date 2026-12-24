package project

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Template is one project template; Icon is optional.
type Template struct {
	ID, Title, Description, Icon string
}

// Templates picks a template's ID, "" for none; cue Select.
func Templates[V ui.ListValue[Template]](templates V, selected *ui.Signal[string]) ui.Element {
	const bad = "project: Templates needs templates and a selection in range"
	read := kit.List[Template](templates)
	if read == nil || selected == nil {
		panic(bad)
	}
	id := func(item Template) string { return item.ID }
	now := ui.NewMemoFunc(func() []Template {
		all, at := read(), selected.Get()
		if len(all) == 0 || at != "" && !slices.ContainsFunc(all, func(item Template) bool { return item.ID == at }) {
			panic(bad)
		}
		titles := make([]string, len(all))
		for i, item := range all {
			if item.Description == "" {
				panic(fmt.Sprintf("project: Templates %q needs a description", item.Title))
			}
			titles[i] = item.Title
		}
		unique("Templates", titles)
		kit.Unique(all, id, "project: Templates")
		return all
	}, nil)
	root := ui.Box().BaseStyle(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(8)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		arrive := kit.Stagger()
		rows(now.Get, id, func(k string, item func() Template) {
			title, on := func() string { return item().Title }, func() bool { return selected.Get() == k }
			b := kit.Press(ui.ButtonBase().BaseStyle(s.Direction(s.Vertical), s.Align(s.Stretch), s.Gap(8), s.Padding(12)).
				Style(s.Radius(kit.Radius(1)), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), halfHover(),
					s.Checked(s.Background(s.Palette.Accent.Alpha(0.08)), s.BorderColor(s.Palette.Accent)))).
				Label(title).Checked(on).OnClick(func() {
				if selected.Peek() == k {
					return
				}
				selected.Set(k)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("Templates", "selected", "id", k)
			})
			arrive(b).Children(func() {
				ui.Box().BaseStyle(across, s.Justify(s.SpaceBetween)).Style(filled).Children(func() {
					tile(func() string {
						if mark := item().Icon; mark != "" {
							return mark
						}
						return "layout-template"
					}, always(s.Palette.Accent))
					ui.Show(on, func() {
						badge := ui.Box().BaseStyle(centered, s.Size(20)).Style(s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
						kit.Arrive(badge, kit.From{Scale: 0.4, Fade: 1}, 0).Children(func() { glyph("check", 12) })
					})
				})
				ui.Text(title).Style(rem(0.85), bold, filled)
				kit.Muted(func() string { return item().Description }).Style(rem(0.72), filled)
			})
		})
	})
}
