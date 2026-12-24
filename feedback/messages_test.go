package feedback

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestAlertAndFriends(t *testing.T) {
	tt := uitest.Open(t, uitest.Padded(func() {
		Alert(ToneWarning, "Disk almost full", "Free some space.")
		InlineMessage(ToneSuccess, "Saved")
		Notice("inbox", "All caught up", "No new mail.")
		Callout(ToneInfo, "Tip", func() { ui.Text("Press K to search.") })
	}), 500, 500)
	for _, text := range []string{"Disk almost full", "Free some space.", "Saved", "All caught up", "Tip", "Press K to search."} {
		uitest.Find(t, tt, text)
	}
	uitest.Settles(t, tt, "arrivals")
	panics(t, "feedback: unknown tone", func() { Alert(Tone(9), "x", "") })
	panics(t, "feedback: an alert needs a title or a body", func() { Alert(ToneInfo, "", "") })
	panics(t, "feedback: Callout needs content", func() { Callout(ToneInfo, "x", nil) })
	panics(t, "feedback: Notice needs a title", func() { Notice("inbox", "", "") })
	panics(t, "feedback: InlineMessage needs text", func() { InlineMessage(ToneInfo, "") })
}

func TestAlertFollowsItsText(t *testing.T) {
	title, body := ui.NewSignal("Two files left"), ui.NewSignal("")
	tt := uitest.Open(t, uitest.Padded(func() { Alert(ToneInfo, title, body).Label("alert") }), 400, 200)
	uitest.Rests(t, tt, "arrival")
	low := uitest.Find(t, tt, "alert").H
	title.Set("One file left")
	change(tt, body, "Almost there.")
	uitest.Find(t, tt, "One file left")
	uitest.Find(t, tt, "Almost there.")
	if h := uitest.Find(t, tt, "alert").H; h <= low {
		t.Errorf("alert %v high with a body, %v without", h, low)
	}
}

func TestDismissibleAlert(t *testing.T) {
	open, changes := ui.NewSignal(true), 0
	tt := uitest.Open(t, func() {
		DismissibleAlert(ToneDanger, "Payment failed", "Card declined.", open, DismissibleAlertOptions{}).
			OnChange(func() { changes++ })
	}, 400, 200)
	tt.Advance(time.Second)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Dismiss")
	if open.Peek() || changes != 1 {
		t.Fatalf("open %v changes %d", open.Peek(), changes)
	}
	uitest.Cues(t, before, sound.Close)
	uitest.Settles(t, tt, "collapse")
	if tt.HasText("Payment failed") {
		t.Error("alert still shown")
	}
	change(tt, open, true)
	uitest.Find(t, tt, "Payment failed")
	uitest.Settles(t, tt, "arrival")
	if changes != 1 {
		t.Errorf("opening from outside reported a change: %d", changes)
	}
	panics(t, "feedback: DismissibleAlert needs open state", func() {
		DismissibleAlert(ToneInfo, "x", "", nil, DismissibleAlertOptions{})
	})
}

func TestClosingCollapsesTheRoom(t *testing.T) {
	open := ui.NewSignal(true)
	tt := uitest.Open(t, func() {
		ui.Column().Children(func() {
			Banner("A new version is out.", "", nil, open, BannerOptions{})
			DismissibleAlert(ToneInfo, "Title", "Body", open, DismissibleAlertOptions{})
			ui.Text("below")
		})
	}, 500, 300)
	uitest.Rests(t, tt, "arrival")
	full := uitest.Find(t, tt, "below").Y
	change(tt, open, false)
	between := false
	for range 10 {
		tt.Advance(10 * time.Millisecond)
		y := uitest.Find(t, tt, "below").Y
		between = between || y > 0 && y < full
	}
	if !between {
		t.Error("the content below jumped up")
	}
	uitest.Rests(t, tt, "collapse")
	if y := uitest.Find(t, tt, "below").Y; y != 0 {
		t.Errorf("closed messages keep %v of room", y)
	}
}

func TestBanner(t *testing.T) {
	open, acts, changes := ui.NewSignal(true), 0, 0
	tt := uitest.Open(t, func() {
		Banner("A new version is out.", "Update", func() { acts++ }, open, BannerOptions{Close: "Hide"}).
			OnChange(func() { changes++ })
	}, 500, 200)
	tt.Advance(time.Second)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Update")
	if changes != 0 {
		t.Error("the action reported a change")
	}
	uitest.Click(t, tt, "Hide")
	if open.Peek() || acts != 1 || changes != 1 {
		t.Fatalf("open %v acts %d changes %d", open.Peek(), acts, changes)
	}
	uitest.Cues(t, before, sound.Tap, sound.Close)
	uitest.Settles(t, tt, "banner collapse")
	if tt.HasText("A new version is out.") {
		t.Error("banner still shown")
	}
	change(tt, open, true)
	uitest.Find(t, tt, "A new version is out.")
	panics(t, "feedback: Banner needs a message and open state", func() { Banner("x", "", nil, nil, BannerOptions{}) })
}

func TestToastCard(t *testing.T) {
	acts, closes := 0, 0
	tt := uitest.Open(t, func() {
		ToastCard(ToneInfo, "Invite sent", "To ada@example.com", func() { closes++ },
			ToastCardOptions{Action: "Copy link", OnAction: func() { acts++ }})
	}, 500, 200)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Copy link")
	uitest.Click(t, tt, "Close")
	if acts != 1 || closes != 1 {
		t.Fatalf("acts %d closes %d", acts, closes)
	}
	uitest.Cues(t, before, sound.Tap, sound.Close)
	uitest.Settles(t, tt, "toast card")
	panics(t, "feedback: ToastCard needs a title", func() { ToastCard(ToneInfo, "", "", func() {}, ToastCardOptions{}) })
}

func TestSnackbarInk(t *testing.T) {
	open := ui.NewSignal(true)
	tt := uitest.Open(t, func() {
		th := *ui.LightTheme()
		th.Inverse = th.Accent
		ui.Current().SetTheme(&th)
		Snackbar("MMMM", "", nil, open)
	}, 400, 200)
	tt.Advance(time.Second)
	r := uitest.Find(t, tt, "MMMM")
	img, inked := tt.Image(), false
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := img.RGBAAt(x, y)
			inked = inked || p.R > 240 && p.G > 240 && p.B > 240
		}
	}
	if !inked {
		t.Error("message not drawn in Background over Inverse")
	}
}

func TestSnackbar(t *testing.T) {
	open, acts, changes := ui.NewSignal(false), 0, 0
	tt := uitest.Open(t, func() {
		Snackbar("Message archived", "Undo", func() { acts++ }, open).OnChange(func() { changes++ })
	}, 500, 200)
	before := uitest.Baseline()
	change(tt, open, true)
	tt.Frame()
	uitest.Cues(t, before, sound.Notify)
	uitest.Settles(t, tt, "snackbar rise")
	uitest.Click(t, tt, "Undo")
	if open.Peek() || acts != 1 || changes != 1 {
		t.Fatalf("open %v acts %d changes %d", open.Peek(), acts, changes)
	}
	uitest.Cues(t, before, sound.Notify, sound.Tap)
	uitest.Settles(t, tt, "snackbar exit")
	if tt.HasText("Message archived") {
		t.Error("bar still shown")
	}
	panics(t, "feedback: Snackbar needs a message and open state", func() { Snackbar("", "", nil, open) })
}
