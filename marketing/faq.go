package marketing

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QA is one question and its answer.
type QA struct{ ID, Question, Answer string }

// FAQOptions word the list.
type FAQOptions struct{ Title string }

var questionBase = s.Of(across, s.Gap(12), s.Padding(12, 8))

// FAQ opens one answer, by ID; cue Toggle.
func FAQ(items []QA, open *ui.Signal[string], o FAQOptions) ui.Element {
	def(&o.Title, "Frequently asked questions")
	for _, q := range items {
		if q.Answer == "" {
			panic(fmt.Sprintf("marketing: FAQ question %q needs an answer", q.Question))
		}
	}
	id := func(q QA) string { return q.ID }
	distinct("FAQ", o.Title, items, func(q QA) string { return q.Question }, id)
	bad := fmt.Sprintf("marketing: FAQ %q needs questions and an open one among them", o.Title)
	if len(items) == 0 || open == nil {
		panic(bad)
	}
	now := ui.NewMemo(func() string {
		at := open.Get()
		if at != "" && !slices.Contains(column(items, id), at) {
			panic(bad)
		}
		return at
	})
	root := card().Role(ui.RoleList)
	return root.Children(func() {
		kit.CardHead("circle-help", o.Title, nil)
		ui.Column().BaseStyle(s.Padding(4, 8)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			for i, q := range items {
				on := func() bool { return now.Get() == q.ID }
				item := ui.Column().Style(filled).Role(ui.RoleListItem)
				if i > 0 {
					item.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
				}
				arrive(item).Children(func() {
					b := kit.Press(ui.ButtonBase().BaseStyle(questionBase).Style(filled, s.Radius(kit.Radius(1)), picked,
						s.Hover(s.Background(s.Palette.SurfaceHover))).Label(q.Question).Checked(on))
					kit.OnClick(b, sound.Toggle, func() {
						next := q.ID
						if open.Peek() == q.ID {
							next = ""
						}
						open.Set(next)
						root.SetChanged()
						kit.Log("FAQ", "toggled", "index", i, "open", next != "")
					}).Children(func() {
						say(q.Question, 0.88, bold, flexible)
						glyph("chevron-down", 16).Style(muted, snappy, s.When(on, s.Rotate(180)))
					})
					layout.Collapse(on, func() { mute(q.Answer, 0.84, filled).BaseStyle(s.Padding(0, 8, 12, 8)) })
				})
			}
		})
	})
}
