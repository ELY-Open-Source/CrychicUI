package social

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InviteOptions word the card; Label takes action, name.
type InviteOptions struct {
	Title, Copy, Copied, Invite, Invited, Label string
	// OnCopy hears the link copied.
	OnCopy func()
}

// Invite copies a link and invites contacts; cue Pop.
func Invite[V ui.ListValue[User]](link func() string, contacts V, invited *ui.Signal[map[string]bool], o InviteOptions) ui.Element {
	const bad = "social: Invite needs link, contacts, and state"
	needMap(invited, bad)
	url := datum(link, func(link string) {
		if link == "" {
			panic(bad)
		}
	})
	all := people("Invite", bad, contacts)
	def(&o.Title, "Invite people")
	def(&o.Copy, "Copy link")
	def(&o.Copied, "Copied")
	def(&o.Invite, "Invite")
	def(&o.Invited, "Invited")
	def(&o.Label, "%s %s")
	pill := toggles{"Invite", "invited", "send", o.Invited, o.Invite, o.Label, sound.Pop}
	root := card().Role(ui.RoleGroup)
	return root.Children(func() {
		kit.CardHead("user-plus", o.Title, nil)
		ui.Box().BaseStyle(across, s.Gap(8), s.Padding(12, 12, 4, 12)).Style(filled).Children(func() {
			ui.Box().BaseStyle(across, s.Gap(8), s.Padding(8, 10)).
				Style(flexible, muted, s.Radius(kit.Radius(1)), s.Background(s.Palette.Surface)).Children(func() {
				glyph("link", 14)
				ui.Text(url.Get).Style(size(0.8), restLine, s.TextColor(s.Palette.Text))
			})
			copyLink(url, o)
		})
		userList(all, 6, func(id string, at func() spot[User]) {
			avatar(func() User { return at().item }, 9)
			ui.Column().Style(flexible).Children(func() {
				line(nameOf(at), 0.85, bold)
				line(handleOf(at), 0.72, muted)
			})
			pill.add(root, invited, id, at)
		})
	})
}

// copyLink copies url, telling so until it changes.
func copyLink(url *ui.Memo[string], o InviteOptions) {
	c, copied := ui.Current(), ui.NewSignal("")
	done := func() bool { return copied.Get() == url.Get() }
	label, green := pick(done, o.Copied, o.Copy), s.Background(s.Palette.Success)
	b := ui.ButtonBase().BaseStyle(buttonRow, s.Gap(6), s.Padding(8, 12)).Label(label)
	kit.Press(b.Style(s.Radius(kit.Radius(1)), solid, s.When(done, green, s.Hover(green)))).Children(func() {
		icon := func(mark string) func() {
			return func() { kit.Arrive(glyph(mark, 14), kit.From{Scale: 0.5, Fade: 1}, 0) }
		}
		ui.Show(done, icon("check"), icon("copy"))
		ui.Text(label).ContentTransition(ui.ContentTransition{}).Style(size(0.8), bold, kept)
	})
	kit.OnClick(b, sound.Pop, func() {
		c.WriteClipboard(url.Peek())
		copied.Set(url.Peek())
		kit.Log("Invite", "copied")
		if o.OnCopy != nil {
			o.OnCopy()
		}
	})
}
