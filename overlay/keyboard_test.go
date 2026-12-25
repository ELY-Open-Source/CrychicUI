package overlay

import (
	"image"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// focused is the focused element, as readers hear it.
func focused(tt *ui.Tester) ui.AccessInfo {
	for _, a := range tt.AccessAll() {
		if a.Focused {
			return a
		}
	}
	return ui.AccessInfo{}
}

func press(tt *ui.Tester, k ui.Key) {
	tt.Key(0, k)
	tt.Advance(time.Second)
}

// enters opens from the Open stop, then Escapes once.
func enters(t *testing.T, open *ui.Signal[bool], want string, view func()) {
	t.Helper()
	tt := uitest.Open(t, view, 600, 500)
	press(tt, ui.KeyTab)
	if got := focused(tt).Name; got != "Open" {
		t.Fatalf("first stop is %q", got)
	}
	press(tt, ui.KeyEnter)
	if !open.Peek() {
		t.Fatal("Enter did not open")
	}
	if got := focused(tt); got.Name != want {
		t.Errorf("focus on %q, want %q", got.Name, want)
	}
	press(tt, ui.KeyEscape)
	if open.Peek() {
		t.Error("one Escape did not close")
	}
	if got := focused(tt).Name; got != "Open" {
		t.Errorf("after Escape the focus is on %q", got)
	}
}

func TestDialogsCloseOnOneEscape(t *testing.T) {
	body := func() { ui.Text("Body") }
	photos := []Photo{{ID: "a", Image: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4)))}, {ID: "b", Image: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4)))}}
	for name, show := range map[string]func(open *ui.Signal[bool]){
		"Modal":           func(o *ui.Signal[bool]) { Modal("T", o, ModalOptions{}, body) },
		"Drawer":          func(o *ui.Signal[bool]) { Drawer("T", o, DrawerOptions{}, body) },
		"TopSheet":        func(o *ui.Signal[bool]) { TopSheet("T", o, TopSheetOptions{}, body) },
		"FullscreenModal": func(o *ui.Signal[bool]) { FullscreenModal("T", o, FullscreenModalOptions{}, body) },
		"ShortcutSheet": func(o *ui.Signal[bool]) {
			ShortcutSheet("T", []ShortcutGroup{{Title: "G", Shortcuts: []Shortcut{{Label: "Save", Keys: []string{"S"}}}}}, o, ShortcutSheetOptions{})
		},
		"Lightbox": func(o *ui.Signal[bool]) { Lightbox("T", photos, ui.NewSignal("a"), o, LightboxOptions{}) },
	} {
		t.Run(name, func(t *testing.T) {
			open := ui.NewSignal(false)
			enters(t, open, "Close", func() {
				toggle("Open", open)
				show(open)
			})
		})
	}
}

func TestLightboxArrowClosesOnOneEscape(t *testing.T) {
	open := ui.NewSignal(false)
	photos := []Photo{{ID: "a", Image: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4)))}, {ID: "b", Image: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4)))}}
	tt := uitest.Open(t, func() {
		toggle("Open", open)
		Lightbox("T", photos, ui.NewSignal("a"), open, LightboxOptions{})
	}, 600, 500)
	press(tt, ui.KeyTab)
	press(tt, ui.KeyEnter)
	press(tt, ui.KeyTab)
	if got := focused(tt).Name; got != "Next" {
		t.Fatalf("focus on %q", got)
	}
	press(tt, ui.KeyEscape)
	if open.Peek() {
		t.Error("one Escape did not close")
	}
}

func TestSheetStackClosesOnOneEscape(t *testing.T) {
	depth := ui.NewSignal(0)
	tt := uitest.Open(t, func() {
		block("Open", 100, 32).OnClick(func() { depth.Set(1) })
		SheetStack([]Sheet{{ID: "a", Title: "A"}}, depth, func(string) {}, SheetStackOptions{})
	}, 600, 500)
	press(tt, ui.KeyTab)
	press(tt, ui.KeyEnter)
	if got := focused(tt).Name; got != "Close" {
		t.Fatalf("focus on %q", got)
	}
	press(tt, ui.KeyEscape)
	if depth.Peek() != 0 || focused(tt).Name != "Open" {
		t.Errorf("depth %d, focus on %q", depth.Peek(), focused(tt).Name)
	}
}

