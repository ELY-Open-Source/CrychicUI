package typography

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestLists(t *testing.T) {
	first := []Item{{"a", "First"}, {"b", "Second"}}
	ran := 0
	for _, tc := range []struct {
		name  string
		build func(items *ui.Signal[[]Item]) ui.Element
		// texts shown for the first list and for the next.
		was, now []string
	}{
		{"BulletList", BulletList[*ui.Signal[[]Item]], []string{"•", "First", "•", "Second"}, []string{"•", "Zero", "•", "Primary"}},
		{"NumberedList", NumberedList[*ui.Signal[[]Item]], []string{"1.", "First", "2.", "Second"}, []string{"1.", "Zero", "2.", "Primary"}},
		{"Prose", Prose[*ui.Signal[[]Item]], []string{"First", "Second"}, []string{"Zero", "Primary"}},
		{"DefinitionList", func(items *ui.Signal[[]Item]) ui.Element {
			return DefinitionList(func() []Definition {
				var ds []Definition
				for _, it := range items.Get() {
					ds = append(ds, Definition{it.ID, it.ID + ":", it.Text})
				}
				return ds
			})
		}, []string{"a:", "First", "b:", "Second"}, []string{"z:", "Zero", "a:", "Primary"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			items := ui.NewSignalFunc(first, nil)
			tt := uitest.Open(t, func() { tc.build(items) }, 400, 200)
			uitest.Settles(t, tt, tc.name)
			if got := tt.Texts(); !slices.Equal(got, tc.was) {
				t.Errorf("texts %q, want %q", got, tc.was)
			}
			items.Set([]Item{{"z", "Zero"}, {"a", "Primary"}})
			tt.Frame()
			uitest.Settles(t, tt, tc.name+" change")
			if got := tt.Texts(); !slices.Equal(got, tc.now) {
				t.Errorf("texts %q, want %q", got, tc.now)
			}
			twins := "typography: " + tc.name + " duplicate key x (keys must be unique)"
			uitest.Panics(t, twins, func() { items.Set([]Item{{"x", "A"}, {"x", "B"}}) })
			items.Set(nil)
			tt.Advance(time.Second)
			if got := tt.Texts(); len(got) != 0 {
				t.Errorf("an empty list shows %q", got)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestListsStagger(t *testing.T) {
	tt := uitest.Open(t, func() { BulletList([]Item{{"a", "First"}, {"b", "Second"}, {"c", "Third"}}) }, 300, 200)
	y := func(text string) float32 { return uitest.Find(t, tt, text).Y }
	start := []float32{y("First"), y("Second"), y("Third")}
	ink := func(text string) int { return darkness(tt, uitest.Find(t, tt, text)) }
	tt.Advance(30 * time.Millisecond)
	if y("First") >= start[0] || y("Third") != start[2] {
		t.Error("the rows do not come one after another")
	}
	if ink("First") == 0 || ink("Third") != 0 {
		t.Errorf("ink %d and %d, want the third row unseen", ink("First"), ink("Third"))
	}
	uitest.Settles(t, tt, "BulletList")
	if d := start[2] - y("Third"); d != 4 {
		t.Errorf("rows rise %v, want 4", d)
	}
}

// A new text fades in its row, which stays put.
func TestListKeepsRows(t *testing.T) {
	items := ui.NewSignalFunc([]Item{{"a", "First"}, {"b", "Second"}}, nil)
	tt := uitest.Open(t, func() { BulletList(items) }, 300, 200)
	uitest.Settles(t, tt, "BulletList")
	was := uitest.Find(t, tt, "First").Y
	items.Set([]Item{{"a", "Changed"}, {"b", "Second"}})
	tt.Frame()
	if got := uitest.Find(t, tt, "Changed").Y; got != was {
		t.Errorf("an edited row arrives again: at %v, want %v", got, was)
	}
	uitest.Settles(t, tt, "text change")
}

func TestDiffText(t *testing.T) {
	deleted, inserted := ui.NewSignal("remove me"), ui.NewSignal("add me")
	tt := uitest.Open(t, func() { DiffText(deleted, inserted) }, 300, 200)
	deleted.Set("gone")
	inserted.Set("added")
	tt.Frame()
	uitest.Settles(t, tt, "DiffText")
	if got := tt.Texts(); !slices.Equal(got, []string{"gone", "added"}) {
		t.Errorf("texts %q", got)
	}
}

func TestDiffTextAppearance(t *testing.T) {
	inserted := ui.NewSignal("")
	tt := uitest.Open(t, func() { DiffText("old", inserted) }, 300, 200)
	inserted.Set("new")
	tt.Frame()
	uitest.Settles(t, tt, "new insertion")
	uitest.Find(t, tt, "new")
}

func TestMonogram(t *testing.T) {
	const bad = "typography: Monogram needs a name"
	name := ui.NewSignal("Jane doe")
	tt := uitest.Open(t, func() { Monogram(name) }, 300, 200)
	uitest.Settles(t, tt, "Monogram")
	uitest.Find(t, tt, "JD")
	th := ui.LightTheme()
	fill := func(at string) bool {
		ink := th.Resolve(monogramOf(at).ink)
		return near(tt.Image(), 20, 4, th.Background.Mix(ink, 0.16))
	}
	if !fill("Jane doe") {
		t.Errorf("circle is %v", tt.Image().RGBAAt(20, 4))
	}
	name.Set("émile van Zola")
	tt.Frame()
	if uitest.Find(t, tt, "ÉV"); !fill("émile van Zola") {
		t.Errorf("circle is %v after a new name", tt.Image().RGBAAt(20, 4))
	}
	refuses(t, bad, func() { Monogram(" ") })
	// A name that empties later is runtime data.
	name.Set("")
	tt.Frame()
	if tt.HasText("ÉV") {
		t.Errorf("texts %q without a name", tt.Texts())
	}
}

func TestRuby(t *testing.T) {
	base, note := ui.NewSignal("base"), ui.NewSignal("reading")
	tt := uitest.Open(t, func() { Ruby(base, note) }, 300, 200)
	uitest.Settles(t, tt, "Ruby")
	if uitest.Find(t, tt, "reading").Y >= uitest.Find(t, tt, "base").Y {
		t.Error("annotation is not above the base")
	}
	base.Set("word")
	note.Set("sound")
	tt.Frame()
	if got := tt.Texts(); !slices.Equal(got, []string{"sound", "word"}) {
		t.Errorf("texts %q", got)
	}
}

func TestLoadingDots(t *testing.T) {
	var root ui.Element
	tt := uitest.Open(t, func() { root = LoadingDots("Loading") }, 300, 200)
	label, box := uitest.Find(t, tt, "Loading"), root.LayoutBounds()
	left := label.X + label.W + 2
	w := (box.X + box.W - left + 2) / 3
	lit := func() int {
		best, at := 0, -1
		for i := range 3 {
			if d := darkness(tt, ui.Rect{X: left + float32(i)*w, Y: box.Y, W: w, H: box.H}); d > best {
				best, at = d, i
			}
		}
		return at
	}
	for i, wait := range []time.Duration{250, 284, 284, 284, 284} {
		tt.Advance(wait * time.Millisecond)
		if got := lit(); got != i%3 {
			t.Errorf("step %d lights dot %d, want %d", i, got, i%3)
		}
	}
	if !tt.Animating() && !tt.FrameRequested() {
		t.Error("dots stopped their loop")
	}
}
