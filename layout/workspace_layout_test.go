package layout

import (
	"encoding/json"
	"testing"
)

// written is a layout as it is saved.
func written(t *testing.T, l WorkspaceLayout) string {
	t.Helper()
	b, err := json.Marshal(l)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestWorkspaceLayoutEdits(t *testing.T) {
	two := WorkspaceLayout{First: &WorkspaceLayout{Panels: []string{"a", "b", "c"}, Active: "b"}, Second: leaf("d")}
	saved := written(t, two)
	const d = `"Second":{"panels":["d"]}}`
	for _, tc := range []struct {
		name string
		got  WorkspaceLayout
		want string
	}{
		{"activate", two.Activate("c"), `{"First":{"panels":["a","b","c"],"active":"c"},` + d},
		{"activate unknown", two.Activate("x"), saved},
		{"close shown", two.Close("b"), `{"First":{"panels":["a","c"],"active":"c"},` + d},
		{"close other", two.Close("a"), `{"First":{"panels":["b","c"],"active":"b"},` + d},
		{"close a group", two.Close("d"), `{"panels":["a","b","c"],"active":"b"}`},
		{"close all", leaf("a").Close("a"), `{}`},
		{"close unknown", two.Close("x"), saved},
		{"move later", two.Move("a", "c", 3), `{"First":{"panels":["b","c","a"],"active":"a"},` + d},
		{"move earlier", two.Move("c", "c", 0), `{"First":{"panels":["c","a","b"],"active":"c"},` + d},
		{"move past the end", two.Move("a", "d", 9), `{"First":{"panels":["b","c"],"active":"b"},"Second":{"panels":["d","a"],"active":"a"}}`},
		{"move the last out", two.Move("d", "a", -1), `{"panels":["d","a","b","c"],"active":"d"}`},
		{"move reopens", two.Move("e", "d", 0), `{"First":{"panels":["a","b","c"],"active":"b"},"Second":{"panels":["e","d"],"active":"e"}}`},
		{"move beside unknown", two.Move("a", "x", 0), saved},
		{"split", two.Split("b", true), `{"First":{"vertical":true,"percent":50,"First":{"panels":["a","c"],"active":"c"},` +
			`"Second":{"panels":["b"],"active":"b"}},` + d},
		{"split a lone panel", two.Split("d", false), saved},
		{"split unknown", two.Split("x", false), saved},
	} {
		if got := written(t, tc.got); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.want)
		}
	}
	if written(t, two) != saved {
		t.Errorf("an edit changed its receiver: %s", written(t, two))
	}
}

func TestWorkspaceLayoutEqual(t *testing.T) {
	base := three()
	for name, change := range map[string]func(*WorkspaceLayout){
		"axis":    func(l *WorkspaceLayout) { l.Vertical = true },
		"percent": func(l *WorkspaceLayout) { l.Percent = 41 },
		"panels":  func(l *WorkspaceLayout) { l.First.Panels = []string{"search", "files"} },
		"active":  func(l *WorkspaceLayout) { l.Second.Second.Active = "terminal" },
		"depth":   func(l *WorkspaceLayout) { l.Second = leaf("editor") },
	} {
		other := three()
		change(&other)
		if base.Equal(other) || other.Equal(base) {
			t.Errorf("%s: told equal", name)
		}
	}
	var back WorkspaceLayout
	if err := json.Unmarshal([]byte(written(t, base)), &back); err != nil {
		t.Fatal(err)
	}
	if !base.Equal(back) || !(WorkspaceLayout{Panels: []string{}}).Equal(WorkspaceLayout{}) {
		t.Errorf("round trip %+v", back)
	}
}
