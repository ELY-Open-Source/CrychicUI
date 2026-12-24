package form

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Profile is what a ProfileForm edits; Avatar may be nil.
type Profile struct {
	Name, Bio string
	Links     []string
	Avatar    *ui.Bitmap
}

// ProfileFormOptions tune a ProfileForm.
type ProfileFormOptions struct {
	// Labels, button copy and the name error.
	Name, Bio, Links, Link, Remove, AddLink, Save, NameError string
}

// ProfileForm edits name, bio and links beside an avatar.
func ProfileForm(value *ui.Signal[Profile], onSave func(), o ProfileFormOptions) ui.Element {
	if value == nil {
		panic("form: ProfileForm needs a value")
	}
	needs("ProfileForm", "onSave", onSave)
	def(&o.Name, "Name")
	def(&o.Bio, "Bio")
	def(&o.Links, "Links")
	def(&o.Link, "Link")
	def(&o.Remove, "Remove link")
	def(&o.AddLink, "Add link")
	def(&o.Save, "Save profile")
	def(&o.NameError, "Enter your name.")
	noName := func() bool { return blank(value.Get().Name) }
	root, all := stack(formBase), whole(value)
	return root.Children(func() {
		var name ui.Element
		ui.Box().BaseStyle(across, s.Gap(16)).Style(filled).Children(func() {
			ui.Show(func() bool { return noName() && value.Get().Avatar == nil }, func() {
				display.IconBox("user", display.IconBoxOptions{}).Style(s.Radius(999))
			}, func() {
				display.Avatar(func() string { return value.Get().Name }, func() *ui.Bitmap { return value.Get().Avatar })
			})
			ui.Box().Style(share).Children(func() {
				name = entry(o.Name, o.NameError, noName, func() ui.Element {
					return piece(root, all, func(v *Profile) *string { return &v.Name }, textField)
				})
			})
		})
		FieldGroup(o.Bio, FieldGroupOptions{}, func() {
			piece(root, all, func(v *Profile) *string { return &v.Bio }, area(3, 6))
		})
		links(root, value, o)
		submits(o.Save, sound.Success, name, func() bool { return !noName() }, func() {
			kit.Log("ProfileForm", "saved", "links", len(value.Peek().Links))
			onSave()
		})
	})
}

// links edits the profile's list of links.
func links(root ui.Element, value *ui.Signal[Profile], o ProfileFormOptions) {
	list := rowsOf(cell[[]string]{func() []string { return value.Get().Links }, func(next []string) {
		v := value.Peek()
		v.Links = next
		value.Set(v)
	}})
	changed := func() {
		root.SetChanged()
		kit.Log("ProfileForm", "links", "count", list.count())
	}
	stack(s.Gap(8)).Children(func() {
		ui.Text(o.Links).Style(s.FontWeight(500))
		list.each(func(key int, _ func() int, link cell[string]) {
			line().Style(sliding).Children(func() {
				piece(root, link, func(v *string) *string { return v }, func(v *ui.Signal[string]) ui.Element {
					return ui.TextInput(v).Label(o.Link).Style(share)
				})
				button.IconButton(o.Remove, "x", func() {
					list.drop(key)
					changed()
				})
			})
		})
		button.Ghost(o.AddLink, func() {
			list.add("")
			changed()
		})
	})
}
