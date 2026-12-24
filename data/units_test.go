package data

import (
	"slices"
	"testing"
)

func TestMove(t *testing.T) {
	items := []string{"a", "b", "c", "d"}
	for _, tc := range []struct {
		rows []int
		to   int
		want []string
	}{
		{[]int{1}, 0, []string{"b", "a", "c", "d"}},
		{[]int{0}, 4, []string{"b", "c", "d", "a"}},
		{[]int{0, 2}, 4, []string{"b", "d", "a", "c"}},
		{[]int{3}, 1, []string{"a", "d", "b", "c"}},
	} {
		if got := move(items, tc.rows, tc.to); !slices.Equal(got, tc.want) {
			t.Errorf("move %v to %d: %v, want %v", tc.rows, tc.to, got, tc.want)
		}
	}
}

func TestLetters(t *testing.T) {
	for i, want := range map[int]string{0: "A", 25: "Z", 26: "AA", 27: "AB", 701: "ZZ", 702: "AAA"} {
		if got := letters(i); got != want {
			t.Errorf("letters(%d) = %q, want %q", i, got, want)
		}
	}
}

func TestMarked(t *testing.T) {
	var hits []string
	for _, r := range marked("Go is not GOLANG", "go") {
		if r.hit {
			hits = append(hits, r.text)
		}
	}
	if !slices.Equal(hits, []string{"Go", "GO"}) {
		t.Errorf("hits %q", hits)
	}
	if len(marked("İstanbul straße", "STRASSE")) == 0 {
		t.Error("no spans for unicode text")
	}
}
