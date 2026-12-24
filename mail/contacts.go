package mail

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContactsOptions word the empty list.
type ContactsOptions struct{ Empty string }

// Contacts lists people under letters and selects one; cue Select.
func Contacts[V ui.ListValue[Contact]](contacts V, selected *ui.Signal[string], o ContactsOptions) ui.Element {
	if selected == nil {
		panic("mail: Contacts needs selection")
	}
	need(contacts, "Contacts", "contacts")
	def(&o.Empty, "No contacts")
	read, id := kit.List[Contact](contacts), func(p Contact) string { return p.ID }
	list := listed(func() []Contact { return sortedPeople(read()) }, id, func(all []Contact) {
		for _, p := range all {
			validContact("Contacts", p)
		}
		unique("Contacts", column(all, id))
	})
	root := ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleList)
	return root.Children(func() {
		ui.Show(list.empty, func() { nothing("users", o.Empty) })
		stagger := kit.Stagger()
		ui.For(func() []string {
			return slices.Compact(column(list.all.Get(), func(p Contact) string { return initial(p.Name) }))
		}, same, func(letter string) {
			ui.Column().BaseStyle(s.Gap(2)).Style(filled).Children(func() {
				quiet(letter, 0.7, bold).BaseStyle(s.Padding(0, 10))
				ui.For(func() []string {
					var ids []string
					for _, p := range list.all.Get() {
						if initial(p.Name) == letter {
							ids = append(ids, p.ID)
						}
					}
					return ids
				}, same, func(id string) {
					person := list.follow(id)
					click := choose(root, selected, id, func() { kit.Log("Contacts", "selected") })
					stagger(row(func() string { return person().Name }, func() bool { return selected.Get() == id }, click)).
						Children(func() { contactFace(person) })
				})
			})
		})
	})
}

// contactFace is a person's avatar, name and role or email.
func contactFace(person func() Contact) {
	name := func() string { return person().Name }
	bar(s.Gap(10)).Style(filled).Children(func() {
		avatar(name, 8)
		ui.Column().BaseStyle(s.Gap(1)).Style(rest).Children(func() {
			text(name, 0.85, bold, line)
			quiet(func() string { return cmp.Or(person().Role, person().Email) }, 0.72, line)
		})
	})
}

// sortedPeople orders a copy by letter, then name.
func sortedPeople(people []Contact) []Contact {
	sorted := slices.Clone(people)
	slices.SortStableFunc(sorted, func(a, b Contact) int {
		return cmp.Or(strings.Compare(initial(a.Name), initial(b.Name)), strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)))
	})
	return sorted
}

// initial is a name's first letter, upper case.
func initial(name string) string {
	r, _ := utf8.DecodeRuneInString(name)
	return string(unicode.ToUpper(r))
}
