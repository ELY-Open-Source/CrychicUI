package overlay

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestBusyVeil(t *testing.T) {
	busy, hits := ui.NewSignal(false), 0
	tt := uitest.Open(t, func() {
		BusyVeil(busy, "Saving", func() { block("Edit", 120, 40).OnClick(bump(&hits)) })
	}, 400, 300)
	uitest.Click(t, tt, "Edit")
	if hits != 1 || tt.HasText("Saving") {
		t.Fatalf("idle: hits %d, %q", hits, tt.Texts())
	}
	turn(tt, busy, true)
	if !tt.HasText("Saving") || !tt.Animating() {
		t.Fatalf("busy: no veil fading in: %q", tt.Texts())
	}
	tt.ClickAt(middle(uitest.Find(t, tt, "Edit"))) // the veil takes it
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if hits != 1 {
		t.Errorf("the veil let a click or key through: hits %d", hits)
	}
	turn(tt, busy, false)
	if !tt.Animating() {
		t.Error("the veil did not fade out")
	}
	uitest.Rests(t, tt, "veil gone")
	gone(t, tt, "Saving")
	panics(t, "overlay: BusyVeil needs a message and content", func() { BusyVeil(true, "", func() {}) })
}

func TestDropOverlay(t *testing.T) {
	files, changed := ui.NewSignalFunc([]string(nil), nil), 0
	tt := uitest.Open(t, func() {
		DropOverlay(files, DropOverlayOptions{}, func() { ui.Text("Inbox") }).OnChange(bump(&changed))
	}, 400, 300)
	if tt.HasText("Drop files here") {
		t.Fatal("veil shown with nothing dragged")
	}
	p := middle(uitest.Find(t, tt, "Inbox"))
	tt.DragFiles(p)
	tt.Frame()
	if !tt.HasText("Drop files here") {
		t.Fatalf("drag over: %q", tt.Texts())
	}
	before := uitest.Baseline()
	tt.DropFiles(p, "a.png", "b.txt")
	tt.Frame()
	if got := files.Peek(); !slices.Equal(got, []string{"a.png", "b.txt"}) || changed != 1 {
		t.Errorf("drop: files %q, changed %d", got, changed)
	}
	uitest.Cues(t, before, sound.Drop)
	uitest.Rests(t, tt, "veil gone")
	gone(t, tt, "Drop files here")
	panics(t, "overlay: DropOverlay needs files and content", func() { DropOverlay(nil, DropOverlayOptions{}, func() {}) })
}

func TestLockOverlay(t *testing.T) {
	locked, hits, changed := ui.NewSignal(true), 0, 0
	tt := uitest.Open(t, func() {
		LockOverlay("Vault", locked, LockOverlayOptions{Text: "Unlock to see notes."}, func() {
			block("Edit", 120, 40).OnClick(bump(&hits))
		}).OnChange(bump(&changed))
	}, 400, 400)
	uitest.Rests(t, tt, "locked")
	if !tt.HasText("Unlock to see notes.") {
		t.Fatalf("no lock panel: %q", tt.Texts())
	}
	r := uitest.Find(t, tt, "Edit")
	tt.ClickAt(ui.Point{X: r.X + 4, Y: r.Y + 4})
	tt.Frame()
	if hits != 0 {
		t.Errorf("locked content took a click")
	}
	before := uitest.Baseline()
	// Tab skips the locked content to Unlock.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if locked.Peek() || changed != 1 {
		t.Fatalf("unlock: locked %v, changed %d", locked.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Success)
	uitest.Rests(t, tt, "unlocked")
	uitest.Click(t, tt, "Edit")
	if hits != 1 {
		t.Errorf("unlocked content took no click")
	}
}

func TestPaywall(t *testing.T) {
	hits, upgrades := 0, 0
	tt := uitest.Open(t, func() {
		Paywall("Go Pro", "Charts need Pro.", bump(&upgrades), PaywallOptions{}, func() { block("Chart", 120, 40).OnClick(bump(&hits)) })
	}, 400, 400)
	uitest.Rests(t, tt, "paywall")
	r := uitest.Find(t, tt, "Chart")
	tt.ClickAt(ui.Point{X: r.X + 4, Y: r.Y + 4})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	before := uitest.Baseline()
	uitest.Click(t, tt, "Upgrade")
	if hits != 0 || upgrades != 2 {
		t.Errorf("hits %d, upgrades %d", hits, upgrades)
	}
	uitest.Cues(t, before, sound.Open)
	panics(t, `overlay: Paywall "" needs content`, func() { Paywall("", "", func() {}, PaywallOptions{}, func() {}) })
}

func TestEmojiPicker(t *testing.T) {
	groups := []EmojiGroup{
		{"Smileys", []Emoji{{"😀", "grinning"}, {"😂", "joy"}}},
		{"Animals", []Emoji{{"🐶", "dog"}, {"🐱", "cat"}}},
	}
	chosen, changed := ui.NewSignal(""), 0
	tt := uitest.Open(t, func() { EmojiPicker("Emoji", groups, chosen, EmojiPickerOptions{}).OnChange(bump(&changed)) }, 400, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "dog")
	if chosen.Peek() != "🐶" || changed != 1 {
		t.Fatalf("pick: %q, changed %d", chosen.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Click(t, tt, "Emoji")
	tt.Type("ca")
	tt.Frame()
	gone(t, tt, "dog")
	gone(t, tt, "Smileys")
	if !tt.HasText("Animals") {
		t.Errorf("search ca: %q", tt.Texts())
	}
	uitest.Find(t, tt, "cat")
	tt.Type("zz")
	tt.Frame()
	if !tt.HasText("No emoji found") {
		t.Errorf("no matches: %q", tt.Texts())
	}
	panics(t, `overlay: EmojiPicker "x" emoji need a character and a unique name`, func() {
		EmojiPicker("x", []EmojiGroup{{"A", []Emoji{{"🐶", "dog"}}}, {"B", []Emoji{{"🐕", "dog"}}}}, ui.NewSignal(""), EmojiPickerOptions{})
	})
}
