package overlay

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Emoji is a character and its searchable name.
type Emoji struct{ Char, Name string }

// EmojiGroup is a titled group of emoji.
type EmojiGroup struct {
	Title string
	Emoji []Emoji
}

// EmojiPickerOptions tune an EmojiPicker.
type EmojiPickerOptions struct {
	// Empty shows when search finds nothing.
	Empty string
}

// EmojiPicker is a searchable grid of emoji by group.
func EmojiPicker(label string, groups []EmojiGroup, chosen *ui.Signal[string], o EmojiPickerOptions) ui.Element {
	if label == "" || len(groups) == 0 || chosen == nil {
		panic(fmt.Sprintf("overlay: EmojiPicker %q needs groups and a choice", label))
	}
	names, sets := map[string]bool{}, map[string][]Emoji{}
	var titles []string
	for _, g := range groups {
		if g.Title == "" || sets[g.Title] != nil || len(g.Emoji) == 0 {
			panic(fmt.Sprintf("overlay: EmojiPicker %q groups need unique titles and emoji", label))
		}
		titles, sets[g.Title] = append(titles, g.Title), g.Emoji
		for _, e := range g.Emoji {
			if e.Char == "" || e.Name == "" || names[e.Name] {
				panic(fmt.Sprintf("overlay: EmojiPicker %q emoji need a character and a unique name", label))
			}
			names[e.Name] = true
		}
	}
	def(&o.Empty, "No emoji found")
	query := ui.NewSignal("")
	hits := func(title string) []Emoji {
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		return slices.DeleteFunc(slices.Clone(sets[title]), func(e Emoji) bool { return !strings.Contains(strings.ToLower(e.Name), q) })
	}
	found := func() []string {
		return slices.DeleteFunc(slices.Clone(titles), func(t string) bool { return len(hits(t)) == 0 })
	}
	root := ui.Column().BaseStyle(s.Width(320), s.Gap(8))
	return root.Children(func() {
		ui.SearchField(query).Label(label).Style(filled)
		ui.Column().BaseStyle(s.MaxHeight(256), s.Gap(8)).Style(filled, s.Overflow(s.Scroll)).Children(func() {
			ui.For(found, same, func(title string) {
				ui.Column().BaseStyle(s.Gap(4), s.NoShrink(true)).Style(filled).Children(func() {
					kit.Muted(title).Style(bold, s.FontSize(kit.Rem(0.75)))
					ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(2)).FocusGroup(ui.Horizontal).Children(func() {
						ui.For(func() []Emoji { return hits(title) }, func(e Emoji) string { return e.Name }, func(e Emoji) {
							emoji(e, chosen, func() {
								if chosen.Peek() != e.Char {
									chosen.Set(e.Char)
									root.SetChanged()
								}
								sound.Play(sound.Select)
								kit.Log("EmojiPicker", "chose", "group", slices.Index(titles, title))
							})
						})
					})
				})
			})
			ui.Show(func() bool { return len(found()) == 0 }, func() {
				kit.Muted(o.Empty).BaseStyle(s.Padding(12)).Style(kit.Enter)
			})
		})
	})
}

var bouncy = ui.Animate(&ui.Transition{Animation: ui.Bouncy})

func emoji(e Emoji, chosen *ui.Signal[string], pick func()) {
	on := s.Background(s.Palette.Accent.Alpha(0.16))
	square(e.Name, 36).Group().Style(hovered, s.Radius(kit.Radius(1)), s.When(func() bool { return chosen.Get() == e.Char }, on, s.Hover(on))).
		OnClick(pick).Children(func() {
		ui.Text(e.Char).Style(bouncy, s.FontSize(kit.Rem(1.3)), s.GroupHover(s.Scale(1.2)))
	})
}
