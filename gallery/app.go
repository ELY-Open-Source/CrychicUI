package gallery

import (
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

const keepEvents = 6

// App is the gallery that desktop and browser share.
type App struct {
	router *ui.Router
	query  *ui.Signal[string]
	mode   *ui.Signal[int]
	events *ui.Signal[[]string]
	shown  shownPage
	built  bool
}

// shownPage is the router's page and what proves it rendered.
type shownPage struct {
	path string
	seen ui.Reader[bool]
	demo ui.Element
}

// Snapshot is what the browser hook reads between frames.
type Snapshot struct {
	Page  string
	Built bool
	// Shown is the rendered page's path; empty when not found.
	Shown string
	// Demo bounds the demo card; zero off entry pages.
	Demo ui.Rect
}

// New opens the gallery at path.
func New(path string) *App {
	return &App{router: ui.NewRouter(path), query: ui.NewSignal(""), mode: ui.NewSignal(0),
		events: ui.NewSignalFunc([]string(nil), nil)}
}

// Snapshot reads the gallery as it is now, between frames.
func (a *App) Snapshot() Snapshot {
	if !a.built {
		return Snapshot{}
	}
	snap := Snapshot{Page: a.router.Location(), Built: true}
	if p := a.shown; p.seen.Peek() {
		snap.Shown, snap.Demo = p.path, p.demo.Bounds()
	}
	return snap
}

func (a *App) searching() bool { return strings.TrimSpace(a.query.Get()) != "" }

// View is the window's content.
func (a *App) View() {
	c := ui.Current()
	ui.Watch(a.mode.Get, func(mode, _ int) {
		// nil follows the system.
		c.SetTheme([]*ui.Theme{nil, ui.LightTheme(), ui.DarkTheme()}[mode])
	})
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		a.topBar()
		ui.Divider()
		ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
			a.sidebar()
			// Hidden, not Show: a search keeps the pages.
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Hidden(a.searching).Children(a.pages)
			ui.Show(a.searching, a.results)
		})
		ui.Divider()
		a.statusBar()
	})
	a.built = true
}

// Go opens path and clears the search.
func (a *App) Go(path string) {
	a.query.Set("")
	if path != a.router.Location() {
		slog.Debug("crychic: gallery go", "path", path)
		a.router.Push(path)
	}
}

// logger keeps a demo's events for the status strip.
func (a *App) logger(e Entry) func(string) {
	return func(ev string) {
		// The strip shows the event; the log never does.
		slog.Debug("crychic: gallery event", "entry", e.Name)
		evs := append(slices.Clone(a.events.Peek()), e.Name+": "+ev)
		a.events.Set(evs[max(0, len(evs)-keepEvents):])
	}
}

// codePanel is one page's editor: kept pages cannot share.
func codePanel(e Entry) *editor.State {
	buf := editor.NewBuffer(e.Code())
	buf.SetLanguage(editor.LanguageFor("demo.go"))
	return &editor.State{Buffer: buf, ReadOnly: true}
}

func matches(q string) []*Entry {
	q = strings.ToLower(strings.TrimSpace(q))
	var out []*Entry
	for i := range entries {
		e := &entries[i]
		if strings.Contains(strings.ToLower(e.Name+" "+e.Category+" "+e.Summary), q) {
			out = append(out, e)
		}
	}
	return out
}
