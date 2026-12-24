package data

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// swipe drags by dx in frame steps, then releases.
func swipe(tt *ui.Tester, from ui.Point, dx float32) {
	tt.Press(from, 0)
	for i := 1; i <= 8; i++ {
		tt.MoveTo(ui.Point{X: from.X + dx*float32(i)/8, Y: from.Y})
		tt.Advance(16 * time.Millisecond)
	}
	tt.Release(ui.Point{X: from.X + dx, Y: from.Y})
	tt.Frame()
}

func TestVirtualList(t *testing.T) {
	var rows []int
	for i := range 10000 {
		rows = append(rows, i)
	}
	key := func(i int) int { return i }
	row := func(i int) { ui.Text(fmt.Sprint("Row ", i)) }
	chosen := ui.NewSignal(-1)
	changes, changed := count()
	tt := uitest.Open(t, func() { VirtualList("Rows", rows, key, chosen, row, VirtualListOptions{}).OnChange(changed) }, 400, 400)
	if !tt.HasText("Row 0") || tt.HasText("Row 9999") || !moving(tt) {
		t.Fatalf("not a virtual list fading in: %d texts", len(tt.Texts()))
	}
	uitest.Settles(t, tt, "list")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Row 2")
	if chosen.Peek() != 2 || *changes != 1 {
		t.Errorf("click: chosen %d, changed %d", chosen.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Rests(t, tt, "choice")
	tt.Scroll(ui.Point{X: 200, Y: 100}, 0, 4000)
	tt.Frame()
	if !tinted(tt, ui.Rect{Y: 40, W: 300, H: 100}, s.Palette.Text) {
		t.Error("rows scrolled in arrive again")
	}
	chosen.Set(5)
	tt.Frame()
	if *changes != 1 {
		t.Errorf("app's choice reported: %d", *changes)
	}
	rejects(t, "data: Height must be finite and not negative", func() {
		VirtualList("x", []int{1}, key, nil, row, VirtualListOptions{Height: -1})
	})
}

func TestGroupedList(t *testing.T) {
	groups := []Group{{"fruit", "Fruit", []Item{{"apple", "Apple"}, {"pear", "Pear"}}}, {"greens", "Greens", []Item{{"kale", "Kale"}}}}
	chosen := ui.NewSignal("")
	changes, changed := count()
	tt := uitest.Open(t, func() { GroupedList("Food", groups, chosen, GroupedListOptions{}).OnChange(changed) }, 400, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Kale")
	if chosen.Peek() != "kale" || *changes != 1 {
		t.Errorf("chose %q, changed %d", chosen.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select)
	chosen.Set("apple")
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleListItem, "Apple"); !ok || !row.Selected || *changes != 1 {
		t.Errorf("app's choice: %+v, changed %d", row, *changes)
	}
	rejects(t, `data: GroupedList "x" choice plum is not an item`, func() {
		GroupedList("x", groups, ui.NewSignal("plum"), GroupedListOptions{})
	})
}

func texted(items ...string) *ui.Signal[[]string] {
	return ui.NewSignalFunc(items, slices.Equal[[]string])
}

func TestReorderList(t *testing.T) {
	items := texted("a", "b", "c")
	changes, changed := count()
	tt := uitest.Open(t, func() { ReorderList("Steps", items, ReorderListOptions{}).OnChange(changed) }, 400, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "b")
	tt.Key(ui.Alt, ui.KeyUp)
	if !slices.Equal(items.Peek(), []string{"b", "a", "c"}) {
		t.Fatalf("Alt+Up: %v", items.Peek())
	}
	tt.Key(ui.Alt, ui.KeyDown)
	tt.Key(ui.Alt, ui.KeyDown)
	if !slices.Equal(items.Peek(), []string{"a", "c", "b"}) || *changes != 3 {
		t.Errorf("Alt+Down twice: %v, changed %d", items.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Drop, sound.Drop, sound.Drop)
	items.Set([]string{"z", "a"})
	tt.Frame()
	if !tt.HasText("z") || *changes != 3 {
		t.Errorf("app's items %q, changed %d", tt.Texts(), *changes)
	}
}

func TestReorderListRowsSlide(t *testing.T) {
	items := texted("a", "b", "c", "d")
	tt := uitest.Open(t, func() { ReorderList("Steps", items, ReorderListOptions{}) }, 400, 400)
	at := func(s string) float32 { t.Helper(); return uitest.Find(t, tt, s).Y }
	uitest.Rests(t, tt, "list")
	old, slot := at("d"), at("c")
	uitest.Click(t, tt, "d")
	tt.Key(ui.Alt, ui.KeyUp)
	if y := at("d"); y < old-6 {
		t.Fatalf("d jumped to %v on the first frame, was %v", y, old)
	}
	tt.Advance(60 * time.Millisecond)
	if mid := at("d"); !moving(tt) || mid <= slot+1 || mid > old+1 {
		t.Errorf("mid-slide d at %v, want between %v and %v", mid, slot, old)
	}
	uitest.Settles(t, tt, "slide")
	if y := at("d"); y != slot {
		t.Errorf("d rests at %v, want %v", y, slot)
	}
	tt.Key(ui.Alt, ui.KeyUp)
	tt.Advance(60 * time.Millisecond)
	before := at("d")
	tt.Key(ui.Alt, ui.KeyUp)
	if y := at("d"); y < before-6 || y > before+6 {
		t.Errorf("interrupted slide jumped from %v to %v", before, y)
	}
	uitest.Settles(t, tt, "second slide")
}

func TestReorderListReduceMotion(t *testing.T) {
	items := texted("a", "b", "c", "d")
	tt := uitest.Open(t, func() { ReorderList("Steps", items, ReorderListOptions{}) }, 400, 400)
	tt.SetReduceMotion(true)
	uitest.Rests(t, tt, "list")
	slot := uitest.Find(t, tt, "b").Y
	uitest.Click(t, tt, "a")
	uitest.Rests(t, tt, "choice")
	tt.Key(ui.Alt, ui.KeyDown)
	if y := uitest.Find(t, tt, "a").Y; y != slot {
		t.Errorf("reduced motion: a at %v, want %v", y, slot)
	}
}

func TestSwipeList(t *testing.T) {
	items, archived := texted("Mail", "News", "Bills"), texted()
	changes, changed := count()
	tt := uitest.Open(t, func() { SwipeList("Inbox", items, archived).OnChange(changed) }, 400, 400)
	uitest.Rests(t, tt, "list")
	before := uitest.Baseline()
	swipe(tt, middle(uitest.Find(t, tt, "News")), -300)
	// The row slides off first, then the list closes up.
	tt.Advance(time.Second)
	uitest.Rests(t, tt, "deleted")
	if !slices.Equal(items.Peek(), []string{"Mail", "Bills"}) || len(archived.Peek()) != 0 {
		t.Fatalf("swipe left: items %v, archived %v", items.Peek(), archived.Peek())
	}
	swipe(tt, middle(uitest.Find(t, tt, "Bills")), 300)
	tt.Advance(time.Second)
	uitest.Rests(t, tt, "archived")
	if !slices.Equal(items.Peek(), []string{"Mail"}) || !slices.Equal(archived.Peek(), []string{"Bills"}) {
		t.Fatalf("swipe right: items %v, archived %v", items.Peek(), archived.Peek())
	}
	from := middle(uitest.Find(t, tt, "Mail"))
	to := ui.Point{X: from.X + 60, Y: from.Y}
	// Held still before release: no throw.
	tt.Press(from, 0)
	tt.MoveTo(to)
	tt.Advance(300 * time.Millisecond)
	tt.Release(to)
	uitest.Settles(t, tt, "short swipe")
	if len(items.Peek()) != 1 {
		t.Fatalf("a short swipe removed the row")
	}
	tt.Key(0, ui.KeyTab)
	if err := tt.Focus("Mail"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDelete)
	if len(items.Peek()) != 0 || *changes != 3 {
		t.Errorf("Delete key: %v, changed %d", items.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Delete, sound.Swipe, sound.Delete)
}

func TestCardList(t *testing.T) {
	cards := []Card{{"free", "Free", "For one", "user"}, {"team", "Team", "For five", "users"}}
	chosen := ui.NewSignal("")
	changes, changed := count()
	tt := uitest.Open(t, func() { CardList("Plans", cards, chosen).OnChange(changed) }, 400, 400)
	uitest.Settles(t, tt, "cards")
	tt.MoveTo(middle(uitest.Find(t, tt, "Team")))
	tt.Frame()
	if !moving(tt) {
		t.Error("no lift on hover")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Team")
	if chosen.Peek() != "team" || *changes != 1 {
		t.Errorf("chose %q, changed %d", chosen.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Tap)
	chosen.Set("free")
	tt.Frame()
	if !tt.Checked("Free") || *changes != 1 {
		t.Errorf("app's choice: shown %v, changed %d", tt.Checked("Free"), *changes)
	}
	pick := ui.NewSignal("")
	later(t, `data: CardList "x" needs cards and a choice or -1`, func() { CardList("x", cards, pick) }, func() { pick.Set("none") })
}

func TestGridList(t *testing.T) {
	tiles := []Tile{{"p", "Photos", "image"}, {"m", "Music", "music"}, {"d", "Docs", "file-text"}}
	chosen := ui.NewSignal("")
	changes, changed := count()
	tt := uitest.Open(t, func() { GridList("Apps", tiles, chosen, GridListOptions{}).OnChange(changed) }, 500, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Music")
	if chosen.Peek() != "m" || *changes != 1 {
		t.Errorf("chose %q, changed %d", chosen.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Rests(t, tt, "choice")
	chosen.Set("d")
	tt.Frame()
	uitest.Settles(t, tt, "app's choice")
	if *changes != 1 {
		t.Errorf("app's choice reported: %d", *changes)
	}
}

func TestColumnPicker(t *testing.T) {
	order, hidden := texted("Name", "Size", "Date"), ui.NewSet[string]()
	changes, changed := count()
	tt := uitest.Open(t, func() { ColumnPicker("Columns", order, hidden).OnChange(changed) }, 400, 400)
	before := uitest.Baseline()
	box := func() ui.AccessInfo {
		t.Helper()
		b, ok := tt.AccessByRole(ui.RoleCheckBox, "Size")
		if !ok {
			t.Fatal("no Size checkbox")
		}
		return b
	}
	tt.ClickAt(middle(box().Bounds))
	if !hidden.PeekHas("Size") {
		t.Fatalf("Size not hidden")
	}
	pickBeside(t, tt, "Date")
	tt.Key(ui.Alt, ui.KeyUp)
	if !slices.Equal(order.Peek(), []string{"Name", "Date", "Size"}) || *changes != 2 {
		t.Errorf("Alt+Up: %v, changed %d", order.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Drop)
	hidden.Clear()
	tt.Frame()
	if !box().Checked || *changes != 2 {
		t.Errorf("app's show: %v, changed %d", box().Checked, *changes)
	}
}

// pickBeside clicks a row right of its text.
func pickBeside(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	row, ok := tt.AccessByRole(ui.RoleListItem, text)
	if !ok {
		t.Fatalf("no row %q", text)
	}
	tt.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W - 12, Y: middle(row.Bounds).Y})
}

func TestColumnPickerRowsSlide(t *testing.T) {
	order := texted("Name", "Age", "Role")
	tt := uitest.Open(t, func() { ColumnPicker("Columns", order, ui.NewSet[string]()) }, 400, 400)
	uitest.Rests(t, tt, "list")
	at := func(name string) float32 {
		t.Helper()
		row, ok := tt.AccessByRole(ui.RoleListItem, name)
		if !ok {
			t.Fatalf("no row %q", name)
		}
		return row.Bounds.Y
	}
	old, slot := at("Role"), at("Age")
	pickBeside(t, tt, "Role")
	tt.Key(ui.Alt, ui.KeyUp)
	tt.Advance(60 * time.Millisecond)
	mid := uitest.Find(t, tt, "Role").Y
	if !slices.Equal(order.Peek(), []string{"Name", "Role", "Age"}) || mid <= slot+1 || mid > old+12 {
		t.Errorf("order %v, Role at %v, want between %v and %v", order.Peek(), mid, slot, old)
	}
	uitest.Settles(t, tt, "slide")
}
