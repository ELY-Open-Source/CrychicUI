package data

import (
	"fmt"
	"math"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

var fields, ops = []string{"Name", "Age"}, []string{"is", "contains"}

func ruled1(rs ...Rule) *ui.Signal[[]Rule] { return ui.NewSignalFunc(rs, nil) }

func TestFilterBuilder(t *testing.T) {
	rs := ruled1()
	changes, changed := count()
	tt := uitest.Open(t, func() { FilterBuilder("Filters", fields, ops, rs, FilterBuilderOptions{}).OnChange(changed) }, 600, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Add filter")
	if len(rs.Peek()) != 1 || rs.Peek()[0].Field != "Name" || rs.Peek()[0].Op != "is" || rs.Peek()[0].Value != "" {
		t.Fatalf("add: %+v", rs.Peek())
	}
	uitest.Settles(t, tt, "added")
	uitest.Click(t, tt, "Value 1")
	tt.Type("Ada")
	if rs.Peek()[0].Value != "Ada" {
		t.Fatalf("value %q", rs.Peek()[0].Value)
	}
	uitest.Click(t, tt, "Add filter")
	uitest.Click(t, tt, "Remove filter 1")
	if len(rs.Peek()) != 1 || rs.Peek()[0].Value != "" {
		t.Fatalf("remove first: %+v", rs.Peek())
	}
	uitest.Cues(t, before, sound.Pop, sound.Pop, sound.Delete)
	uitest.Settles(t, tt, "removed")
	was := *changes
	rs.Set([]Rule{{"z", "Age", "contains", "4"}})
	tt.Frame()
	if !tt.HasText("Age") || *changes != was || was < 4 {
		t.Errorf("app's rules %q, changed %d then %d", tt.Texts(), was, *changes)
	}
	rejects(t, `data: FilterBuilder "x" rules need an offered field and operator`, func() {
		FilterBuilder("x", fields, ops, ruled1(Rule{"1", "Height", "is", ""}), FilterBuilderOptions{})
	})
}

func TestQueryBuilder(t *testing.T) {
	q := ui.NewSignalFunc(Query{Rules: []Rule{{"1", "Name", "is", "Ada"}}}, nil)
	changes, changed := count()
	tt := uitest.Open(t, func() { QueryBuilder("Query", fields, ops, q, QueryBuilderOptions{}).OnChange(changed) }, 700, 500)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Any")
	uitest.Click(t, tt, "Add group")
	if g := q.Peek(); !g.Any || len(g.Groups) != 1 || len(g.Groups[0].Rules) != 1 {
		t.Fatalf("any and group: %+v", g)
	}
	uitest.Click(t, tt, "Remove group")
	uitest.Click(t, tt, "Add rule")
	if g := q.Peek(); len(g.Groups) != 0 || len(g.Rules) != 2 {
		t.Fatalf("remove group, add rule: %+v", g)
	}
	uitest.Click(t, tt, "Add group")
	// The top rule is built before the group.
	uitest.Click(t, tt, "Remove rule 1")
	if g := q.Peek(); len(g.Rules) != 1 || g.Rules[0].Value != "" || len(g.Groups) != 1 || *changes != 6 {
		t.Errorf("remove rule: %+v, changed %d", g, *changes)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Pop, sound.Delete, sound.Pop, sound.Pop, sound.Delete)
	q.Set(Query{Rules: []Rule{{"9", "Name", "is", "Grace"}}})
	tt.Frame()
	if !tt.Checked("All") || *changes != 6 {
		t.Errorf("app's query: all %v, changed %d", tt.Checked("All"), *changes)
	}
}

func TestQueryBuilderEditsNestedGroup(t *testing.T) {
	inner := Query{ID: "g", Groups: []Query{{ID: "h", Rules: []Rule{{"1", "Name", "is", ""}}}}}
	q := ui.NewSignalFunc(Query{Groups: []Query{inner}}, nil)
	tt := uitest.Open(t, func() { QueryBuilder("Query", fields, ops, q, QueryBuilderOptions{}) }, 700, 500)
	uitest.Click(t, tt, "Value 1")
	tt.Type("Ada")
	if got := q.Peek().Groups[0].Groups[0].Rules[0].Value; got != "Ada" || inner.Groups[0].Rules[0].Value != "" {
		t.Errorf("nested value %q, caller's own %q", got, inner.Groups[0].Rules[0].Value)
	}
}

func TestFacets(t *testing.T) {
	facets := []Facet{{"c", "Color", []FacetOption{{"cr", "Red", 12}, {"cb", "Blue", 3}}}, {"s", "Size", []FacetOption{{"sr", "Red", 1}}}}
	chosen := ui.NewSet[string]()
	changes, changed := count()
	tt := uitest.Open(t, func() { Facets("Filters", facets, chosen).OnChange(changed) }, 400, 400)
	if !tt.HasText("12") {
		t.Fatalf("counts %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Blue")
	if !chosen.PeekHas("cb") || chosen.PeekLen() != 1 || *changes != 1 {
		t.Errorf("chose %v, changed %d", chosen.PeekKeys(), *changes)
	}
	uitest.Cues(t, before, sound.Toggle)
	chosen.Clear()
	tt.Frame()
	if tt.Checked("Blue") || *changes != 1 {
		t.Errorf("app's clear: shown %v, changed %d", tt.Checked("Blue"), *changes)
	}
	rejects(t, `data: Facets "x" counts must not be negative`, func() { Facets("x", []Facet{{"1", "a", []FacetOption{{"2", "b", -1}}}}, chosen) })
}

func TestResults(t *testing.T) {
	results := []Result{{"g", "Go tour", "Learn go fast"}, {"r", "Rust book", "Ownership"}}
	chosen, query := ui.NewSignal(""), ui.NewSignal("go")
	changes, changed := count()
	tt := uitest.Open(t, func() { Results("Search", query, results, chosen, ResultsOptions{}).OnChange(changed) }, 500, 400)
	uitest.Settles(t, tt, "results")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Rust book")
	if chosen.Peek() != "r" || *changes != 1 {
		t.Errorf("chose %q, changed %d", chosen.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Tap)
	uitest.Rests(t, tt, "choice")
	query.Set("rust")
	tt.Frame()
	uitest.Settles(t, tt, "new query")
	if *changes != 1 {
		t.Errorf("app's query reported: %d", *changes)
	}
	empty := uitest.Open(t, func() { Results("Search", "zz", []Result{}, ui.NewSignal(""), ResultsOptions{}) }, 400, 200)
	if !empty.HasText("No results") {
		t.Errorf("empty %q", empty.Texts())
	}
}

func TestTableFooter(t *testing.T) {
	page, size := ui.NewSignal(0), ui.NewSignal(10)
	total := func() int { return 42 }
	changes, changed := count()
	tt := uitest.Open(t, func() { TableFooter(total, page, size, TableFooterOptions{}).OnChange(changed) }, 600, 300)
	if !tt.HasText("1–10 of 42") {
		t.Fatalf("range %q", tt.Texts())
	}
	before := uitest.Baseline()
	for range 4 {
		uitest.Click(t, tt, "Next page")
	}
	if page.Peek() != 4 || !tt.HasText("41–42 of 42") {
		t.Fatalf("last page: %d, %q", page.Peek(), tt.Texts())
	}
	uitest.Click(t, tt, "Next page")
	if page.Peek() != 4 {
		t.Errorf("Next past the end: %d", page.Peek())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	uitest.Click(t, tt, "25")
	if size.Peek() != 25 || page.Peek() != 0 || *changes != 5 {
		t.Errorf("size: %d, page %d, changed %d", size.Peek(), page.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Tap, sound.Tap, sound.Tap, sound.Tap, sound.Select)
	page.Set(1)
	tt.Frame()
	if !tt.HasText("26–42 of 42") || *changes != 5 {
		t.Errorf("app's page %q, changed %d", tt.Texts(), *changes)
	}
	rejects(t, "data: TableFooter page 5 is not among 5", func() { TableFooter(total, ui.NewSignal(5), ui.NewSignal(10), TableFooterOptions{}) })
	for _, n := range []int{-1, 0} {
		rejects(t, fmt.Sprintf("data: TableFooter size %d is not positive", n), func() {
			TableFooter(total, ui.NewSignal(0), ui.NewSignal(10), TableFooterOptions{Sizes: []int{n, 10}})
		})
	}
}

func TestBulkBar(t *testing.T) {
	n, acted := ui.NewSignal(0), ""
	clears, cleared := count()
	actions := []Action{{"archive", "Archive", "archive"}, {"delete", "Delete", "trash-2"}}
	tt := uitest.Open(t, func() {
		BulkBar(n.Get, actions, func(id string) { acted = id }, BulkBarOptions{OnClear: func() { cleared(); n.Set(0) }})
	}, 600, 300)
	if tt.HasText("Archive") {
		t.Fatal("bar shown with nothing selected")
	}
	n.Set(3)
	tt.Frame()
	if !tt.HasText("3 selected") {
		t.Fatalf("bar %q", tt.Texts())
	}
	uitest.Settles(t, tt, "bar")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Archive")
	uitest.Click(t, tt, "Clear selection")
	if acted != "archive" || *clears != 1 {
		t.Errorf("acted %q, clears %d", acted, *clears)
	}
	uitest.Cues(t, before, sound.Tap, sound.Tap)
	uitest.Settles(t, tt, "bar gone")
	if tt.HasText("Archive") {
		t.Errorf("bar stayed: %q", tt.Texts())
	}
}

func TestRowActions(t *testing.T) {
	acted, open := "", ui.NewSignal(false)
	actions := []Action{{"edit", "Edit", "pencil"}, {"delete", "Delete", "trash-2"}}
	changes, changed := count()
	tt := uitest.Open(t, func() { RowActions("More actions", actions, func(id string) { acted = id }, open).OnChange(changed) }, 500, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "More actions")
	if !open.Peek() || !tt.HasText("Delete") || *changes != 1 {
		t.Fatalf("open %v, %q, changed %d", open.Peek(), tt.Texts(), *changes)
	}
	uitest.Settles(t, tt, "menu")
	uitest.Click(t, tt, "Delete")
	if acted != "delete" || open.Peek() || *changes != 2 {
		t.Errorf("acted %q, open %v, changed %d", acted, open.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Open, sound.Select)
	rejects(t, "data: RowActions actions need labels", func() { RowActions("x", []Action{{"1", "", "copy"}}, func(string) {}, open) })
	rejects(t, "data: RowActions requires non-empty item ID", func() { RowActions("x", []Action{{"", "a", "copy"}}, func(string) {}, open) })
}

func TestRowActionsOpenByCallerIsSilent(t *testing.T) {
	open := ui.NewSignal(true)
	changes, changed := count()
	before := uitest.Baseline()
	tt := uitest.Open(t, func() {
		RowActions("More actions", []Action{{"e", "Edit", "pencil"}}, func(string) {}, open).OnChange(changed)
	}, 500, 400)
	tt.Frame()
	if !tt.HasText("Edit") {
		t.Errorf("shows %q", tt.Texts())
	}
	open.Set(false)
	tt.Frame()
	uitest.Rests(t, tt, "closed")
	if tt.HasText("Edit") || *changes != 0 {
		t.Errorf("shows %q, changed %d", tt.Texts(), *changes)
	}
	uitest.Cues(t, before)
}

func TestNumbersAndListsMustBeSound(t *testing.T) {
	const bad = `data: PropertyGrid "Props" number "n" needs finite Min < Max, Step and value`
	for _, p := range []Property{
		{Name: "n", Value: ui.NewSignal(1.0), Max: 2, Step: math.NaN()},
		{Name: "n", Value: ui.NewSignal(1.0), Max: 2, Step: math.Inf(1)},
		{Name: "n", Value: ui.NewSignal(math.NaN()), Max: 2},
	} {
		rejects(t, bad, func() { PropertyGrid("Props", []Property{p}) })
	}
	rejects(t, `data: FilterBuilder "Filters" needs fields and operators`, func() {
		FilterBuilder("Filters", nil, ops[:1], ruled1(), FilterBuilderOptions{})
	})
	rejects(t, `data: QueryBuilder "Query" needs fields and operators`, func() {
		QueryBuilder("Query", fields[:1], nil, ui.NewSignalFunc(Query{}, nil), QueryBuilderOptions{})
	})
}
