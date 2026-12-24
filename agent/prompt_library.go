package agent

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SavedPrompt is one prompt of a PromptLibrary.
type SavedPrompt struct {
	ID, Title, Body, Tag string
}

// matches finds lower-case q in any of p's texts.
func (p SavedPrompt) matches(q string) bool {
	return strings.Contains(strings.ToLower(p.Title+"\n"+p.Body+"\n"+p.Tag), q)
}

// PromptLibraryOptions tune a PromptLibrary.
type PromptLibraryOptions struct {
	Placeholder, Empty string
}

var savedBase = s.Of(s.Align(s.Start), s.Gap(2), s.Padding(8, 10))

// PromptLibrary searches saved prompts; field takes the focus.
func PromptLibrary[V ui.ListValue[SavedPrompt]](label string, prompts V, query, picked *ui.Signal[string], o PromptLibraryOptions) (root, field ui.Element) {
	missing := fmt.Sprintf("agent: PromptLibrary %q needs a label, prompts, a query and a choice or -1", label)
	read, id := kit.List[SavedPrompt](prompts), func(p SavedPrompt) string { return p.ID }
	if label == "" || read == nil || query == nil || picked == nil {
		panic(missing)
	}
	saved := listed(read, id, fmt.Sprintf("agent: PromptLibrary %q", label), func(all []SavedPrompt) {
		if len(all) == 0 || !offers(all, id, picked.Get()) {
			panic(missing)
		}
		seen := map[string]bool{}
		for _, p := range all {
			if p.Title == "" || p.Body == "" || seen[p.Title] {
				panic(fmt.Sprintf("agent: PromptLibrary %q prompts need unique titles and a body", label))
			}
			seen[p.Title] = true
		}
	})
	def(&o.Placeholder, "Search prompts")
	def(&o.Empty, "No prompts match")
	q := ui.NewMemo(func() string { return strings.ToLower(strings.TrimSpace(query.Get())) })
	hits := saved.where(func(p SavedPrompt) bool { return p.matches(q.Get()) })
	root = ui.Column().BaseStyle(s.Gap(8), s.Padding(8)).Style(panel, rounded()).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		field = input.SearchInput(query, input.SearchInputOptions{Placeholder: o.Placeholder})
		view := ui.ScrollView().BaseStyle(s.Overflow(s.Scroll), s.MaxHeight(288), s.Gap(2)).Style(filled).FocusGroup(ui.Vertical)
		view.Children(func() {
			ui.Show(hits.empty, func() {
				empty := ui.Column().BaseStyle(s.Align(s.Center), s.Gap(4), s.Padding(24)).Style(filled)
				kit.Arrive(empty, kit.From{Fade: 1}, 0).Children(func() {
					glyph("search-x").Style(muted)
					kit.Muted(o.Empty)
				})
			})
			arrive := staggered(kit.From{Y: 4, Fade: 1}, 0, 25*time.Millisecond)
			hits.each(func(id string, prompt func() SavedPrompt) {
				arrive(savedRow(prompt, func() bool { return picked.Get() == id })).OnClick(func() {
					if picked.Peek() == id {
						return
					}
					picked.Set(id)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("PromptLibrary", "selected", "index", saved.index(id))
				})
			})
		})
	})
	return root, field
}

// savedRow is a prompt's title, tag and first line.
func savedRow(prompt func() SavedPrompt, on func() bool) ui.Element {
	title := func() string { return prompt().Title }
	b := kit.Press(ui.ButtonBase().BaseStyle(savedBase).Style(filled, kept, chosen, rounded()).Label(title).Checked(on))
	return b.Children(func() {
		ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			glyph("message-square-text").Style(accent)
			ui.Text(title).Style(bold, restLine)
			word := func() string { return prompt().Tag }
			ui.Show(func() bool { return word() != "" }, func() { tag(word) })
		})
		note(func() string { return prompt().Body }, 0.8).Style(filled, oneLine)
	})
}
