package gallery

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var errNoText = errors.New("text not shown")

func pingDemo(log func(string)) {
	ui.Button("Ping").OnClick(func() { log("pinged") })
}

var pingEntry = Entry{ID: 1, Name: "PingBox", Category: "layout", Summary: "Answers a ping.", Demo: pingDemo}

// withEntry registers pingEntry alone for one test.
func withEntry(t testing.TB) {
	t.Helper()
	old := entries
	entries, codes["pingDemo"] = []Entry{pingEntry}, "func pingDemo() {}\n"
	t.Cleanup(func() {
		entries = old
		delete(codes, "pingDemo")
	})
}

func open(t testing.TB, path string) (*App, *ui.Tester) {
	t.Helper()
	a := New(path)
	return a, uitest.OpenAt(t, time.Date(2026, 3, 12, 10, 0, 0, 0, time.Local), a.View, 1280, 820)
}

func TestHome(t *testing.T) {
	withEntry(t)
	a, tt := open(t, "/")
	for _, s := range []string{"Components", "Categories", "Sound cues", "Layout", "Geo", "1 components"} {
		if !tt.HasText(s) {
			t.Errorf("home lacks %q", s)
		}
	}
	if s := a.Snapshot(); !s.Built || s.Page != "/" {
		t.Errorf("snapshot %+v", s)
	}
	uitest.Click(t, tt, "Layout")
	tt.Advance(time.Second)
	if a.Snapshot().Page != "/c/layout" || !tt.HasText("PingBox") {
		t.Errorf("page %q, texts %q", a.Snapshot().Page, tt.Texts())
	}
}

func TestCategoryCard(t *testing.T) {
	withEntry(t)
	a, tt := open(t, "/")
	card := uitest.Find(t, tt, "0 components")
	img, inked := tt.Image(), false
	for y := card.Y - 44; y < card.Y-28; y++ {
		for x := card.X; x < card.X+16; x++ {
			inked = inked || img.RGBAAt(int(x), int(y)).R < 128
		}
	}
	if !inked {
		t.Error("no icon above the start of the card's text")
	}
	tt.ClickAt(ui.Point{X: card.X + 4, Y: card.Y + 4})
	if got := a.Snapshot().Page; got != "/c/typography" {
		t.Errorf("card opened %q", got)
	}
}

func TestSidebarFollowsRouter(t *testing.T) {
	withEntry(t)
	a, tt := open(t, pingEntry.Path())
	chosen := func(name string) bool {
		t.Helper()
		at, ok := tt.AccessByRole(ui.RoleTreeItem, name)
		if !ok {
			t.Fatalf("no sidebar item %q", name)
		}
		return at.Selected
	}
	if !chosen("Layout 1") || chosen("Home") {
		t.Error("an entry does not choose its category")
	}
	a.Go("/")
	tt.Frame()
	if chosen("Layout 1") || !chosen("Home") {
		t.Error("the sidebar did not follow the router")
	}
}

func TestComponentPage(t *testing.T) {
	withEntry(t)
	a, tt := open(t, pingEntry.Path())
	for _, s := range []string{"PingBox", "Answers a ping.", "0001 · layout", "Code"} {
		if !tt.HasText(s) {
			t.Errorf("page lacks %q", s)
		}
	}
	if got, ok := tt.AccessByRole(ui.RoleTextField, "Code editor"); !ok || got.Value != codes["pingDemo"] {
		t.Errorf("code panel shows %q", got.Value)
	}
	uitest.Click(t, tt, "Ping")
	if !tt.HasText("PingBox: pinged") {
		t.Errorf("log strip lacks the event: %q", tt.Texts())
	}
	for range keepEvents + 1 {
		uitest.Click(t, tt, "Ping")
	}
	if got := len(a.events.Peek()); got != keepEvents {
		t.Errorf("strip keeps %d events, want %d", got, keepEvents)
	}
}

func TestNotFound(t *testing.T) {
	withEntry(t)
	for _, p := range []string{"/c/nope", "/c/layout/nope", "/x"} {
		if _, tt := open(t, p); !tt.HasText("Not found") {
			t.Errorf("%s: no Not found", p)
		}
	}
}

