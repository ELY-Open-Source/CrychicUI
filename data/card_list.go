package data

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Card is a title, text and Lucide icon.
type Card struct{ ID, Title, Text, Icon string }

// CardList stacks cards that lift on hover.
func CardList[V ui.ListValue[Card]](label string, cards V, chosen *ui.Signal[string]) ui.Element {
	name := who("CardList", label)
	bad := name + " needs cards and a choice or -1"
	if label == "" || chosen == nil {
		panic(bad)
	}
	f := some(name, bad, cards, func(c Card) string { return c.ID }, func(all []Card) {
		for _, card := range all {
			if card.Title == "" {
				panic(name + " cards need titles")
			}
			icon.Must(card.Icon)
		}
	})
	one(bad, f, chosen)
	root := ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		f.rows(func(card Card) {
			b := pickCard(root, "CardList", card.Title, f, card.ID, chosen).BaseStyle(across, s.Gap(12), s.Padding(16)).Style(filled)
			b.Children(func() {
				ui.Box().BaseStyle(centered, s.Size(40, 40)).Style(rounded(1), s.Background(s.Palette.Accent.Alpha(0.12))).Children(func() {
					glyph(card.Icon).Style(s.TextColor(s.Palette.Accent))
				})
				ui.Column().BaseStyle(stackBase).Style(rest).Children(func() {
					ui.Text(card.Title).Style(bold)
					if card.Text != "" {
						kit.Muted(card.Text)
					}
				})
			})
		})
	})
}

// pickCard is a lifting card that chooses its item.
func pickCard[T any](root ui.Element, component, title string, f feed[T, string], id string, chosen *ui.Signal[string]) ui.Element {
	on := func() bool { return chosen.Get() == id }
	b := kit.OnClick(ui.ButtonBase().Label(title).Checked(on), sound.Tap, func() {
		if chosen.Peek() != id {
			chosen.Set(id)
			root.SetChanged()
		}
		kit.Log(component, "chose", "index", f.index(id))
	})
	b.Style(snappy, raised, edge, rounded(1), s.Background(s.Palette.Background), s.When(on, s.BorderColor(s.Palette.Accent)),
		s.Pressed(s.Scale(0.97)), s.Hover(s.Y(-4)))
	return kit.Arrive(b, kit.From{Y: 12, Fade: 1}, f.after(id, 40*time.Millisecond))
}
