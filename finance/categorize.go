package finance

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Category is one chip of Categorize.
type Category struct{ ID, Name string }

// CategorizeOptions word the card; Icons holds one per category.
type CategorizeOptions struct {
	Title string
	Icons []string
}

var categoryLook = s.Of(kept, pill, outlined, s.TextColor(s.Palette.Text), lit,
	s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))

// Categorize picks a category ID, empty for none; cue Select.
func Categorize[V ui.ListValue[Category]](transaction Transaction, categories V, selected *ui.Signal[string], currency string, o CategorizeOptions) ui.Element {
	const short = "finance: Categorize needs a merchant, categories, a selection and a currency"
	if transaction.Merchant == "" || selected == nil || currency == "" {
		panic(short)
	}
	name := func(c Category) string { return c.Name }
	id := func(c Category) string { return c.ID }
	list := listed(categories, id, fmt.Sprintf("finance: Categorize %q", transaction.Merchant), func(all []Category) {
		if len(all) == 0 {
			panic(short)
		}
		if len(o.Icons) != 0 && len(o.Icons) != len(all) {
			panic(fmt.Sprintf("finance: Categorize %q needs one icon per category", transaction.Merchant))
		}
		for i, c := range all {
			if c.ID == "" || c.Name == "" || twins(all, i, name) {
				panic(fmt.Sprintf("finance: Categorize %q category %q must be unique and not empty", transaction.Merchant, c.Name))
			}
		}
	})
	filed := checked(func() Transaction {
		tx := transaction
		if at := selected.Get(); at != "" {
			if !list.has(at) {
				panic(short)
			}
			tx.Category = list.all.Get()[list.index(at)].Name
		}
		return tx
	})
	def(&o.Title, "Category")
	root := card(8)
	return root.Children(func() {
		ui.Column().BaseStyle(s.Padding(4, 12)).Style(filled, s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).
			Children(func() { txRow(filed.Get, currency) })
		ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(filled).Children(func() {
			word(o.Title, 0.75).Style(muted, bold)
			ui.Row().BaseStyle(across, s.Gap(6)).Style(filled, s.Wrap(true)).Role(ui.RoleGroup).Label(o.Title).Children(func() {
				arrive := kit.Stagger()
				list.each(func(id string, category func() Category, at func() int) {
					on := func() bool { return selected.Get() == id }
					b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(6), s.Padding(4, 12)).Style(categoryLook)).
						Label(func() string { return category().Name }).Checked(on).OnClick(func() {
						if selected.Peek() == id {
							return
						}
						selected.Set(id)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Categorize", "selected", "index", list.index(id))
					})
					arrive(b).Children(func() {
						glyph(func() string {
							if on() {
								return "check"
							}
							if len(o.Icons) > 0 {
								return o.Icons[at()]
							}
							return "tag"
						}, 14).ContentTransition(fading)
						word(func() string { return category().Name }, 0.8).BaseStyle(s.MaxWidth(176)).Style(bold)
					})
				})
			})
		})
	})
}
