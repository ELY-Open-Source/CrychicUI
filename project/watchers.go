package project

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WatchersOptions word the toggle; You joins the avatars while watching.
type WatchersOptions struct{ Watch, Watching, You, One, Many, None string }

// Watchers toggles watching and shows avatars; cue Toggle.
func Watchers[V ui.ListValue[Person]](team V, watching *ui.Signal[bool], o WatchersOptions) ui.Element {
	read := kit.List[Person](team)
	if watching == nil || read == nil {
		panic("project: Watchers needs watching state")
	}
	def(&o.Watch, "Watch")
	def(&o.Watching, "Watching")
	def(&o.You, "You")
	def(&o.One, "1 watcher")
	def(&o.Many, "%d watchers")
	def(&o.None, "No watchers yet")
	now := ui.NewMemoFunc(func() []display.AvatarGroupItem {
		// The prefix keeps the reader's own ID apart from theirs.
		all := []Person{{ID: "you", Name: o.You}}
		for _, p := range read() {
			all = append(all, Person{ID: "person " + p.ID, Name: p.Name})
		}
		people("Watchers", all)
		if !watching.Get() {
			all = all[1:]
		}
		return avatars(all)
	}, nil)
	root := card(across, s.Gap(10), s.Padding(10, 12))
	return root.Children(func() {
		ui.Show(func() bool { return len(now.Get()) > 0 }, func() {
			display.AvatarGroup(now.Get, display.AvatarGroupOptions{Max: 4})
		})
		kit.Muted(func() string {
			switch n := len(now.Get()); n {
			case 0:
				return o.None
			case 1:
				return o.One
			default:
				return fmt.Sprintf(o.Many, n)
			}
		}).Style(rem(0.8), restLine).ContentTransition(ui.ContentTransition{})
		word := func(on bool) (string, string) {
			if on {
				return o.Watching, "eye-off"
			}
			return o.Watch, "eye"
		}
		kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(6), s.Padding(6, 12)).Style(pillLook, chosenLook)).
			Label(func() string { name, _ := word(watching.Get()); return name }).Checked(watching).OnClick(func() {
			watching.Set(!watching.Peek())
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("Watchers", "toggled", "watching", watching.Peek())
		}).Children(func() {
			ui.DynamicOn(watching.Get, func(on bool) {
				name, mark := word(on)
				kit.Arrive(glyph(mark, 14), kit.From{Scale: 0.6, Fade: 1}, 0)
				ui.Text(name).Style(rem(0.8), bold, kept)
			})
		})
	})
}
