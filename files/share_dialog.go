package files

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SharePerson is one person, their email and access role.
type SharePerson struct {
	// ID stays the same for the life of a person.
	ID, Name, Email, Role string
}

// ShareDialogOptions word the dialog.
type ShareDialogOptions struct {
	Title, Copy, Anyone string
	// OnCopy runs once the link is on the clipboard.
	OnCopy func()
}

// ShareDialog shows people with their roles and a copyable link.
func ShareDialog[V ui.ListValue[SharePerson], L ui.StringValue](label string, people V, link L, o ShareDialogOptions) ui.Element {
	bad := fmt.Sprintf("files: ShareDialog %q needs people and a link", label)
	if kit.IsNil(link) {
		panic(bad)
	}
	url := checked(words(link), func(v string) bool { return v != "" }, bad)
	all := follow("ShareDialog", label, bad, people, func(p SharePerson) string { return p.ID }, func(now []SharePerson) {
		seen := map[string]bool{}
		for _, p := range now {
			if p.Name == "" || p.Role == "" || seen[p.Name+"\x00"+p.Email] {
				panic(fmt.Sprintf("files: ShareDialog %q people need unique names and roles", label))
			}
			seen[p.Name+"\x00"+p.Email] = true
		}
	})
	def(&o.Title, "People with access")
	def(&o.Copy, "Copy link")
	def(&o.Anyone, "Anyone with the link can view")
	root, stagger := card().Role(ui.RoleDialog).Label(label), kit.Stagger()
	return kit.Arrive(root, kit.From{Y: 8, Scale: 0.98, Fade: 1}, 0).Children(func() {
		kit.CardHead("share-2", label, nil)
		ui.Column().BaseStyle(s.Gap(4), s.Padding(8, 12)).Style(filled).Children(func() {
			muted(o.Title, 0.7, bold).BaseStyle(s.Padding(0, 0, 4, 0))
			rows(all, func(_ string, now *ui.Memo[SharePerson]) {
				name := func() string { return now.Get().Name }
				stagger(ui.Box().BaseStyle(across, s.Gap(10), s.Padding(4, 0)).Style(filled)).Children(func() {
					display.Avatar(name, nil).Style(s.Size(kit.Space(8)), s.FontSize(kit.Rem(0.7)), whole)
					ui.Column().Style(grown).Children(func() {
						text(name, 0.85, bold, filled, single)
						ui.Show(func() bool { return now.Get().Email != "" }, func() {
							muted(func() string { return now.Get().Email }, 0.75, filled, single)
						})
					})
					kit.Chip(func() string { return now.Get().Role }, s.Palette.TextMuted)
				})
			})
		})
		ui.Column().BaseStyle(s.Gap(8), s.Padding(10, 12)).Style(filled, above, s.Background(s.Palette.Surface)).Children(func() {
			ui.Box().BaseStyle(across, s.Gap(8)).Children(func() {
				ui.Box().BaseStyle(center, s.Size(24, 24)).Style(round, s.Background(s.Palette.Success.Alpha(0.14)), s.TextColor(s.Palette.Success)).
					Children(func() { mark("globe", 14) })
				text(o.Anyone, 0.8)
			})
			ui.Box().BaseStyle(across, s.Gap(8), s.Padding(4, 4, 4, 10)).Style(filled, edged, s.Background(s.Palette.Background), s.Radius(kit.Radius(1))).Children(func() {
				mark("link", 14, s.TextColor(s.Palette.TextMuted))
				text(url, 0.75, mono, grown, single)
				button.CopyButton(o.Copy, url, button.CopyButtonOptions{OnCopy: func() {
					kit.Log("ShareDialog", "copied", "people", len(all.Peek().ids))
					if o.OnCopy != nil {
						o.OnCopy()
					}
				}})
			})
		})
	})
}
