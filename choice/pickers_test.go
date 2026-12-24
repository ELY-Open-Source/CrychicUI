package choice

import (
	"image"
	"image/color"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestYesNo(t *testing.T) {
	v := ui.NewSignal(-1)
	changes, changed := count()
	tt := uitest.Open(t, func() { YesNo("Attending", v, YesNoOptions{No: "Nope"}).OnChange(changed) }, 240, 80)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Nope")
	if v.Peek() != 0 {
		t.Fatalf("value %d", v.Peek())
	}
	uitest.Click(t, tt, "Yes")
	if v.Peek() != 1 || *changes != 2 {
		t.Fatalf("value %d changes %d", v.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select, sound.Select)
	uitest.Settles(t, tt, "YesNo tint")
	const bad = "choice: YesNo needs a label and a value from -1 to 1"
	rejects(t, bad, func() { YesNo("x", nil, YesNoOptions{}) })
	later(t, bad, func() { YesNo("x", v, YesNoOptions{}) }, func() { v.Set(2) })
}

func TestImageAndColorChoice(t *testing.T) {
	img := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4)))
	pic, col, th := ui.NewSignal("dunes"), ui.NewSignal("paper"), ui.LightTheme()
	changes, changed := count()
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			ImageChoice("Cover", []ImageItem{{"dunes", "Dunes", img}, {"sea", "Sea", img}}, pic).OnChange(changed)
			ColorChoice("Color", []Swatch{{"paper", "Paper", th.Background}, {"red", "Red", th.Danger}}, col).OnChange(changed)
		})
	}, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Sea")
	uitest.Click(t, tt, "Red")
	if pic.Peek() != "sea" || col.Peek() != "red" || *changes != 2 {
		t.Fatalf("pic %q col %q changes %d", pic.Peek(), col.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select, sound.Select)
	uitest.Settles(t, tt, "rings")
	red := uitest.Find(t, tt, "Red")
	shot := tt.Image()
	if p := shot.RGBAAt(int(red.X+red.W/2), int(red.Y+red.H/2)); !nearColor(p, th.Danger) {
		t.Errorf("swatch center %v, want %v", p, th.Danger)
	}
	if p := shot.RGBAAt(int(red.X+red.W/2), int(red.Y)+1); !nearColor(p, th.Accent) {
		t.Errorf("ring %v, want accent %v", p, th.Accent)
	}
	rejects(t, "choice: ImageChoice items need images", func() { ImageChoice("x", []ImageItem{{"a", "A", nil}}, ui.NewSignal("a")) })
	rejects(t, "choice: ImageChoice needs a label and a valid selection", func() { ImageChoice("x", []ImageItem{{"a", "A", img}}, ui.NewSignal("b")) })
	rejects(t, "choice: ColorChoice needs a label and a valid selection", func() { ColorChoice("x", []Swatch{{"a", "A", th.Danger}}, nil) })
	rejects(t, "choice: ColorChoice duplicate key a (keys must be unique)", func() {
		ColorChoice("x", []Swatch{{"a", "A", th.Danger}, {"a", "B", th.Danger}}, ui.NewSignal("a"))
	})
}

func TestSizeChoiceStrikesCornerToCorner(t *testing.T) {
	tt := uitest.Open(t, func() { SizeChoice("Size", []string{"S", "L"}, []string{"L"}, ui.NewSignal("")) }, 400, 80)
	r := uitest.Find(t, tt, "L")
	x := int(r.X + 0.15*r.W)
	if a, b := tt.Image().RGBAAt(x, int(r.Y+0.85*r.H)), tt.Image().RGBAAt(x, int(r.Y+0.5*r.H)); a == b {
		t.Errorf("no diagonal strike at %d: %v matches the box %v", x, a, b)
	}
}

