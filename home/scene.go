package home

import (
	"fmt"
	"math"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SceneItem is one scene button.
type SceneItem struct{ ID, Name, Icon string }

// SceneOptions word the grid; Runs counts every press.
type SceneOptions struct {
	Title string
	Runs  *ui.Signal[int]
}

var sceneBase = s.Of(row, s.Justify(s.Center), s.Align(s.Stretch), s.Padding(10))

// Scene runs one of the home's scenes; cue Tap.
func Scene[V ui.ListValue[SceneItem]](scenes V, active *ui.Signal[string], o SceneOptions) ui.Element {
	def(&o.Title, "Scenes")
	text := fmt.Sprintf("home: Scene %q needs scenes and an active name among them", o.Title)
	read := kit.List[SceneItem](scenes)
	if read == nil || active == nil {
		panic(text)
	}
	id := func(it SceneItem) string { return it.ID }
	list := listed(read, id, fmt.Sprintf("home: Scene %q", o.Title), func(all []SceneItem) {
		for _, it := range all {
			if it.Icon == "" {
				panic(fmt.Sprintf("home: Scene %q needs an icon", it.Name))
			}
		}
		ids, now := column(all, id), active.Get()
		if len(all) == 0 || now != "" && !slices.Contains(ids, now) {
			panic(text)
		}
		unique("Scene", column(all, func(it SceneItem) string { return it.Name }))
		if slices.Contains(ids, "") {
			unique("Scene", ids) // blank stands for no scene
		}
	})
	runs := func() int { return 0 }
	if o.Runs != nil {
		runs = o.Runs.Get
	}
	// A full run count shuts the buttons; it never wraps.
	count := valid(runs, func(n int) bool { return n >= 0 }, fmt.Sprintf("home: Scene %q needs a run count of 0 or more", o.Title))
	full := func() bool { return count.Get() == math.MaxInt }
	root := card().Role(ui.RoleGroup)
	return root.Children(func() {
		kit.CardHead("sparkles", o.Title, nil)
		ui.Box().BaseStyle(pairBase, s.Padding(12)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			list.each(func(id string, item func() SceneItem) {
				on := func() bool { return active.Get() == id }
				b := kit.Press(ui.ButtonBase().BaseStyle(sceneBase).Label(func() string { return item().Name }).Checked(on).Disabled(full).
					Style(s.MinWidth(0), s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(s.Palette.Border), picked,
						fill(s.Palette.Background, s.Palette.SurfaceHover, 1, on, 0.1)))
				kit.OnClick(b, sound.Tap, func() {
					if o.Runs != nil {
						o.Runs.Set(o.Runs.Peek() + 1)
					}
					kit.Log("Scene", "ran", "index", slices.IndexFunc(list.all.Peek(), func(it SceneItem) bool { return it.ID == id }))
					if active.Peek() != id {
						active.Set(id)
						root.SetChanged()
					}
				})
				stagger(b).Children(func() {
					ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
						tile(func() string { return item().Icon }, always(s.Palette.Accent), 8, on)
						line(func() string { return item().Name }, 0.8).Style(bold, s.Grow(1))
					})
				})
			})
		})
	})
}
