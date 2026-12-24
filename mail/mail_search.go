package mail

import (
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MailQuery is one mail search.
type MailQuery struct {
	Text, From         string
	Attachments, Links bool
}

// MailSearchOptions are the search labels.
type MailSearchOptions struct{ Search, From, Attachments, Links string }

var (
	findLook   = s.Of(filled, pill, eased, s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.FocusWithin(s.BorderColor(s.Palette.Accent)))
	filterLook = s.Of(chipLook, s.TextColor(s.Palette.Text), s.Checked(s.Background(s.Palette.Accent.Alpha(0.12)),
		s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Accent)))
)

// MailSearch edits text, sender, and filter chips.
func MailSearch(query *ui.Signal[MailQuery], o MailSearchOptions) ui.Element {
	if query == nil {
		panic("mail: MailSearch needs a query")
	}
	def(&o.Search, "Search mail")
	def(&o.From, "From")
	def(&o.Attachments, "Has attachment")
	def(&o.Links, "Has link")
	root := card(s.Gap(8), s.Padding(10))
	edited := func() {
		root.SetChanged()
		sound.Play(sound.Tick)
		q := query.Peek()
		kit.Log("MailSearch", "edited", "runes", utf8.RuneCountInString(q.Text)+utf8.RuneCountInString(q.From))
	}
	return root.Children(func() {
		field := func(mark, label string, at func(*MailQuery) *string) {
			text, save := part(query, at)
			bar(s.Gap(8), s.Padding(6, 10)).Style(findLook).Children(func() {
				glyph(mark, 14).Style(muted)
				ui.TextInputBase(text).Placeholder(label).OnChange(func() { save(edited) }).Label(label).
					Style(s.FontSize(kit.Rem(0.85)), rest)
			})
		}
		field("search", o.Search, func(q *MailQuery) *string { return &q.Text })
		field("user", o.From, func(q *MailQuery) *string { return &q.From })
		bar(s.Gap(6), s.Wrap(true)).Style(filled).Children(func() {
			filters := []struct {
				label, mark string
				at          func(*MailQuery) *bool
			}{
				{o.Attachments, "paperclip", func(q *MailQuery) *bool { return &q.Attachments }},
				{o.Links, "link", func(q *MailQuery) *bool { return &q.Links }},
			}
			for i, filter := range filters {
				on := func() bool {
					q := query.Get()
					return *filter.at(&q)
				}
				chip := kit.Press(ui.ButtonBase().BaseStyle(chipBase).Style(filterLook).Label(filter.label).Checked(on))
				chip.OnClick(func() {
					q := query.Peek()
					value := filter.at(&q)
					*value = !*value
					query.Set(q)
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("MailSearch", "filter", "index", i, "on", *value)
				}).Children(func() {
					bar(s.Gap(6)).Children(func() {
						swap(pick(on, "check", filter.mark), 12, 0.5)
						text(filter.label, 0.78, kept)
					})
				})
			}
		})
	})
}
