package account

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Profile is one editable account profile.
type Profile struct {
	Name, Handle, Bio string
}

// ProfileSettingsOptions word the form; Count takes used and limit.
type ProfileSettingsOptions struct {
	Title, Name, Handle, Bio, Save, Saved, Count string
	Limit                                        int
}

// ProfileSettings saves name, handle, and bio; cue Success.
func ProfileSettings(profile *ui.Signal[Profile], onSave func(profile Profile), o ProfileSettingsOptions) ui.Element {
	if profile == nil || o.Limit < 0 {
		panic("account: ProfileSettings needs a profile and a bio limit of at least 0")
	}
	needs("ProfileSettings", "onSave", onSave)
	def(&o.Title, "Profile")
	def(&o.Name, "Name")
	def(&o.Handle, "Handle")
	def(&o.Bio, "Bio")
	def(&o.Save, "Save")
	def(&o.Saved, "Profile saved")
	def(&o.Count, "%d/%d")
	if o.Limit == 0 {
		o.Limit = 160
	}
	c := ui.Current()
	saved := ui.NewSignal(false)
	used := func() int { return utf8.RuneCountInString(profile.Get().Bio) }
	root := card(formBase).Role(ui.RoleGroup)
	edited := func() {
		saved.Set(false)
		root.SetChanged()
	}
	return root.Children(func() {
		ui.Row().BaseStyle(row, s.Gap(12)).Style(filled).Children(func() {
			avatar(func() string {
				face := strings.TrimSpace(profile.Get().Name)
				def(&face, "?")
				return face
			}, 14, 1.1)
			lines(func() {
				ui.Text(o.Title).Style(size(1.05), bold, filled, single)
				kit.Muted(func() string { return profile.Get().Handle }).Style(size(0.8), filled, single)
			})
		})
		var name ui.Element
		ui.Column().BaseStyle(s.Gap(12)).Style(filled).Children(func() {
			name = partField(o.Name, "user", profile, func(p *Profile) *string { return &p.Name }, false, edited)
			partField(o.Handle, "at-sign", profile, func(p *Profile) *string { return &p.Handle }, false, edited)
			captioned(o.Bio, func(caption ui.Element) {
				ui.Column().BaseStyle(s.Gap(4), s.Padding(8, 12)).Style(frameLook, rounded(1)).Children(func() {
					of := func(p *Profile) *string { return &p.Bio }
					text := part(profile, of)
					in := ui.TextAreaBase(text).Placeholder(o.Bio).Lines(3, 6).LabelledBy(caption).Style(size(0.88), filled)
					store(in, text, profile, of, edited)
					kit.Numeric(func() string { return fmt.Sprintf(o.Count, used(), o.Limit) }).Style(size(0.72), kept, muted, eased,
						s.AlignSelf(s.End), s.When(func() bool { return used() > o.Limit }, s.TextColor(s.Palette.Danger)))
				})
			})
		})
		ui.Row().BaseStyle(row, s.Gap(12)).Style(filled).Children(func() {
			ui.Column().Style(rest).Children(func() {
				ui.Show(saved, func() { note("circle-check", o.Saved, s.Palette.Success) })
			})
			submits(o.Save, "check", name, func() bool {
				p := profile.Get()
				return strings.TrimSpace(p.Name) != "" && strings.TrimSpace(p.Handle) != "" && used() <= o.Limit
			}, sound.Success, func() {
				saved.Set(true)
				c.Announce(o.Saved)
				kit.Log("ProfileSettings", "saved", "bioRunes", ui.Untrack(used))
				onSave(profile.Peek())
			})
		})
	})
}
