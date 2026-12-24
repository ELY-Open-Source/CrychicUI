package data

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// drag moves the pointer from a to b, pressed.
func drag(tt *ui.Tester, a, b ui.Rect, dy float32) {
	from, to := middle(a), middle(b)
	to.Y += dy
	tt.Press(from, 0)
	for i := 1; i <= 8; i++ {
		k := float32(i) / 8
		tt.MoveTo(ui.Point{X: from.X + (to.X-from.X)*k, Y: from.Y + (to.Y-from.Y)*k})
		tt.Advance(16 * time.Millisecond)
	}
	tt.Release(to)
	tt.Frame()
}

func board(lanes ...Lane) *ui.Signal[[]Lane] { return ui.NewSignalFunc(lanes, nil) }

func TestKanban(t *testing.T) {
	lanes := board(Lane{"todo", "To do", []string{"A", "B"}}, Lane{"done", "Done", []string{"C"}})
	cards := func(i int) []string { return lanes.Peek()[i].Cards }
	changes, changed := count()
	tt := uitest.Open(t, func() { Kanban("Board", lanes).OnChange(changed) }, 900, 500)
	uitest.Settles(t, tt, "board")
	before := uitest.Baseline()
	// The board takes the first Tab, a card the second.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Alt, ui.KeyRight)
	if !slices.Equal(cards(1), []string{"A", "C"}) {
		t.Fatalf("Alt+Right: %v", lanes.Peek())
	}
	// The moved card keeps focus in its new lane.
	tt.Key(ui.Alt, ui.KeyLeft)
	if !slices.Equal(cards(0), []string{"A", "B"}) || !slices.Equal(cards(1), []string{"C"}) {
		t.Fatalf("Alt+Left: %v", lanes.Peek())
	}
	uitest.Settles(t, tt, "moves")
	drag(tt, uitest.Find(t, tt, "B"), uitest.Find(t, tt, "C"), 0)
	if !slices.Equal(cards(1), []string{"B", "C"}) {
		t.Fatalf("drop on C: %v", lanes.Peek())
	}
	uitest.Rests(t, tt, "drop")
	c := uitest.Find(t, tt, "C")
	drag(tt, uitest.Find(t, tt, "A"), c, c.H)
	if len(cards(0)) != 0 || !slices.Equal(cards(1), []string{"B", "C", "A"}) {
		t.Fatalf("drop on lane: %v", lanes.Peek())
	}
	if *changes != 4 {
		t.Errorf("changed %d", *changes)
	}
	uitest.Cues(t, before, sound.Drop, sound.Drop, sound.Drop, sound.Drop)
	lanes.Set([]Lane{{"todo", "To do", []string{"D"}}, {"done", "Done", nil}})
	tt.Frame()
	if !tt.HasText("D") || *changes != 4 {
		t.Errorf("app's lanes %q, changed %d", tt.Texts(), *changes)
	}
	rejects(t, `data: Kanban "x" items need distinct text`, func() {
		Kanban("x", board(Lane{"1", "a", []string{"x"}}, Lane{"2", "b", []string{"x"}}))
	})
}

func TestKanbanEdgesAndFlight(t *testing.T) {
	lanes := board(Lane{"todo", "To do", []string{"A"}}, Lane{"done", "Done", nil})
	changes, changed := count()
	tt := uitest.Open(t, func() { Kanban("Board", lanes).OnChange(changed) }, 900, 500)
	uitest.Settles(t, tt, "board")
	before := uitest.Baseline()
	if err := tt.Focus("A"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Alt, ui.KeyUp)
	tt.Key(ui.Alt, ui.KeyLeft)
	if *changes != 0 {
		t.Fatalf("edge moves reported %d changes: %v", *changes, lanes.Peek())
	}
	uitest.Cues(t, before)
	from := uitest.Find(t, tt, "A").X
	tt.Key(ui.Alt, ui.KeyRight)
	tt.Advance(60 * time.Millisecond)
	mid := uitest.Find(t, tt, "A").X
	uitest.Settles(t, tt, "flight")
	to := uitest.Find(t, tt, "A").X
	if len(lanes.Peek()[1].Cards) != 1 || mid <= from+1 || mid >= to-1 {
		t.Errorf("card at %v mid-flight, from %v to %v", mid, from, to)
	}
}

