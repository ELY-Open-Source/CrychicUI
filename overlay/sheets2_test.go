package overlay

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// pull drags from a point in frame steps, then releases.
func pull(tt *ui.Tester, x, y, dx, dy float32, steps int) {
	tt.Press(ui.Point{X: x, Y: y}, 0)
	for i := 1; i <= steps; i++ {
		tt.MoveTo(ui.Point{X: x + dx*float32(i)/float32(steps), Y: y + dy*float32(i)/float32(steps)})
		tt.Advance(16 * time.Millisecond)
	}
	tt.Release(ui.Point{X: x + dx, Y: y + dy})
	tt.Frame()
}

func TestShareSheet(t *testing.T) {
	targets := []ShareTarget{{"mail", "Mail", "mail"}, {"messages", "Messages", "message-circle"}}
	chosen, open, changed := ui.NewSignal(""), ui.NewSignal(true), 0
	tt := uitest.Open(t, func() {
		ShareSheet("Share", "https://crychic.dev/a", targets, chosen, open,
			ShareSheetOptions{OnCopy: bump(&changed), OnAction: heard(&changed), OnClose: bump(&changed)})
	}, 500, 500)
	uitest.Rests(t, tt, "sheet")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Copy link")
	tt.Frame()
	if tt.Clipboard() != "https://crychic.dev/a" || !tt.HasText("Copied") || changed != 1 {
		t.Fatalf("copy: clipboard %q, changed %d, %q", tt.Clipboard(), changed, tt.Texts())
	}
	tt.Advance(2 * time.Second)
	if tt.HasText("Copied") {
		t.Error("Copied stayed")
	}
	uitest.Click(t, tt, "Messages")
	if chosen.Peek() != "messages" || open.Peek() || changed != 2 {
		t.Errorf("share: chosen %q, open %v, changed %d", chosen.Peek(), open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Pop, sound.Pop)
	panics(t, `overlay: ShareSheet "x" needs a link, targets, a choice or -1, and open`, func() {
		ShareSheet("x", "", targets, ui.NewSignal(""), ui.NewSignal(true), ShareSheetOptions{})
	})
}

func TestActionSheet(t *testing.T) {
	actions := []MenuItem{{"archive", "Archive", "archive", ""}, {"delete", "Delete", "trash-2", ""}}
	chosen, open := ui.NewSignal(""), ui.NewSignal(true)
	tt := uitest.Open(t, func() { ActionSheet("Message", actions, chosen, open, ActionSheetOptions{}) }, 500, 500)
	uitest.Rests(t, tt, "sheet")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Delete")
	if chosen.Peek() != "delete" || open.Peek() {
		t.Fatalf("pick: chosen %q, open %v", chosen.Peek(), open.Peek())
	}
	turn(tt, open, true)
	uitest.Rests(t, tt, "reopened")
	uitest.Click(t, tt, "Cancel")
	if chosen.Peek() != "delete" || open.Peek() {
		t.Errorf("cancel: chosen %q, open %v", chosen.Peek(), open.Peek())
	}
	uitest.Cues(t, before, sound.Select, sound.Close)
}

func TestMiniPlayer(t *testing.T) {
	playing, changed := ui.NewSignal(false), 0
	tt := uitest.Open(t, func() { MiniPlayer("Song", "Band", playing, 0.5, MiniPlayerOptions{}).OnChange(bump(&changed)) }, 400, 200)
	if !tt.Animating() {
		t.Fatal("no slide up")
	}
	uitest.Rests(t, tt, "player")
	r := uitest.Find(t, tt, "Song")
	// The bar sits on the bottom border's row above.
	lit, y := 0, r.Y+r.H-2
	for x := int(r.X) + 8; x < int(r.X+r.W)-8; x++ {
		if is(tt, float32(x), y, ui.LightTheme().Accent) {
			lit++
		}
	}
	if w := int(r.W) - 16; lit < w*4/10 || lit > w*6/10 {
		t.Errorf("progress lit %d of %d px, want half", lit, w)
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Play")
	uitest.Click(t, tt, "Pause")
	if playing.Peek() || changed != 2 {
		t.Errorf("toggle twice: playing %v, changed %d", playing.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle)
	panics(t, `overlay: MiniPlayer "x" needs playing and progress in 0..1`, func() {
		MiniPlayer("x", "", ui.NewSignal(false), 2, MiniPlayerOptions{})
	})
}

func TestFloatingPanel(t *testing.T) {
	at, changed := ui.NewSignal(ui.Point{}), 0
	tt := uitest.Open(t, func() {
		FloatingPanel("Tools", at, FloatingPanelOptions{Height: 300}, func() { ui.Text("Brush") }).OnChange(bump(&changed))
	}, 400, 300)
	uitest.Rests(t, tt, "panel")
	r := uitest.Find(t, tt, "Brush")
	before := uitest.Baseline()
	pull(tt, r.X+4, r.Y+4, 100, 50, 10)
	uitest.Rests(t, tt, "moved")
	if p := at.Peek(); p.X < 98 || p.X > 102 || p.Y < 48 || p.Y > 52 || changed != 1 {
		t.Fatalf("drag: at %+v, changed %d", p, changed)
	}
	pull(tt, r.X+104, r.Y+54, 600, 0, 10)
	uitest.Rests(t, tt, "sprung back")
	if p, edge := at.Peek(), float32(400-240); p.X < edge-1 || p.X > edge+1 {
		t.Errorf("past the edge: at %+v, want x %v", p, edge)
	}
	uitest.Cues(t, before, sound.Drop, sound.Drop)
}

func TestPiPBox(t *testing.T) {
	corner, changed := ui.NewSignal(0), 0
	tt := uitest.Open(t, func() {
		PiPBox("Call", corner, PiPBoxOptions{Height: 300}, func() { ui.Text("Ada") }).OnChange(bump(&changed))
	}, 400, 300)
	uitest.Rests(t, tt, "box")
	before := uitest.Baseline()
	pull(tt, 92, 60, 200, 170, 10)
	uitest.Rests(t, tt, "thrown")
	if corner.Peek() != 3 || changed != 1 {
		t.Fatalf("drag to bottom right: corner %d, changed %d", corner.Peek(), changed)
	}
	if err := tt.Focus("Call"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if corner.Peek() != 2 {
		t.Errorf("Left: corner %d", corner.Peek())
	}
	uitest.Cues(t, before, sound.Drop, sound.Drop)
	panics(t, `overlay: PiPBox "x" needs a corner 0..3, a finite height and content`, func() {
		PiPBox("x", ui.NewSignal(4), PiPBoxOptions{}, func() {})
	})
}

func TestSheetStack(t *testing.T) {
	sheets := []Sheet{{"settings", "Settings"}, {"account", "Account"}, {"password", "Password"}}
	depth, changed := ui.NewSignal(0), 0
	tt := uitest.Open(t, func() {
		SheetStack(sheets, depth, func(id string) {
			ui.Text(id + " body")
			if id != "password" {
				block("Deeper "+id, 120, 32).OnClick(func() { depth.Set(depth.Peek() + 1) })
			}
		}, SheetStackOptions{OnClose: bump(&changed)})
	}, 500, 600)
	before := uitest.Baseline()
	depth.Set(1)
	tt.Frame()
	uitest.Rests(t, tt, "first sheet")
	uitest.Click(t, tt, "Deeper settings")
	if depth.Peek() != 2 || !tt.Animating() {
		t.Fatalf("push: depth %d, moving %v", depth.Peek(), tt.Animating())
	}
	uitest.Rests(t, tt, "second sheet")
	if !tt.HasText("account body") {
		t.Fatalf("second sheet %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if depth.Peek() != 1 || changed != 1 {
		t.Fatalf("Escape: depth %d, changed %d", depth.Peek(), changed)
	}
	uitest.Rests(t, tt, "popped")
	uitest.Click(t, tt, "Close")
	if depth.Peek() != 0 || changed != 2 {
		t.Errorf("close: depth %d, changed %d", depth.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Open, sound.Open, sound.Close, sound.Close)
	panics(t, "overlay: SheetStack needs titles, a depth 0..len(titles) and a page", func() {
		SheetStack(sheets, ui.NewSignal(4), func(string) {}, SheetStackOptions{})
	})
}
