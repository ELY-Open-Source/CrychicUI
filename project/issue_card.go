package project

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Issue is one project issue; Assignee and Points are optional.
type Issue struct {
	Key, Title, Type, Assignee string
	Priority                   PriorityLevel
	Points                     int
}

// IssueCardOptions are the priority labels.
type IssueCardOptions struct{ Urgent, High, Medium, Low string }

// IssueCard shows key, title, type icon, and priority.
func IssueCard(issue func() Issue, o IssueCardOptions) ui.Element {
	now := checkedIssue("IssueCard", issue)
	def(&o.Urgent, "Urgent")
	def(&o.High, "High")
	def(&o.Medium, "Medium")
	def(&o.Low, "Low")
	assignee := func() string { return now().Assignee }
	root := kit.Lift(kit.Card().BaseStyle(across, s.Gap(12), s.Padding(10, 12)).Style(filled, halfHover())).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
		tile(func() string { mark, _ := issueLook(now().Type); return mark },
			func() s.Color { _, ink := issueLook(now().Type); return ink })
		ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
			ui.Box().BaseStyle(across, s.Gap(6)).Children(func() {
				ui.Text(func() string { return now().Key }).Style(s.Font("monospace"), rem(0.7), bold, muted, kept)
				kit.Muted(func() string { return now().Type }).Style(rem(0.7), kept)
			})
			ui.Text(func() string { return now().Title }).Style(rem(0.85), bold, s.SingleLine(true), s.MinWidth(0))
		})
		ui.Box().BaseStyle(across, s.Gap(4)).Style(kept, s.TextColor(func() s.Color { _, ink := priorityLook(now().Priority); return ink })).
			Children(func() {
				glyph(func() string { mark, _ := priorityLook(now().Priority); return mark }, 14)
				ui.Text(func() string { return priorityText(now().Priority, o.Urgent, o.High, o.Medium, o.Low) }).Style(rem(0.7), bold, kept)
			})
		ui.Show(func() bool { return now().Points > 0 }, func() {
			kit.Chip(func() string { return fmt.Sprint(now().Points) }, s.Palette.TextMuted)
		})
		ui.Show(func() bool { return assignee() != "" }, func() { face(assignee, 6, 0.6).Tooltip(assignee) })
	})
}

func validIssue(component string, issue Issue) {
	if issue.Key == "" || issue.Title == "" || issue.Type == "" || issue.Priority > Low || issue.Points < 0 {
		panic(fmt.Sprintf("project: %s has an invalid issue %q", component, issue.Key))
	}
}

// checkedIssue follows read and rejects an invalid issue.
func checkedIssue(component string, read func() Issue) func() Issue {
	if read == nil {
		validIssue(component, Issue{})
	}
	return ui.NewMemo(func() Issue {
		issue := read()
		validIssue(component, issue)
		return issue
	}).Get
}

// issueLook is an issue type's icon and ink.
func issueLook(kind string) (string, s.Color) {
	switch strings.ToLower(kind) {
	case "bug":
		return "bug", s.Palette.Danger
	case "story":
		return "bookmark", s.Palette.Success
	case "task":
		return "square-check", s.Palette.Accent
	case "epic":
		return "zap", s.Palette.Warning
	}
	return "circle-dot", s.Palette.TextMuted
}
