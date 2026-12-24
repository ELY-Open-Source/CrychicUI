package account

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Org is one organization; Logo is optional.
type Org struct {
	ID, Name, Plan string
	Logo           ui.ImageSource
}

// OrgSwitcherOptions word the switcher.
type OrgSwitcherOptions struct{ Label, Title string }

// OrgSwitcher switches organizations; cue Open, Select.
func OrgSwitcher[V ui.ListValue[Org]](orgs V, current *ui.Signal[string], o OrgSwitcherOptions) ui.Element {
	const bad = "account: OrgSwitcher needs organizations and a current one"
	read := kit.List[Org](orgs)
	if read == nil || current == nil {
		panic(bad)
	}
	id := func(it Org) string { return it.ID }
	all := listed("OrgSwitcher", read, id, func(list []Org) {
		if len(list) == 0 {
			panic(bad)
		}
		for _, it := range list {
			if it.Name == "" || it.Plan == "" {
				panic(fmt.Sprintf("account: OrgSwitcher %q needs a name and plan", it.ID))
			}
		}
	})
	now := ui.NewMemo(func() Org {
		list := all.all.Get()
		i := slices.IndexFunc(list, func(it Org) bool { return it.ID == current.Get() })
		if i < 0 {
			panic(fmt.Sprintf("account: OrgSwitcher current %q is not an organization", current.Get()))
		}
		return list[i]
	})
	def(&o.Label, "Switch organization")
	def(&o.Title, "Organizations")
	root := kit.Arrive(ui.Column().Style(filled).Role(ui.RoleGroup), kit.From{Y: 4, Fade: 1}, 0)
	return root.Children(func() {
		m, open := menu("OrgSwitcher")
		name := func() string { return now.Get().Name }
		kit.Press(m.Trigger.BaseStyle(row, s.Gap(10), s.Padding(8, 10)).Label(o.Label).Value(name).Style(filled, rounded(1), openLook,
			s.When(open, s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)))).Children(func() {
			ui.DynamicOn(func() string { return now.Get().ID }, func(string) {
				kit.Arrive(logo(now.Get, 9), kit.From{Scale: 0.7, Fade: 1}, 0)
			})
			lines(func() {
				headline(name).Style(size(0.88))
				meta(func() string { return now.Get().Plan }).Style(filled)
			})
			glyph("chevrons-up-down", 16).Style(muted)
		})
		m.Popup(func(panel ui.Element) {
			menuPanel(panel, s.MinWidth(256), 0.5)
			kit.Muted(o.Title).BaseStyle(s.Padding(4, 8)).Style(muted, size(0.72), bold)
			menuRows(288, func() {
				all.each(func(id string, item func() Org) {
					choiceItem(m, func() string { return item().Name }, func() bool { return current.Get() == id },
						func() { logo(item, 7) }, func() {
							if current.Peek() == id {
								return
							}
							current.Set(id)
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("OrgSwitcher", "switched", "index", all.index(id))
						})
				})
			})
		})
	})
}

// logo is an organization image or its initials, n units.
func logo(org func() Org, n float32) ui.Element {
	box := ui.Box().BaseStyle(middle, s.Size(n*4, s.Px(n*4))).Style(kept, rounded(1), s.Overflow(s.Clip),
		s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent))
	return box.Children(func() {
		ui.Show(func() bool { return org().Logo != nil }, func() {
			ui.Image(func() ui.ImageSource { return org().Logo }).Fit(ui.Cover).Style(whole)
		}, func() {
			letters := func() string { return orgInitials(org().Name) }
			ui.Show(func() bool { return letters() == "" }, func() {
				ui.Icon(icon.Must("building-2")).Style(s.Size(kit.Space(n/2)), kept)
			}, func() { ui.Text(letters).Style(s.FontSize(kit.Space(n*0.38)), bold, kept) })
		})
	})
}

// orgInitials are up to two letters, skipping symbols.
func orgInitials(name string) string {
	var letters []rune
	for _, word := range strings.Fields(name) {
		if r := []rune(word)[0]; unicode.IsLetter(r) && len(letters) < 2 {
			letters = append(letters, []rune(strings.ToUpper(string(r)))...)
		}
	}
	return string(letters)
}