func TestPopupsTakeTheFocus(t *testing.T) {
	body := func() { ui.Text("Body") }
	// shown builds a popup around the Open stop.
	shown := func(show func(anchor ui.Element, open *ui.Signal[bool])) func(open *ui.Signal[bool]) {
		return func(open *ui.Signal[bool]) { show(toggle("Open", open), open) }
	}
	for name, c := range map[string]struct {
		want string
		view func(open *ui.Signal[bool])
	}{
		"ConfirmPopover": {"No", shown(func(a ui.Element, o *ui.Signal[bool]) { ConfirmPopover(a, o, func() {}, ConfirmPopoverOptions{}) })},
		"Coachmark":      {"Got it", shown(func(a ui.Element, o *ui.Signal[bool]) { Coachmark(a, "Tip", "Text", o, CoachmarkOptions{}) })},
		"QuickView":      {"Card", shown(func(a ui.Element, o *ui.Signal[bool]) { QuickView(a, "Card", o, QuickViewOptions{}, body) })},
		"PopoverCard":    {"Body", shown(func(a ui.Element, o *ui.Signal[bool]) { PopoverCard(a, o, body) })},
		"CalloutPopover": {"Heed", shown(func(a ui.Element, o *ui.Signal[bool]) { CalloutPopover(a, o, feedback.ToneInfo, "Heed", "Text") })},
		"Inspector": {"Props", func(o *ui.Signal[bool]) {
			toggle("Open", o)
			Inspector("Props", []Prop{{ID: "a", Name: "Size", Value: "2"}}, o, InspectorOptions{})
		}},
		"InfoPopover": {"Text", func(o *ui.Signal[bool]) { InfoPopover("Open", "Text", o) }},
		"NotificationPanel": {"Open", func(o *ui.Signal[bool]) {
			NotificationPanel("Open", []NoticeGroup{}, o, NotificationPanelOptions{})
		}},
	} {
		t.Run(name, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := uitest.Open(t, func() { c.view(open) }, 600, 500)
			press(tt, ui.KeyTab)
			stop := focused(tt)
			press(tt, ui.KeyEnter)
			if !open.Peek() {
				t.Fatal("Enter did not open")
			}
			// Some popups share their anchor's name.
			if got := focused(tt); got.Name != c.want || got.Bounds == stop.Bounds {
				t.Errorf("focus on %q at %v", got.Name, got.Bounds)
			}
			press(tt, ui.KeyEscape)
			if open.Peek() {
				t.Error("one Escape did not close")
			}
			if got := focused(tt); got.Name != stop.Name || got.Bounds != stop.Bounds {
				t.Errorf("after Escape the focus is on %q", got.Name)
			}
		})
	}
}

func TestConfirmPopoverIgnoresHeldEnter(t *testing.T) {
	open := ui.NewSignal(false)
	tt := uitest.Open(t, func() { ConfirmPopover(toggle("Open", open), open, func() {}, ConfirmPopoverOptions{}) }, 600, 500)
	press(tt, ui.KeyTab)
	tt.KeyPress(0, ui.KeyEnter)
	tt.Advance(time.Second)
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if !open.Peek() {
		t.Error("a held Enter answered")
	}
	tt.KeyRelease(0, ui.KeyEnter)
}

func TestCoachmarkIgnoresHeldEnter(t *testing.T) {
	open := ui.NewSignal(false)
	tt := uitest.Open(t, func() { Coachmark(toggle("Open", open), "Tip", "Text", open, CoachmarkOptions{}) }, 600, 500)
	press(tt, ui.KeyTab)
	press(tt, ui.KeyEnter)
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if !open.Peek() {
		t.Error("a held Enter dismissed the tip")
	}
}

func TestHoverCardShowsForTheFocus(t *testing.T) {
	tt := uitest.Open(t, func() {
		HoverCard("Ada", ui.Text("@ada").Label("Ada"), func() { ui.Text("Wrote it") })
	}, 600, 500)
	press(tt, ui.KeyTab)
	if got := focused(tt).Name; got != "Ada" || !tt.HasText("Wrote it") {
		t.Fatalf("focus on %q, texts %q", got, tt.Texts())
	}
	press(tt, ui.KeyEscape)
	if tt.HasText("Wrote it") || focused(tt).Name != "Ada" {
		t.Errorf("after Escape: focus on %q, texts %q", focused(tt).Name, tt.Texts())
	}
}

func TestSearchRowsAreListItems(t *testing.T) {
	chosen, open := ui.NewSignal(""), ui.NewSignal(false)
	tt := uitest.Open(t, func() { SelectMenu("Pick", []string{"Ada", "Lin"}, chosen, open, SelectMenuOptions{}) }, 600, 500)
	press(tt, ui.KeyTab)
	press(tt, ui.KeyEnter)
	marked := func() (rows []string, at string) {
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleListItem {
				rows = append(rows, a.Name)
				if a.Selected {
					at += a.Name
				}
			}
		}
		return rows, at
	}
	if rows, at := marked(); len(rows) != 2 || at != "Ada" {
		t.Fatalf("list items %q, marked %q", rows, at)
	}
	press(tt, ui.KeyDown)
	if _, at := marked(); at != "Lin" {
		t.Errorf("after Down marked %q", at)
	}
	press(tt, ui.KeyEnter)
	if chosen.Peek() != "Lin" || open.Peek() {
		t.Errorf("chose %q, open %v", chosen.Peek(), open.Peek())
	}
}

func TestFloatingPanelMovesByArrows(t *testing.T) {
	at, moves := ui.NewSignal(ui.Point{X: 4, Y: 4}), 0
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Width(420)).Children(func() {
			FloatingPanel("Layers", at, FloatingPanelOptions{Height: 260}, func() { ui.Text("Body") }).OnChange(bump(&moves))
		})
	}, 600, 500)
	press(tt, ui.KeyTab)
	if got := focused(tt).Name; got != "Layers" {
		t.Fatalf("focus on %q", got)
	}
	press(tt, ui.KeyRight)
	press(tt, ui.KeyDown)
	if at.Peek() != (ui.Point{X: 12, Y: 12}) || moves != 2 {
		t.Fatalf("at %v after %d changes", at.Peek(), moves)
	}
	press(tt, ui.KeyLeft)
	press(tt, ui.KeyLeft)
	press(tt, ui.KeyUp)
	press(tt, ui.KeyUp)
	if at.Peek() != (ui.Point{}) {
		t.Errorf("left the area: %v", at.Peek())
	}
	// The edge is no move.
	before := moves
	press(tt, ui.KeyUp)
	if moves != before {
		t.Errorf("a move at the edge was reported")
	}
}
