package content

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DocVersion is a docs release; one may be Latest.
type DocVersion struct {
	ID, Name, Note string
	Latest         bool
}

// VersionSelectOptions word the picker.
type VersionSelectOptions struct{ Label, Title, Latest string }

var (
	versionBase  = s.Of(across, s.Gap(8), s.Padding(6, 12))
	versionPanel = s.Of(s.MinWidth(224), s.Padding(4), s.Gap(2))
	versionLook  = s.Of(edged, s.Origin(0.5, 0), s.Background(s.Palette.Background),
		s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: kit.Shade(0.16)}))
	versionItem = s.Of(across, s.Gap(8), s.Padding(6, 8))
	// itemLook lights the row under the pointer or keys.
	itemLook = s.Of(filled, kept, hoverLook, s.Focused(s.Background(s.Palette.SurfaceHover)))
)

// VersionSelect picks a docs version; opening reports; cue Select.
func VersionSelect[V ui.ListValue[DocVersion]](versions V, current *ui.Signal[string], o VersionSelectOptions) ui.Element {
	def(&o.Label, "Docs version")
	def(&o.Title, "Versions")
	def(&o.Latest, "Latest")
	bad := fmt.Sprintf("content: VersionSelect %q needs a current version and at most one latest", o.Label)
	read := kit.List[DocVersion](versions)
	if read == nil || current == nil {
		panic(bad)
	}
	id := func(v DocVersion) string { return v.ID }
	all := listed(read, id, func(list []DocVersion) {
		distinct("VersionSelect", list, func(v DocVersion) string { return v.Name }, id)
		latest := 0
		for _, v := range list {
			if v.Latest {
				latest++
			}
		}
		if latest > 1 {
			panic(bad)
		}
	})
	if len(all.all.Peek()) == 0 {
		panic(bad)
	}
	var last DocVersion
	now := ui.NewMemo(func() DocVersion {
		list, i := all.all.Get(), all.index(current.Get())
		// A list may empty later, never lose the current version.
		if i < 0 && len(list) > 0 {
			panic(bad)
		}
		if i >= 0 {
			last = list[i]
		}
		return last
	})
	root := ui.Column().Style(s.Align(s.Start)).Role(ui.RoleGroup)
	newest := func(v func() DocVersion) {
		ui.Show(func() bool { return v().Latest }, func() { tag(o.Latest, s.Palette.Success, 0.62, 20) })
	}
	open := ui.NewSignal(false)
	ui.Watch(open.Get, func(on, _ bool) {
		if on {
			root.SetChanged()
			sound.Play(sound.Open)
			kit.Log("VersionSelect", "opened")
		}
	})
	pick := func(id string) {
		if current.Peek() == id {
			return
		}
		current.Set(id)
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("VersionSelect", "switched", "index", ui.Untrack(func() int { return all.index(id) }))
	}
	return kit.Arrive(root, noted, 0).Children(func() {
		m := ui.MenuBase(open)
		kit.Press(m.Trigger.BaseStyle(versionBase).Label(o.Label).Value(func() string { return now.Get().Name }).Style(pill, quietLook,
			s.When(open, s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)))).Children(func() {
			glyph("git-branch", 14).Style(accented)
			ui.DynamicOn(func() string { return now.Get().Name }, func(name string) {
				kit.Arrive(say(name, 0.8, mono, bold, line, s.MinWidth(0)).BaseStyle(s.MaxWidth(144)), noted, 0)
			})
			newest(now.Get)
			glyph("chevrons-up-down", 14).Style(muted)
		})
		m.Popup(func(panel ui.Element) {
			panel.BaseStyle(versionPanel).Style(versionLook, rounded(1))
			kit.Arrive(panel, kit.From{Scale: 0.95, Fade: 1}, 0)
			mute(o.Title, 0.72, bold).BaseStyle(s.Padding(4, 8))
			ui.Column().BaseStyle(s.Gap(2), s.MaxHeight(288)).Style(filled, s.Overflow(s.Scroll)).Children(func() {
				all.each(func(id string, item func() DocVersion) {
					on := func() bool { return current.Get() == id }
					name, note := func() string { return item().Name }, func() string { return item().Note }
					row := kit.Press(m.Item().BaseStyle(versionItem).Role(ui.RoleMenuItemRadio).Label(name).Checked(on).Style(itemLook, rounded(1)))
					row.OnClick(func() { pick(id) }).Children(func() {
						ui.Column().BaseStyle(s.Gap(1)).Style(flexible).Children(func() {
							say(name, 0.82, mono, bold, fullLine)
							ui.Show(func() bool { return note() != "" }, func() { mute(note, 0.72, fullLine) })
						})
						newest(item)
						glyph("check", 14).Style(accented, s.Opacity(func() float32 { return unit(on()) }))
					})
				})
			})
		}, ui.Placement{Offset: 4})
	})
}
