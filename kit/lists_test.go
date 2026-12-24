package kit

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

type (
	listFunc   = func() []string
	listSignal = *ui.Signal[[]string]
	listMemo   = *ui.Memo[[]string]
	listAsync  = *ui.Async[[]string]
)

func TestIsNil(t *testing.T) {
	for _, v := range []any{listFunc(nil), listSignal(nil), listMemo(nil), listAsync(nil)} {
		if !IsNil(v) {
			t.Errorf("%T: nil not found", v)
		}
	}
	for _, v := range []any{nil, "", []string(nil), func() string { return "" }, ui.NewSignal("")} {
		if IsNil(v) {
			t.Errorf("%T %v: taken for nil", v, v)
		}
	}
}

func TestListReadsEveryForm(t *testing.T) {
	names := ui.NewSignalFunc([]string{"Ana"}, slices.Equal)
	var fixed, fetched func() []string
	var from *ui.AsyncSource[[]string]
	follows := map[string]func() []string{}
	tt := uitest.Open(t, func() {
		reply, source := ui.NewAsyncSource[[]string]()
		fixed, fetched, from = List[string]([]string{"Ana"}), List[string](reply), source
		follows["func"], follows["signal"] = List[string](names.Get), List[string](names)
		follows["memo"] = List[string](ui.NewMemoFunc(names.Get, slices.Equal))
	}, 200, 100)
	for _, want := range []string{"Ana", "Kai"} {
		names.Set([]string{want})
		from.Resolve([]string{want})
		tt.Frame()
		for form, read := range follows {
			if got := ui.Untrack(read); !slices.Equal(got, []string{want}) {
				t.Errorf("%s: read %q, want %s", form, got, want)
			}
		}
		if got := ui.Untrack(fetched); !slices.Equal(got, []string{want}) {
			t.Errorf("async: read %q, want %s", got, want)
		}
		if got := fixed(); !slices.Equal(got, []string{"Ana"}) {
			t.Errorf("slice: read %q", got)
		}
	}
}

func TestListOfNil(t *testing.T) {
	for form, read := range map[string]func() []string{"func": List[string](listFunc(nil)), "signal": List[string](listSignal(nil)),
		"memo": List[string](listMemo(nil)), "async": List[string](listAsync(nil))} {
		if read != nil {
			t.Errorf("a nil %s has a reader", form)
		}
	}
	if read := List[string]([]string(nil)); read == nil || len(read()) != 0 {
		t.Error("a nil slice is no empty list")
	}
}

func TestUniqueFindsALaterTwin(t *testing.T) {
	names := ui.NewSignalFunc([]string{"Ana", "Kai"}, slices.Equal)
	key := func(name string) string { return name }
	uitest.Open(t, func() {
		ui.For(func() []string {
			Unique(names.Get(), key, `chat: MessageList "Team"`)
			return names.Get()
		}, key, func(name string) { ui.Text(name) })
	}, 200, 100)
	uitest.Panics(t, `chat: MessageList "Team" duplicate key Ana (keys must be unique)`, func() {
		names.Set([]string{"Ana", "Kai", "Ana"})
	})
}

func TestUniqueTellsKeysApart(t *testing.T) {
	type spot struct{ at any }
	same := func(k any) any { return k }
	Unique([]any{}, same, "data: List")
	Unique([]any{1, "1", int64(1), nil, 1.5, spot{1}, spot{"1"}, spot{nil}, [1]any{1}, [1]any{nil}}, same, "data: List")
	for want, twins := range map[string][]any{
		"data: List duplicate key 1 (keys must be unique)":     {1, 2, 1},
		"data: List duplicate key <nil> (keys must be unique)": {nil, nil},
		"data: List duplicate key {1} (keys must be unique)":   {spot{1}, spot{1}},
	} {
		uitest.Panics(t, want, func() { Unique(twins, same, "data: List") })
	}
}

func TestUniqueNeedsAKey(t *testing.T) {
	for _, items := range [][]string{nil, {}, {"Ana"}} {
		uitest.Panics(t, `data: List "Team" requires non-nil key`, func() {
			Unique(items, (func(string) string)(nil), `data: List "Team"`)
		})
	}
}

func TestUniqueRejectsAKeyUnequalToItself(t *testing.T) {
	type spot struct {
		name string
		at   float64
	}
	nan := math.NaN()
	uitest.Panics(t, "data: List invalid key NaN (key must equal itself)", func() {
		Unique([]float64{1, nan}, func(v float64) float64 { return v }, "data: List")
	})
	uitest.Panics(t, "data: List invalid key {Ana NaN} (key must equal itself)", func() {
		Unique([]spot{{"Ana", nan}}, func(v spot) spot { return v }, "data: List")
	})
	for want, k := range map[string]any{"NaN": nan, "{Kai NaN}": spot{"Kai", nan}, "[NaN 1]": [2]float64{nan, 1}} {
		uitest.Panics(t, "data: List invalid key "+want+" (key must equal itself)", func() {
			Unique([]any{k}, func(v any) any { return v }, "data: List")
		})
	}
}

func TestUniqueRejectsKeysGoCannotCompare(t *testing.T) {
	type spot struct{ at any }
	refuses[any](t, 1, []int{1})
	refuses[any](t, 1, func() {})
	refuses[any](t, 1, map[string]int{"a": 1})
	refuses[any](t, 1, spot{[]int{1}})
	refuses(t, spot{1}, spot{[]int{1}})
	refuses(t, [2]any{1, 2}, [2]any{1, []int{2}})
}

// refuses gives bad at first and later, in each form.
func refuses[K comparable](t *testing.T, good, bad K) {
	t.Helper()
	want := fmt.Sprintf("data: List invalid key %v (key must equal itself)", bad)
	same := func(k K) K { return k }
	show := func(read func() []K) {
		uitest.Open(t, func() {
			ui.For(func() []K {
				list := read()
				Unique(list, same, "data: List")
				return list
			}, same, func(K) { ui.Text("row") })
		}, 200, 100)
	}
	uitest.Panics(t, want, func() { show(List[K]([]K{good, bad})) })
	for _, form := range []func(*ui.Signal[[]K]) func() []K{
		func(items *ui.Signal[[]K]) func() []K { return List[K](items.Get) },
		func(items *ui.Signal[[]K]) func() []K { return List[K](items) },
	} {
		uitest.Panics(t, want, func() { show(form(ui.NewSignalFunc([]K{good, bad}, nil))) })
		items := ui.NewSignalFunc([]K{good}, nil)
		show(form(items))
		uitest.Panics(t, want, func() { items.Set([]K{good, bad}) })
	}
}