func TestMasterDetail(t *testing.T) {
	chosen := ui.NewSignal("")
	changes, changed := count()
	tt := uitest.Open(t, func() {
		MasterDetail("Mail", []string{"Alpha", "Beta"}, chosen, func(it string) { ui.Text("Body " + it) }, MasterDetailOptions{}).OnChange(changed)
	}, 700, 400)
	if !tt.HasText("Choose an item") {
		t.Fatalf("shows %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Beta")
	if chosen.Peek() != "Beta" || tinted(tt, uitest.Find(t, tt, "Body Beta"), s.Palette.Text) {
		t.Fatalf("chosen %q, detail did not fade in: %q", chosen.Peek(), tt.Texts())
	}
	uitest.Settles(t, tt, "fade")
	if !tinted(tt, uitest.Find(t, tt, "Body Beta"), s.Palette.Text) {
		t.Fatal("detail never showed")
	}
	uitest.Click(t, tt, "Beta")
	uitest.Cues(t, before, sound.Select)
	chosen.Set("Alpha")
	tt.Frame()
	if !tt.HasText("Body Alpha") || *changes != 1 {
		t.Errorf("app's choice %q, changed %d", tt.Texts(), *changes)
	}
	rejects(t, `data: MasterDetail "x" needs items, a choice or -1, and a detail`, func() {
		MasterDetail("x", []string{"a"}, ui.NewSignal("b"), func(string) {}, MasterDetailOptions{})
	})
}

func TestAccordionList(t *testing.T) {
	open := ui.NewSignal("")
	changes, changed := count()
	answers := map[string]string{"Shipping": "Two days", "Returns": "Thirty days"}
	tt := uitest.Open(t, func() {
		AccordionList("FAQ", []string{"Shipping", "Returns"}, open, func(title string) { ui.Text(answers[title]) }).OnChange(changed)
	}, 500, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Returns")
	if open.Peek() != "Returns" || !tt.HasText("Thirty days") {
		t.Fatalf("open %q, %q", open.Peek(), tt.Texts())
	}
	uitest.Settles(t, tt, "open")
	uitest.Click(t, tt, "Shipping")
	if open.Peek() != "Shipping" || !tt.HasText("Two days") {
		t.Fatalf("open %q", open.Peek())
	}
	uitest.Settles(t, tt, "switch")
	if tt.HasText("Thirty days") {
		t.Error("two rows open")
	}
	uitest.Click(t, tt, "Shipping")
	if open.Peek() != "" || *changes != 3 {
		t.Errorf("open %q, changed %d", open.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle)
	open.Set("Returns")
	tt.Frame()
	if !tt.HasText("Thirty days") || *changes != 3 {
		t.Errorf("app's open %q, changed %d", tt.Texts(), *changes)
	}
}

func TestTagCloud(t *testing.T) {
	chosen := ui.NewSignal("")
	changes, changed := count()
	tt := uitest.Open(t, func() {
		TagCloud("Topics", []Tag{{"g", "go", 10}, {"r", "rust", 1}}, chosen).OnChange(changed)
	}, 500, 300)
	uitest.Settles(t, tt, "cloud")
	if g, r := uitest.Find(t, tt, "go"), uitest.Find(t, tt, "rust"); g.H <= r.H*1.5 {
		t.Errorf("go %v not larger than rust %v", g.H, r.H)
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "rust")
	if chosen.Peek() != "r" || *changes != 1 {
		t.Errorf("chosen %q, changed %d", chosen.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Tap)
	chosen.Set("g")
	tt.Frame()
	if !tt.Checked("go") || *changes != 1 {
		t.Errorf("app's choice: shown %v, changed %d", tt.Checked("go"), *changes)
	}
	rejects(t, `data: TagCloud "x" weights must be finite and not negative`, func() { TagCloud("x", []Tag{{"1", "a", math.NaN()}}, chosen) })
}

func TestDataCards(t *testing.T) {
	chosen := ui.NewSignal("")
	changes, changed := count()
	tt := uitest.Open(t, func() {
		DataCards("Clients", []Entry{{"a", "Acme", []Pair{{"City", "Oslo"}}}, {"g", "Globex", nil}}, chosen).OnChange(changed)
	}, 700, 400)
	uitest.Settles(t, tt, "cards")
	if !tt.HasText("Oslo") {
		t.Fatalf("shows %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Globex")
	if chosen.Peek() != "g" || *changes != 1 {
		t.Errorf("chosen %q, changed %d", chosen.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Tap)
	chosen.Set("a")
	tt.Frame()
	if !tt.Checked("Acme") || *changes != 1 {
		t.Errorf("app's choice: shown %v, changed %d", tt.Checked("Acme"), *changes)
	}
	rejects(t, `data: DataCards "x" items need distinct text`, func() {
		DataCards("x", []Entry{{ID: "1", Title: "a"}, {ID: "2", Title: "a"}}, ui.NewSignal(""))
	})
}

func TestRecordViewAndAuditTrail(t *testing.T) {
	tt := uitest.Open(t, func() {
		RecordView("Order", []Section{{"b", "Buyer", []Pair{{"Name", "Ada"}}}, {"p", "Payment", []Pair{{"Card", "•• 42"}}}})
		AuditTrail("Changes", []Audit{{"1", "Grace", "Renamed the file", "2 min ago"}})
	}, 600, 500)
	uitest.Settles(t, tt, "record")
	for _, text := range []string{"Buyer", "Ada", "•• 42", "Renamed the file", "2 min ago"} {
		if !tt.HasText(text) {
			t.Errorf("no %q in %q", text, tt.Texts())
		}
	}
	rejects(t, `data: AuditTrail "x" audits need who and what`, func() { AuditTrail("x", []Audit{{ID: "1", What: "a"}}) })
	rejects(t, `data: RecordView "x" needs sections`, func() { RecordView("x", []Section{}) })
}

func TestVersionList(t *testing.T) {
	current := ui.NewSignal("2")
	versions := []Version{{"1", "v1", "May 1", "First draft"}, {"2", "v2", "May 3", ""}}
	changes, changed := count()
	tt := uitest.Open(t, func() { VersionList("History", versions, current, VersionListOptions{}).OnChange(changed) }, 500, 300)
	uitest.Settles(t, tt, "versions")
	before := uitest.Baseline()
	if _, ok := tt.Find("Restore v2"); ok {
		t.Fatal("the current version offers restore")
	}
	uitest.Click(t, tt, "Restore v1")
	if current.Peek() != "1" || *changes != 1 {
		t.Fatalf("current %q, changed %d", current.Peek(), *changes)
	}
	if _, ok := tt.Find("Restore v2"); !ok {
		t.Error("v2 does not offer restore")
	}
	uitest.Cues(t, before, sound.Success)
	current.Set("2")
	tt.Frame()
	if _, ok := tt.Find("Restore v1"); !ok || *changes != 1 {
		t.Errorf("app's version: v1 offers restore %v, changed %d", ok, *changes)
	}
	rejects(t, `data: VersionList "x" needs versions and a current one`, func() {
		VersionList("x", versions, ui.NewSignal("3"), VersionListOptions{})
	})
}
