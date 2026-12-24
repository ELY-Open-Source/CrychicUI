package input

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestFilterSearch(t *testing.T) {
	query, selected := text(""), list()
	tt, heard := show(t, 400, 240, func() ui.Element {
		return FilterSearch(query, []string{"UI", "Docs"}, selected, FilterSearchOptions{})
	})
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("motion")
	if query.Peek() != "motion" || *heard != 1 {
		t.Fatalf("query %q, heard %d", query.Peek(), *heard)
	}
	uitest.Click(t, tt, "UI")
	if !slices.Equal(selected.Peek(), []string{"UI"}) || *heard != 2 || !tt.Checked("UI") {
		t.Errorf("selected %q, heard %d", selected.Peek(), *heard)
	}
	uitest.Click(t, tt, "UI")
	if len(selected.Peek()) != 0 || *heard != 3 || tt.Checked("UI") {
		t.Errorf("selected %q, heard %d", selected.Peek(), *heard)
	}
	uitest.Cues(t, before, sound.Tick, sound.Toggle, sound.Toggle)
	selected.Set([]string{"Docs"})
	tt.Frame()
	if !tt.Checked("Docs") || *heard != 3 {
		t.Error("outside selection does not show")
	}
}

func TestSearchHistory(t *testing.T) {
	query, history := text(""), list()
	tt, heard := show(t, 400, 300, func() ui.Element { return SearchHistory(query, history, SearchHistoryOptions{}) })
	uitest.Find(t, tt, "No recent searches")
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("first")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(history.Peek(), []string{"first"}) || *heard != 2 {
		t.Fatalf("history %q, heard %d", history.Peek(), *heard)
	}
	query.Set("")
	tt.Frame()
	uitest.Click(t, tt, "Use first")
	if query.Peek() != "first" || *heard != 3 {
		t.Errorf("query %q, heard %d", query.Peek(), *heard)
	}
	history.Set([]string{"second", "first"})
	tt.Frame()
	if err := tt.Focus("Search"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(history.Peek(), []string{"first", "second"}) {
		t.Errorf("a repeated search: history %q", history.Peek())
	}
	uitest.Click(t, tt, "Remove first")
	uitest.Click(t, tt, "Remove second")
	if len(history.Peek()) != 0 || *heard != 6 {
		t.Errorf("history %q, heard %d", history.Peek(), *heard)
	}
	uitest.Find(t, tt, "No recent searches")
	uitest.Cues(t, before, sound.Tick, sound.Pop, sound.Select, sound.Pop, sound.Delete, sound.Delete)
}

func TestDebouncedSearch(t *testing.T) {
	query, reported := text(""), text("")
	tt, heard := show(t, 400, 200, func() ui.Element {
		return DebouncedSearch("Search", query, reported, DebouncedSearchOptions{Delay: 300 * time.Millisecond})
	})
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("que")
	tt.Advance(200 * time.Millisecond)
	tt.Type("ry")
	tt.Advance(200 * time.Millisecond)
	if reported.Peek() != "" || !tt.HasText("Searching") {
		t.Fatal("reported before the pause")
	}
	tt.Advance(100 * time.Millisecond)
	if reported.Peek() != "query" || *heard != 3 || tt.HasText("Searching") {
		t.Errorf("reported %q, heard %d, texts %q", reported.Peek(), *heard, tt.Texts())
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
}

func TestVerifyField(t *testing.T) {
	code := text("")
	tt, _ := show(t, 400, 240, func() ui.Element { return VerifyField("Code", code, VerifyFieldOptions{}) })
	before := uitest.Baseline()
	uitest.Click(t, tt, "Send code")
	if !tt.HasText("Resend in") {
		t.Fatal("send did not count down")
	}
	uitest.Cues(t, before, sound.Send)
	tt.Advance(3 * time.Second)
	if !tt.HasText("Send code") {
		t.Error("resend did not re-enable")
	}
	uitest.Click(t, tt, "Code")
	tt.Type("1234")
	if code.Peek() != "1234" {
		t.Errorf("code %q", code.Peek())
	}
}

func TestVerifyFieldKeepsTheFocus(t *testing.T) {
	code := text("")
	tt, _ := show(t, 400, 240, func() ui.Element { return VerifyField("Code", code, VerifyFieldOptions{}) })
	if err := tt.Focus("Send code"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Resend in 3s") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Type("12")
	if code.Peek() != "12" {
		t.Errorf("code %q: the focus went with the button", code.Peek())
	}
}

func TestSignaturePad(t *testing.T) {
	tt, heard := show(t, 400, 300, func() ui.Element { return SignaturePad(SignaturePadOptions{}) })
	before, blank := uitest.Baseline(), tt.Image()
	tt.Press(ui.Point{X: 20, Y: 20}, 0)
	tt.MoveTo(ui.Point{X: 80, Y: 60})
	if !rectChanged(blank, tt.Image(), 15, 15, 85, 65) {
		t.Error("the stroke does not show while drawn")
	}
	tt.Release(ui.Point{X: 80, Y: 60})
	if *heard != 1 {
		t.Fatalf("heard %d", *heard)
	}
	uitest.Settles(t, tt, "SignaturePad stroke")
	uitest.Click(t, tt, "Clear signature")
	tt.MoveTo(ui.Point{X: 390, Y: 290})
	uitest.Rests(t, tt, "SignaturePad cleared")
	if *heard != 2 || rectChanged(blank, tt.Image(), 0, 0, 320, 190) {
		t.Errorf("heard %d, or ink stays", *heard)
	}
	uitest.Cues(t, before, sound.Tick, sound.Close)
}
