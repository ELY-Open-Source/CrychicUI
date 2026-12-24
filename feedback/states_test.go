package feedback

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestEmptyState(t *testing.T) {
	n := 0
	tt := uitest.Open(t, func() {
		EmptyState("inbox", "No messages", "Mail you get shows here.", "Compose", func() { n++ })
	}, 400, 400)
	uitest.Settles(t, tt, "EmptyState rise")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Compose")
	if n != 1 {
		t.Fatalf("clicks %d", n)
	}
	uitest.Cues(t, before, sound.Tap)
	bare := uitest.Open(t, func() { EmptyState("inbox", "Nothing", "", "", nil) }, 200, 200)
	for _, a := range bare.AccessAll() {
		if a.Role == ui.RoleButton {
			t.Error("no action, yet an action element")
		}
	}
	panics(t, "feedback: a state needs a title", func() { EmptyState("inbox", "", "", "", nil) })
}

func TestErrorState(t *testing.T) {
	before := uitest.Baseline()
	retries := 0
	tt := uitest.Open(t, func() {
		ErrorState("The server did not answer.", func() { retries++ }, ErrorStateOptions{Retry: "Again"})
	}, 400, 400)
	uitest.Find(t, tt, "Something went wrong")
	uitest.Settles(t, tt, "shake")
	uitest.Click(t, tt, "Again")
	if retries != 1 {
		t.Fatalf("retries %d", retries)
	}
	uitest.Cues(t, before, sound.Error, sound.Tap)
}

func TestSuccessState(t *testing.T) {
	before := uitest.Baseline()
	views := 0
	tt := uitest.Open(t, func() {
		SuccessState("Payment done", "A receipt is on its way.", "View order", func() { views++ })
	}, 400, 400)
	// The disc, a pale green, ends at 72 DIP.
	green := func() int {
		img, n := tt.Image(), 0
		for i := range img.PixOffset(0, 76) / 4 {
			if int(img.Pix[4*i+1])-int(img.Pix[4*i]) > 70 {
				n++
			}
		}
		return n
	}
	tt.Advance(50 * time.Millisecond)
	if n := green(); n != 0 {
		t.Errorf("the check shows %d pixels before it is drawn", n)
	}
	uitest.Settles(t, tt, "check")
	if green() == 0 {
		t.Error("no check drawn")
	}
	uitest.Click(t, tt, "View order")
	uitest.Cues(t, before, sound.Success, sound.Tap)
	if views != 1 {
		t.Errorf("views %d", views)
	}
	panics(t, "feedback: SuccessState needs a title", func() { SuccessState("", "", "", nil) })
}

func TestNotFound(t *testing.T) {
	homes := 0
	tt := uitest.Open(t, func() { NotFound(func() { homes++ }, NotFoundOptions{Home: "Back"}) }, 400, 400)
	uitest.Find(t, tt, "404")
	uitest.Find(t, tt, "Page not found")
	uitest.Settles(t, tt, "NotFound rise")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Back")
	if homes != 1 {
		t.Fatalf("homes %d", homes)
	}
	uitest.Cues(t, before, sound.Tap)
}

func TestOfflineAndMaintenance(t *testing.T) {
	retries := 0
	tt := uitest.Open(t, func() {
		ui.Column().Children(func() {
			OfflineState(func() { retries++ }, OfflineStateOptions{})
			Maintenance(MaintenanceOptions{Title: "Back soon"})
		})
	}, 400, 600)
	uitest.Find(t, tt, "You are offline")
	uitest.Find(t, tt, "Back soon")
	loops(t, tt, "pulse and rock")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Retry")
	if retries != 1 {
		t.Fatalf("retries %d", retries)
	}
	uitest.Cues(t, before, sound.Tap)
}
