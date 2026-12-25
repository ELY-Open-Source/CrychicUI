package gallery

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/layout"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func init() {
	register(Entry{1502, "Workspace", "layout", "Split groups of tabs; drag, close and resize.", demoWorkspace})
}

func demoWorkspace(log func(string)) {
	lines := func(rows ...string) func() {
		return func() {
			for _, r := range rows {
				ui.Text(r).Style(s.SingleLine(true))
			}
		}
	}
	panels := []layout.WorkspacePanel{
		{ID: "files", Title: "Files", Content: lines("cmd/server/main.go", "internal/billing/invoice.go", "README.md")},
		{ID: "search", Title: "Search", Content: func() {
			query := ui.NewSignal("")
			ui.TextInput(query).Label("Search the project").Placeholder("Search the project").
				OnChange(func() { log(fmt.Sprintf("query: %d characters", len(query.Peek()))) })
		}},
		{ID: "invoice", Title: "invoice.go", Content: lines("func Total(items []Item) Money {", "    var sum Money", "    for _, it := range items {")},
		{ID: "preview", Title: "Preview", Content: lines("Invoice 2041", "Amara Okafor", "Design review, 6 hours")},
		{ID: "terminal", Title: "Terminal", Content: lines("$ go test ./internal/billing", "ok  billing  0.41s")},
	}
	start := layout.WorkspaceLayout{Percent: 36,
		First: &layout.WorkspaceLayout{Panels: []string{"files", "search"}},
		Second: &layout.WorkspaceLayout{Vertical: true, Percent: 62,
			First:  &layout.WorkspaceLayout{Panels: []string{"invoice", "preview"}},
			Second: &layout.WorkspaceLayout{Panels: []string{"terminal"}}}}
	open := ui.NewSignalFunc(start, layout.WorkspaceLayout.Equal)
	ui.Column().Style(s.Gap(8), s.Width(500)).Children(func() {
		layout.Workspace("Project", panels, open).Style(s.Height(320)).OnChange(func() {
			var shown []string
			var walk func(l layout.WorkspaceLayout)
			walk = func(l layout.WorkspaceLayout) {
				if l.First == nil {
					shown = append(shown, strings.Join(l.Panels, " "))
					return
				}
				walk(*l.First)
				walk(*l.Second)
			}
			walk(open.Peek())
			log("groups: " + strings.Join(shown, " | "))
		})
		ui.Button("Reset layout").OnClick(func() {
			open.Set(start)
			log("layout reset")
		})
	})
}