func TestSizeChoice(t *testing.T) {
	size, out := ui.NewSignal(""), texts("L")
	changes, changed := count()
	tt := uitest.Open(t, func() { SizeChoice("Size", []string{"S", "M", "L", "XL"}, out, size).OnChange(changed) }, 400, 80)
	before := uitest.Baseline()
	// The tester refuses to click what is disabled.
	tt.ClickAt(uitest.Find(t, tt, "L").Center())
	if size.Peek() != "" {
		t.Fatalf("unavailable size chosen: %q", size.Peek())
	}
	uitest.Click(t, tt, "XL")
	if size.Peek() != "XL" || *changes != 1 {
		t.Fatalf("size %q changes %d", size.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Settles(t, tt, "SizeChoice box")
	struck := tt.Image()
	out.Set(nil)
	uitest.Rests(t, tt, "SizeChoice strike")
	if differ(struck, tt.Image()) == 0 {
		t.Error("a size back in stock looks struck")
	}
	uitest.Click(t, tt, "L")
	if size.Peek() != "L" {
		t.Errorf("a size back in stock gave %q", size.Peek())
	}
	const taken = "choice: SizeChoice needs a label and an empty or available selection"
	rejects(t, taken, func() { SizeChoice("x", []string{"L"}, []string{"L"}, ui.NewSignal("L")) })
	rejects(t, "choice: SizeChoice unavailable size is unknown", func() { SizeChoice("x", []string{"L"}, []string{"M"}, ui.NewSignal("")) })
	later(t, taken, func() { SizeChoice("x", []string{"L"}, out, size) }, func() { out.Set([]string{"L"}) })
}

func TestPlanChoice(t *testing.T) {
	plan := ui.NewSignal("free")
	plans := []Plan{{"free", "Free", "$0", "/mo", "For one."}, {"pro", "Pro", "$12", "/mo", "For teams."}}
	changes, changed := count()
	tt := uitest.Open(t, func() { PlanChoice("Plan", plans, plan).OnChange(changed) }, 600, 200)
	uitest.Find(t, tt, "$12")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Pro")
	if plan.Peek() != "pro" || *changes != 1 {
		t.Fatalf("plan %q changes %d", plan.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Settles(t, tt, "PlanChoice border")
	rejects(t, "choice: PlanChoice plans need a price", func() { PlanChoice("x", []Plan{{ID: "a", Name: "A"}}, plan) })
	rejects(t, "choice: PlanChoice needs a label and a valid selection", func() { PlanChoice("x", plans, nil) })
}

func TestChoiceMatrix(t *testing.T) {
	sel := ui.NewSignalFunc(map[string]string{}, nil)
	changes, changed := count()
	tt := uitest.Open(t, func() { ChoiceMatrix([]string{"Speed", "Price"}, []string{"Bad", "Good"}, sel).OnChange(changed) }, 500, 200)
	good, price := uitest.Find(t, tt, "Good"), uitest.Find(t, tt, "Price")
	before := uitest.Baseline()
	tt.ClickAt(ui.Point{X: good.X + good.W/2, Y: price.Y + price.H/2})
	if !maps.Equal(sel.Peek(), map[string]string{"Price": "Good"}) {
		t.Fatalf("selection %v", sel.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	if !maps.Equal(sel.Peek(), map[string]string{"Price": "Bad"}) || *changes != 2 {
		t.Errorf("arrow gave %v, changes %d", sel.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select, sound.Select)
	uitest.Settles(t, tt, "ChoiceMatrix dot")
	const bad = "choice: ChoiceMatrix answer out of range"
	rejects(t, "choice: ChoiceMatrix needs one answer per row", func() { ChoiceMatrix([]string{"A"}, []string{"X"}, nil) })
	rejects(t, bad, func() { ChoiceMatrix([]string{"A"}, []string{"X"}, ui.NewSignalFunc(map[string]string{"A": "Y"}, nil)) })
	rejects(t, bad, func() { ChoiceMatrix([]string{"A"}, []string{"X"}, ui.NewSignalFunc(map[string]string{"B": "X"}, nil)) })
}

// A refused answer leaves its radio.
func TestChoiceMatrixTakesARefusal(t *testing.T) {
	sel, changes := ui.NewSignalFunc(map[string]string{"Speed": "Bad"}, nil), 0
	tt := uitest.Open(t, func() {
		ChoiceMatrix([]string{"Speed"}, []string{"Bad", "Good"}, sel).OnChange(func() {
			changes++
			sel.Set(map[string]string{"Speed": "Bad"})
		})
	}, 500, 200)
	good, row := uitest.Find(t, tt, "Good"), uitest.Find(t, tt, "Speed")
	away, old := ui.Point{X: 5, Y: 190}, tt.Image()
	for range 2 {
		tt.ClickAt(ui.Point{X: good.X + good.W/2, Y: row.Y + row.H/2})
		tt.MoveTo(away)
		uitest.Rests(t, tt, "ChoiceMatrix")
	}
	if n := differ(old, tt.Image()); n != 0 || changes != 2 {
		t.Errorf("two refusals change %d pixels, changes %d, want 0 and 2", n, changes)
	}
}

func TestSlotPicker(t *testing.T) {
	slot := ui.NewSignal("")
	changes, changed := count()
	tt := uitest.Open(t, func() {
		SlotPicker("Time", []string{"9:00", "9:30", "10:00"}, []string{"9:30"}, slot).OnChange(changed)
	}, 400, 80)
	before := uitest.Baseline()
	tt.ClickAt(uitest.Find(t, tt, "9:30").Center())
	uitest.Click(t, tt, "10:00")
	if slot.Peek() != "10:00" || *changes != 1 {
		t.Fatalf("slot %q changes %d", slot.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Settles(t, tt, "SlotPicker chip")
	rejects(t, "choice: SlotPicker taken slot is unknown", func() { SlotPicker("x", []string{"A"}, []string{"B"}, slot) })
	rejects(t, "choice: SlotPicker needs a label and an empty or free selection", func() { SlotPicker("x", []string{"A"}, []string{"A"}, ui.NewSignal("A")) })
}

func TestOptionTiles(t *testing.T) {
	sel := texts()
	changes, changed := count()
	tt := uitest.Open(t, func() {
		OptionTiles("Goals", []Tile{{"fit", "Fitness", "dumbbell"}, {"rest", "Sleep", "moon"}}, sel).OnChange(changed)
	}, 400, 160)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Sleep")
	uitest.Click(t, tt, "Fitness")
	uitest.Click(t, tt, "Sleep")
	if !slices.Equal(sel.Peek(), []string{"fit"}) || *changes != 3 {
		t.Fatalf("selection %v changes %d", sel.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle)
	uitest.Settles(t, tt, "OptionTiles badge")
	rejects(t, "choice: OptionTiles needs a label", func() { OptionTiles("", []Tile{{"a", "A", "moon"}}, texts()) })
	rejects(t, "choice: OptionTiles selection holds an unknown or repeated item", func() { OptionTiles("x", []Tile{{"a", "A", "moon"}}, texts("A")) })
}

func TestPickN(t *testing.T) {
	sel, refused := texts("Go"), 0
	changes, changed := count()
	o := PickNOptions{Refused: func() { refused++ }}
	tt := uitest.Open(t, func() { PickN("Languages", []string{"Go", "Rust", "Zig"}, 2, sel, o).OnChange(changed) }, 400, 80)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Rust")
	uitest.Click(t, tt, "Zig")
	if !slices.Equal(sel.Peek(), []string{"Go", "Rust"}) || refused != 1 || *changes != 1 {
		t.Fatalf("selection %v refused %d changes %d", sel.Peek(), refused, *changes)
	}
	z := uitest.Find(t, tt, "Zig")
	tt.Advance(100 * time.Millisecond)
	if moved := uitest.Find(t, tt, "Zig"); moved.X == z.X {
		t.Error("refused chip did not shake")
	}
	uitest.Cues(t, before, sound.Toggle, sound.Error)
	uitest.Settles(t, tt, "PickN shake")
	const bad = "choice: PickN needs a label and 1 <= n <= options, selection within n"
	rejects(t, bad, func() { PickN("x", []string{"A"}, 2, texts(), PickNOptions{}) })
	rejects(t, bad, func() { PickN("x", []string{"A", "B"}, 1, texts("A", "B"), PickNOptions{}) })
}

func nearColor(p color.RGBA, want s.Color) bool {
	d := func(a, b uint8) bool { return a-b < 8 || b-a < 8 }
	return d(p.R, want.R) && d(p.G, want.G) && d(p.B, want.B)
}