func TestSearch(t *testing.T) {
	withEntry(t)
	a, tt := open(t, "/")
	uitest.Click(t, tt, "Search components")
	tt.Type("ping")
	if !tt.HasText("1 results") || tt.HasText("Sound cues") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if got := a.Snapshot(); got.Shown != "" || got.Demo != (ui.Rect{}) {
		t.Errorf("snapshot while searching %+v", got)
	}
	a.query.Set("nothing like it")
	tt.Frame()
	if !tt.HasText("0 results") || tt.HasText("PingBox") {
		t.Errorf("texts %q", tt.Texts())
	}
	a.query.Set("PING")
	tt.Frame()
	uitest.Click(t, tt, "PingBox")
	tt.Advance(time.Second)
	if a.query.Peek() != "" || a.Snapshot().Page != pingEntry.Path() || tt.HasText("1 results") {
		t.Errorf("query %q, page %q", a.query.Peek(), a.Snapshot().Page)
	}
}

func TestShownPage(t *testing.T) {
	withEntry(t)
	for path, want := range map[string]string{"/": "/", "/c/layout": "/c/layout", pingEntry.Path(): pingEntry.Path(),
		"/c/not-a-category": "", "/c/layout/no-such": ""} {
		a, tt := open(t, path)
		tt.Frame()
		if got := a.Snapshot().Shown; got != want {
			t.Errorf("%s shows %q, want %q", path, got, want)
		}
	}
	if s := New("/").Snapshot(); s != (Snapshot{}) {
		t.Errorf("snapshot before the view %+v", s)
	}
}

// Three known paths: a page, an empty page, and nothing.
func TestShownNeedsARenderedPage(t *testing.T) {
	a := New("/")
	tt := uitest.Open(t, func() {
		a.router.View(func(r *ui.Route) {
			var body ui.Element
			switch r.Path() {
			case "/":
				body = page(func() { title("Home", 1) })
			case "/c/layout":
				body = page(func() {})
			}
			a.track(r, body, ui.Element{})
		})
		a.built = true
	}, 600, 400)
	check := func(when, page, shown string) {
		t.Helper()
		tt.Advance(time.Second)
		if got := a.Snapshot(); got.Page != page || got.Shown != shown {
			t.Errorf("%s: snapshot %+v, want page %q, shown %q", when, got, page, shown)
		}
	}
	check("a page", "/", "/")
	a.Go("/c/layout")
	check("an empty page", "/c/layout", "")
	a.router.Back()
	check("back", "/", "/")
	a.Go("/c/button")
	check("nothing", "/c/button", "")
	a.router.Back()
	check("back again", "/", "/")
}

func TestShownFollowsTheSearch(t *testing.T) {
	withEntry(t)
	a, tt := open(t, pingEntry.Path())
	before := a.Snapshot()
	if before.Shown != pingEntry.Path() || before.Demo.W == 0 {
		t.Fatalf("first frame: snapshot %+v", before)
	}
	a.query.Set("ping")
	tt.Frame()
	if got := a.Snapshot(); got.Shown != "" || got.Demo != (ui.Rect{}) {
		t.Errorf("searching: snapshot %+v", got)
	}
	a.query.Set("")
	tt.Frame()
	if got := a.Snapshot(); got != before {
		t.Errorf("search cleared: snapshot %+v, want %+v", got, before)
	}
}

// The router keeps pages, so going back builds none.
func TestSnapshotFollowsKeptPages(t *testing.T) {
	withEntry(t)
	other := pingEntry
	other.ID, other.Name = 2, "PingTall"
	other.Demo = func(log func(string)) { ui.Box().Style(s.Height(300)) }
	entries = append(entries, other)
	name := funcName(other.Demo)
	codes[name] = "func tall() {}\n"
	t.Cleanup(func() { delete(codes, name) })
	a, tt := open(t, pingEntry.Path())
	check := func(when, shown string, height float32) {
		t.Helper()
		tt.Advance(time.Second)
		got := a.Snapshot()
		if got.Shown != shown || (got.Demo.H > 300) != (height > 300) || (got.Demo.W > 0) != (height > 0) {
			t.Errorf("%s: snapshot %+v, want %s", when, got, shown)
		}
	}
	check("first", pingEntry.Path(), 80)
	a.Go(other.Path())
	check("second", other.Path(), 350)
	a.router.Back()
	check("back", pingEntry.Path(), 80)
	a.router.Forward()
	check("forward", other.Path(), 350)
	a.Go("/c/layout")
	check("category", "/c/layout", 0)
	a.Go("/c/nope")
	check("not found", "", 0)
	a.router.Back()
	check("back from not found", "/c/layout", 0)
	a.Go(pingEntry.Path())
	check("again", pingEntry.Path(), 80)
	for i := 0; i < 2; i++ {
		a.router.Back()
	}
	check("back two", other.Path(), 350)
}

