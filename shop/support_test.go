package shop

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestReturns(t *testing.T) {
	selected, reason := sig(""), sig("")
	tt := open(t, func() {
		Returns([]Product{testProduct()}, "USD", []string{"Damaged", "Wrong size"}, selected, reason, ReturnsOptions{})
	}, 500, 300)
	clicked(t, tt, "Desk lamp", sound.Select)
	clicked(t, tt, "Damaged", sound.Select)
	holds(t, "selected", selected, "lamp")
	holds(t, "reason", reason, "Damaged")
}

func TestSeller(t *testing.T) {
	followed := sig(false)
	tt := open(t, func() { Seller("芽衣商店", 4.8, followed, SellerOptions{}) }, 500, 180)
	clicked(t, tt, "Follow", sound.Toggle)
	holds(t, "followed", followed, true)
}

func TestQandA(t *testing.T) {
	questions, draft := lists[Question](), sig("")
	tt := open(t, func() { QandA(questions, draft, QandAOptions{}) }, 500, 300)
	uitest.Click(t, tt, "Ask a question")
	tt.Type("Is it dimmable?")
	tt.Frame()
	clicked(t, tt, "Ask", sound.Send)
	holds(t, "draft", draft, "")
	if len(questions.Peek()) != 1 {
		t.Errorf("questions %v", questions.Peek())
	}
}

func TestQandAFocus(t *testing.T) {
	questions, draft := lists[Question](), sig("")
	tt := open(t, func() { QandA(questions, draft, QandAOptions{}) }, 500, 350)
	uitest.Click(t, tt, "Ask a question")
	for _, text := range []string{"First", "Second"} {
		tt.Type(text)
		tt.Key(0, ui.KeyEnter)
	}
	tt.Frame()
	if q := questions.Peek(); len(q) != 2 || q[1].Text != "Second" {
		t.Errorf("questions %v", q)
	}
	tt.Type("Third")
	tt.Frame()
	uitest.Click(t, tt, "Ask")
	tt.Frame()
	if !tt.Focused("Ask a question") {
		t.Error("Ask did not hand its focus to the field")
	}
}

func TestSizeGuide(t *testing.T) {
	shown := sig(false)
	tt := open(t, func() { SizeGuide([]SizeRow{{"m", "M", "96 cm", "80 cm"}}, shown, SizeGuideOptions{}) }, 500, 300)
	clicked(t, tt, "Size guide", sound.Open)
	holds(t, "open", shown, true)
	shows(t, tt, "96 cm")
}

func TestSizeGuidePopover(t *testing.T) {
	shown := sig(false)
	rows := []SizeRow{{"s", "S", "96 cm", "80 cm"}, {"x", "XXXL", "120 cm", "100 cm"}}
	tt := open(t, func() {
		SizeGuide(rows, shown, SizeGuideOptions{})
		ui.Text("after")
	}, 500, 400)
	before := uitest.Find(t, tt, "after")
	uitest.Click(t, tt, "Size guide")
	tt.Advance(time.Second)
	if after := uitest.Find(t, tt, "after"); after.Y != before.Y {
		t.Errorf("popover moved content: before %v after %v", before.Y, after.Y)
	}
	for head, cell := range map[string]string{"Chest": "120 cm", "Waist": "100 cm"} {
		if h, c := uitest.Find(t, tt, head), uitest.Find(t, tt, cell); h.X != c.X {
			t.Errorf("%s at %v, its cells at %v", head, h.X, c.X)
		}
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	holds(t, "open after Escape", shown, false)
}

// TestPopoversReportOnce closes a popover in every way.
func TestPopoversReportOnce(t *testing.T) {
	for name, view := range map[string]func(shown *ui.Signal[bool]) ui.Element{
		"Cart": func(shown *ui.Signal[bool]) ui.Element {
			return MiniCart([]CartItem{{testProduct(), 1}}, "USD", shown, MiniCartOptions{})
		},
		"Size guide": func(shown *ui.Signal[bool]) ui.Element {
			return SizeGuide([]SizeRow{{"m", "M", "96 cm", "80 cm"}}, shown, SizeGuideOptions{})
		},
	} {
		shown, changed := sig(false), 0
		tt := open(t, func() { view(shown).OnChange(func() { changed++ }) }, 500, 400)
		step := func(what string, act func(), on bool, want int, cues ...sound.Cue) {
			t.Helper()
			before := uitest.Baseline()
			act()
			tt.Advance(time.Second)
			uitest.Cues(t, before, cues...)
			holds(t, name+" "+what, shown, on)
			if changed != want {
				t.Errorf("%s %s: %d changes, want %d", name, what, changed, want)
			}
		}
		at := middleOf(uitest.Find(t, tt, name))
		step("opened", func() { tt.ClickAt(at) }, true, 1, sound.Open)
		step("clicked shut", func() { tt.ClickAt(at) }, false, 2, sound.Close)
		step("opened again", func() { tt.ClickAt(at) }, true, 3, sound.Open)
		step("escaped", func() { tt.Key(0, ui.KeyEscape) }, false, 4, sound.Close)
		step("set open", func() { shown.Set(true) }, true, 4)
		step("set shut", func() { shown.Set(false) }, false, 4)
	}
}

func testGroups() []SpecGroup {
	return []SpecGroup{{ID: "d", Name: "Dimensions", Rows: []SpecRow{{"h", "Height", "40 cm"}}}}
}

func TestSpecs(t *testing.T) {
	shows(t, open(t, func() { Specs(testGroups()) }, 500, 180), "Dimensions", "40 cm")
}

func TestSpecsMotion(t *testing.T) {
	tt := uitest.Open(t, uitest.Padded(func() { Specs(testGroups()) }), 500, 180)
	uitest.Settles(t, tt, "specs arrival")
}

// fridayHours is a week open on Friday alone.
func fridayHours(from, to string) []DayHours {
	return []DayHours{{Day: "Sun"}, {Day: "Mon"}, {Day: "Tue"}, {Day: "Wed"}, {Day: "Thu"}, {"Fri", from, to}, {Day: "Sat"}}
}

func TestStoreHours(t *testing.T) {
	now := time.Date(2026, 10, 23, 12, 0, 0, 0, time.UTC)
	tt := open(t, func() { StoreHours(always(now), fridayHours("09:00", "17:00"), StoreHoursOptions{}) }, 500, 350)
	shows(t, tt, "Open now", "09:00–17:00")
}

func TestStoreHoursOvernight(t *testing.T) {
	for _, now := range []time.Time{
		time.Date(2026, 10, 23, 23, 0, 0, 0, time.UTC),
		time.Date(2026, 10, 24, 1, 0, 0, 0, time.UTC),
	} {
		tt := uitest.Open(t, uitest.Padded(func() {
			StoreHours(always(now), fridayHours("22:00", "02:00"), StoreHoursOptions{})
		}), 500, 350)
		shows(t, tt, "Open now")
		uitest.Settles(t, tt, "store hours arrival")
	}
}

func TestThankYou(t *testing.T) {
	before := uitest.Baseline()
	tt := open(t, func() { ThankYou("1042", ThankYouOptions{}) }, 500, 300)
	uitest.Cues(t, before, sound.Success)
	shows(t, tt, "Order 1042")
}
