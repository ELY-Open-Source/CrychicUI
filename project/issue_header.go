package project

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IssueAction is an issue header action.
type IssueAction uint8

const (
	IssueNone IssueAction = iota
	IssueEdit
	IssueClose
)

// IssueHeaderOptions are the issue actions, states and priorities.
type IssueHeaderOptions struct{ Edit, Close, Todo, Doing, Done, Urgent, High, Medium, Low string }

// IssueHeader shows key, title, status, and actions.
func IssueHeader(issue func() Issue, status func() TaskStatus, action *ui.Signal[IssueAction], o IssueHeaderOptions) ui.Element {
	const bad = "project: IssueHeader has invalid data"
	now := checkedIssue("IssueHeader", issue)
	if status == nil || action == nil {
		panic(bad)
	}
	state := ui.NewMemo(func() TaskStatus {
		v := status()
		if v > Done || action.Get() > IssueClose {
			panic(bad)
		}
		return v
	})
	def(&o.Edit, "Edit")
	def(&o.Close, "Close")
	def(&o.Todo, "To do")
	def(&o.Doing, "Doing")
	def(&o.Done, "Done")
	def(&o.Urgent, "Urgent")
	def(&o.High, "High")
	def(&o.Medium, "Medium")
	def(&o.Low, "Low")
	root := card(s.Gap(10), s.Padding(12))
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(6)).Style(filled).Children(func() {
			glyph(func() string { mark, _ := issueLook(now().Type); return mark }, 14).
				Style(s.TextColor(func() s.Color { _, ink := issueLook(now().Type); return ink }))
			ui.Text(func() string { return now().Key }).Style(s.Font("monospace"), rem(0.75), bold, muted, kept)
			kit.Muted(func() string { return "· " + now().Type }).Style(rem(0.75), restLine)
			for _, item := range []struct {
				name, glyph string
				action      IssueAction
				ink         s.Color
			}{{o.Edit, "pencil", IssueEdit, s.Palette.Text}, {o.Close, "circle-check", IssueClose, s.Palette.Success}} {
				kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(4), s.Padding(4, 8)).Style(kept, s.Radius(kit.Radius(1)),
					s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.TextColor(item.ink),
					s.Hover(s.Background(s.Palette.SurfaceHover)))).Label(item.name).OnClick(func() {
					// Every click is an action, also the same one again.
					action.Set(item.action)
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("IssueHeader", "action", "action", item.action)
				}).Children(func() {
					glyph(item.glyph, 14)
					ui.Text(item.name).Style(rem(0.75), bold, kept)
				})
			}
		})
		ui.Text(func() string { return now().Title }).Style(rem(1.15), bold, filled)
		ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(6)).Style(filled).Children(func() {
			ui.DynamicOn(state.Get, func(at TaskStatus) {
				_, ink := statusLook(at)
				kit.Arrive(tag(func() string { return statusText(at, o.Todo, o.Doing, o.Done) }, always(ink)), kit.From{Scale: 0.8, Fade: 1}, 0)
			})
			tag(func() string { return priorityText(now().Priority, o.Urgent, o.High, o.Medium, o.Low) },
				func() s.Color { _, ink := priorityLook(now().Priority); return ink })
		})
	})
}