func TestAppearance(t *testing.T) {
	_, tt := open(t, "/")
	check := func(when string, want s.Color) {
		t.Helper()
		tt.Advance(time.Second)
		if p := tt.Image().RGBAAt(1200, 400); p.R != want.R || p.G != want.G || p.B != want.B {
			t.Errorf("%s background %v, want %v", when, p, want)
		}
	}
	uitest.Click(t, tt, "Dark")
	check("dark", ui.DarkTheme().Background)
	uitest.Click(t, tt, "Light")
	check("light", ui.LightTheme().Background)
	tt.SetDark(true)
	check("light on a dark system", ui.LightTheme().Background)
	uitest.Click(t, tt, "System")
	check("dark system", ui.DarkTheme().Background)
	tt.SetDark(false)
	check("light system", ui.LightTheme().Background)
}

func TestSoundSwitch(t *testing.T) {
	t.Cleanup(func() { sound.SetEnabled(false) })
	_, tt := open(t, "/")
	uitest.Click(t, tt, "Sound")
	if !sound.Enabled() {
		t.Fatal("switch did not enable sound")
	}
	uitest.Click(t, tt, "Sound")
	if sound.Enabled() {
		t.Error("switch did not mute sound")
	}
}

func TestCueStrip(t *testing.T) {
	uitest.Baseline()
	sound.Play(sound.Success)
	_, tt := open(t, "/")
	ends := func(when, want string) {
		t.Helper()
		ts := tt.Texts()
		if got := ts[len(ts)-1]; !strings.HasSuffix(got, want) || len(strings.Fields(got)) != 8 {
			t.Errorf("%s: cue strip %q, want 8 ending in %q", when, got, want)
		}
	}
	ends("at the start", "drum success")
	sound.Play(sound.Error)
	tt.Frame()
	ends("after a cue", "success error")
	// A cue from another goroutine reaches the strip too.
	done := make(chan struct{})
	go func() { defer close(done); sound.Play(sound.Send) }()
	<-done
	tt.Frame()
	ends("from a goroutine", "error send")
	uitest.Rests(t, tt, "cue strip")
}

func TestSources(t *testing.T) {
	raw := "func demoR() string {\n\treturn `a\n}\nb`\n}"
	got := sources(fstest.MapFS{"demos_x.go": {Data: []byte(
		"package gallery\r\n\r\n// A doc.\r\nfunc demoA(c int) {\r\n\tx()\r\n}\r\n\r\nfunc demoB() { x() }\r\n\r\n" +
			"func (e Entry) M() {\r\n}\r\n\r\n" + strings.ReplaceAll(raw, "\n", "\r\n") + "\r\n")}})
	want := map[string]string{"demoA": "func demoA(c int) {\n\tx()\n}", "demoB": "func demoB() { x() }", "demoR": raw}
	if len(got) != len(want) {
		t.Errorf("sources = %q", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("broken file did not panic")
		}
	}()
	sources(fstest.MapFS{"demos_y.go": {Data: []byte("package gallery\nfunc demoB() {\n")}})
}

func TestCodeNeedsTheDemosSource(t *testing.T) {
	uitest.Panics(t, `gallery: Entry "PingBox" no source for Demo "pingDemo" (must be in gallery/demos*.go)`, func() { pingEntry.Code() })
	uitest.Panics(t, `gallery: Entry "Bare" no source for Demo "" (must be in gallery/demos*.go)`, func() { Entry{Name: "Bare"}.Code() })
}

func TestRegisterSortsByID(t *testing.T) {
	old := entries
	t.Cleanup(func() { entries = old })
	entries = nil
	register(Entry{ID: 5}, Entry{ID: 9})
	register(Entry{ID: 2}, Entry{ID: 7})
	for i, want := range []int{2, 5, 7, 9} {
		if Entries()[i].ID != want {
			t.Errorf("entry %d has ID %d, want %d", i, Entries()[i].ID, want)
		}
	}
}

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{"Stack": "stack", "KPIGrid": "kpi-grid", "Base64Tool": "base64-tool"} {
		if got := (Entry{Name: in}).Slug(); got != want {
			t.Errorf("slug(%s) = %s, want %s", in, got, want)
		}
	}
}

func TestCategories(t *testing.T) {
	seen := map[string]bool{}
	for _, k := range Categories {
		icon.Must(k.Icon)
		if seen[k.Key] {
			t.Errorf("category %s twice", k.Key)
		}
		seen[k.Key] = true
	}
	if len(Categories) != 39 {
		t.Errorf("categories = %d, want 39", len(Categories))
	}
}
