package feedback

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestStatusLines(t *testing.T) {
	saving, sync, conn := ui.NewSignal(true), ui.NewSignal(Syncing), ui.NewSignal(Reconnecting)
	tt := uitest.Open(t, uitest.Padded(func() {
		SaveStatus(saving, SaveStatusOptions{})
		SyncStatus(sync.Get, SyncStatusOptions{})
		ConnectionStatus(conn.Get, ConnectionStatusOptions{})
		LiveDot(LiveDotOptions{})
	}), 300, 200)
	for _, text := range []string{"Saving…", "Syncing", "Reconnecting", "LIVE"} {
		uitest.Find(t, tt, text)
	}
	saving.Set(false)
	sync.Set(SyncFailed)
	change(tt, conn, Online)
	for _, text := range []string{"Saved", "Sync failed", "Online"} {
		uitest.Find(t, tt, text)
	}
	panics(t, "feedback: unknown SyncState", func() { SyncStatus(func() SyncState { return 9 }, SyncStatusOptions{}) })
	panics(t, "feedback: unknown Connection", func() {
		ConnectionStatus(func() Connection { return 9 }, ConnectionStatusOptions{})
	})
}

func TestStatusLinesRestOutOfTheirBusyState(t *testing.T) {
	sync, conn := ui.NewSignal(Synced), ui.NewSignal(Online)
	tt := uitest.Open(t, uitest.Padded(func() {
		SyncStatus(sync.Get, SyncStatusOptions{})
		ConnectionStatus(conn.Get, ConnectionStatusOptions{})
	}), 300, 200)
	uitest.Rests(t, tt, "synced and online")
	sync.Set(Syncing)
	change(tt, conn, Reconnecting)
	loops(t, tt, "syncing and reconnecting")
	sync.Set(SyncFailed)
	change(tt, conn, Offline)
	uitest.Rests(t, tt, "failed and offline")
}

func TestQuotaAndStorage(t *testing.T) {
	th := ui.LightTheme()
	used := ui.NewSignal(50.0)
	parts := ui.NewSignalFunc([]StoragePart{{"p", "Photos", 40, th.Accent}, {"a", "Apps", 20, th.Success}}, nil)
	tt := uitest.Open(t, wide(300, func() {
		QuotaBar("Seats", used, 100, QuotaBarOptions{})
		StorageBar("Disk", parts, 128, StorageBarOptions{})
	}), 300, 200)
	uitest.Find(t, tt, "50 of 100")
	uitest.Find(t, tt, "40 GB")
	uitest.Settles(t, tt, "bars grow")
	r := uitest.Find(t, tt, "Seats")
	quota := func() (p s.Color) {
		x := tt.Image().RGBAAt(5, int(r.Y+r.H)+8)
		return s.RGB(x.R, x.G, x.B)
	}
	for _, tc := range []struct {
		used float64
		want s.Color
	}{{50, th.Accent}, {90, th.Warning}, {100, th.Danger}, {120, th.Danger}} {
		change(tt, used, tc.used)
		tt.Advance(2 * time.Second)
		if p := quota(); p.R != tc.want.R || p.G != tc.want.G || p.B != tc.want.B {
			t.Errorf("quota at %v is %v, want %v", tc.used, p, tc.want)
		}
	}
	bar, _ := tt.AccessByRole(ui.RoleMeter, "Disk")
	if bar.Now != 60 || bar.Max != 128 {
		t.Errorf("Disk reads %v of %v, want 60 of 128", bar.Now, bar.Max)
	}
	photos := count(tt, bar.Bounds, th.Accent)
	change(tt, parts, []StoragePart{{"p", "Photos", 80, th.Accent}, {"a", "Apps", 20, th.Success}})
	uitest.Find(t, tt, "80 GB")
	if now, _ := tt.AccessByRole(ui.RoleMeter, "Disk"); now.Now != 100 {
		t.Errorf("Disk reads %v, want 100", now.Now)
	}
	uitest.Settles(t, tt, "part grows")
	if n := count(tt, bar.Bounds, th.Accent); n < photos*3/2 {
		t.Errorf("Photos has %d pixels at 80, %d at 40", n, photos)
	}
	const text = "feedback: StorageBar needs a label, parts and a finite total over their sum"
	panics(t, text, func() { StorageBar("x", []StoragePart{{"a", "A", 10, th.Accent}}, 5, StorageBarOptions{}) })
	panics(t, text, func() { StorageBar("x", []StoragePart{}, 5, StorageBarOptions{}) })
	panics(t, "feedback: StorageBar parts need distinct names and finite sizes", func() {
		StorageBar("x", []StoragePart{{"a", "A", 1, th.Accent}, {"b", "A", 1, th.Accent}}, 5, StorageBarOptions{})
	})
	panics(t, `feedback: StorageBar "x" duplicate key a (keys must be unique)`, func() {
		StorageBar("x", []StoragePart{{"a", "A", 1, th.Accent}, {"a", "B", 1, th.Accent}}, 5, StorageBarOptions{})
	})
}

func TestMeters(t *testing.T) {
	score := ui.NewSignal(1)
	tt := uitest.Open(t, wide(300, func() {
		Strength("Password", score.Get, StrengthOptions{})
		Battery("Battery", 0.15, false)
	}), 300, 300)
	uitest.Find(t, tt, "Weak")
	change(tt, score, 4)
	uitest.Find(t, tt, "Strong")
	uitest.Settles(t, tt, "meters")
	change(tt, score, 0)
	uitest.Rests(t, tt, "no score")
	if tt.HasText("Strong") || tt.HasText("Weak") {
		t.Errorf("score 0 shows %q", tt.Texts())
	}
	panics(t, "feedback: Strength needs a label and a score from 0 to 4", func() {
		Strength("x", func() int { return 5 }, StrengthOptions{})
	})
}

func TestBatteryFollows(t *testing.T) {
	level, charging := ui.NewSignal(0.9), ui.NewSignal(false)
	tt := uitest.Open(t, func() { Battery("Battery", level, charging) }, 200, 100)
	uitest.Rests(t, tt, "battery")
	th, r := ui.LightTheme(), uitest.Find(t, tt, "Battery")
	full := count(tt, r, th.Success)
	change(tt, level, 0.5)
	uitest.Settles(t, tt, "level")
	if half := count(tt, r, th.Success); half == 0 || half > full*2/3 {
		t.Errorf("%d green pixels at 50%%, %d at 90%%", half, full)
	}
	change(tt, level, 0.1)
	uitest.Settles(t, tt, "low")
	if count(tt, r, th.Danger) == 0 {
		t.Error("a low battery is not in Danger")
	}
	change(tt, charging, true)
	loops(t, tt, "charging bolt")
	if count(tt, r, th.Accent) == 0 {
		t.Error("a charging battery is not in Accent")
	}
	change(tt, charging, false)
	uitest.Rests(t, tt, "unplugged")
}

func TestLevelMeter(t *testing.T) {
	level := ui.NewSignal(0.9)
	tt := uitest.Open(t, func() { LevelMeter("Mic", level) }, 200, 60)
	th := ui.LightTheme()
	r := uitest.Find(t, tt, "Mic")
	lit := func(i int, k s.Color) bool { return tinted(tt, int(r.X)+i*8+3, int(r.Y+r.H)-2, k) }
	tt.Advance(time.Second)
	if !lit(9, th.Warning) || lit(10, th.Danger) {
		t.Errorf("level 0.9: bar 9 %v, bar 10 %v", lit(9, th.Warning), lit(10, th.Danger))
	}
	reads := func(want float64) {
		t.Helper()
		if a, _ := tt.AccessByRole(ui.RoleMeter, "Mic"); a.Now != want {
			t.Errorf("Mic reads %v, want %v", a.Now, want)
		}
	}
	reads(0.9)
	change(tt, level, 0.1)
	reads(0.1)
	tt.Advance(100 * time.Millisecond)
	if !lit(0, th.Success) || lit(5, th.Success) || !lit(9, th.Warning) {
		t.Errorf("drop: bar 0 %v, bar 5 %v, peak %v", lit(0, th.Success), lit(5, th.Success), lit(9, th.Warning))
	}
	uitest.Rests(t, tt, "peak")
	if lit(9, th.Warning) {
		t.Error("the peak did not fall")
	}
	panics(t, "feedback: LevelMeter needs a value from 0 to 1", func() { LevelMeter("x", math.NaN()) })
}

func TestSignal(t *testing.T) {
	strength := ui.NewSignal(2)
	tt := uitest.Open(t, func() { Signal("Wi-Fi", strength.Get) }, 200, 60)
	th := ui.LightTheme()
	r := uitest.Find(t, tt, "Wi-Fi")
	lit := func(i int) bool { return tinted(tt, int(r.X)+i*6+2, int(r.Y+r.H)-2, th.Text) }
	uitest.Settles(t, tt, "bars rise")
	if !lit(0) || !lit(1) || lit(2) || lit(3) {
		t.Errorf("strength 2: %v %v %v %v", lit(0), lit(1), lit(2), lit(3))
	}
	change(tt, strength, 4)
	uitest.Settles(t, tt, "bars light")
	if !lit(3) {
		t.Error("strength 4: top bar dark")
	}
	panics(t, "feedback: Signal needs a label and a strength from 0 to 4", func() { Signal("x", func() int { return 5 }) })
}

func TestServiceStatus(t *testing.T) {
	list := ui.NewSignalFunc([]Service{{"api", "API", Operational, 0.9998}, {"search", "Search", Degraded, 0.97}}, nil)
	tt := uitest.Open(t, func() { ServiceStatus(list, ServiceStatusOptions{}) }, 400, 200)
	uitest.Find(t, tt, "99.98%")
	uitest.Find(t, tt, "Degraded")
	uitest.Settles(t, tt, "rows arrive")
	made := tt.Stats().Made
	change(tt, list, []Service{{"api", "API", Down, 0.95}, {"search", "Search", Operational, 0.97}})
	uitest.Find(t, tt, "95.00%")
	uitest.Find(t, tt, "Down")
	uitest.Find(t, tt, "Operational")
	if n := tt.Stats().Made - made; n != 0 {
		t.Errorf("a new state made %d nodes", n)
	}
	const text = "feedback: ServiceStatus needs distinct names and known states"
	panics(t, text, func() { ServiceStatus([]Service{{"a", "A", 7, 1}}, ServiceStatusOptions{}) })
	panics(t, text, func() { ServiceStatus([]Service{{"a", "A", 0, 1}, {"b", "A", 0, 1}}, ServiceStatusOptions{}) })
	panics(t, "feedback: ServiceStatus duplicate key a (keys must be unique)", func() {
		ServiceStatus([]Service{{"a", "A", 0, 1}, {"a", "B", 0, 1}}, ServiceStatusOptions{})
	})
	panics(t, "feedback: ServiceStatus needs services", func() { ServiceStatus([]Service{}, ServiceStatusOptions{}) })
}

func TestAnnouncementBar(t *testing.T) {
	turns := 0
	tt := uitest.Open(t, func() {
		AnnouncementBar([]string{"Free shipping", "New colors"}, AnnouncementBarOptions{Every: time.Second}).
			OnChange(func() { turns++ })
	}, 400, 80)
	uitest.Find(t, tt, "Free shipping")
	tt.Advance(1100 * time.Millisecond)
	uitest.Find(t, tt, "New colors")
	tt.Advance(time.Second)
	uitest.Find(t, tt, "Free shipping")
	if turns != 2 {
		t.Errorf("rotations reported %d, want 2", turns)
	}
	if tt.Timers() == 0 {
		t.Error("rotation stopped")
	}
	panics(t, "feedback: AnnouncementBar needs messages", func() { AnnouncementBar(nil, AnnouncementBarOptions{}) })
	panics(t, "feedback: AnnouncementBar messages need text", func() { AnnouncementBar([]string{""}, AnnouncementBarOptions{}) })
	panics(t, "feedback: AnnouncementBar needs a positive Every", func() {
		AnnouncementBar([]string{"x"}, AnnouncementBarOptions{Every: -1})
	})
}

func TestUndoToast(t *testing.T) {
	open, undos, changes, seen := ui.NewSignal(true), 0, 0, 0
	tt := uitest.Open(t, func() {
		UndoToast("Message deleted", open, func() { undos++ }, UndoToastOptions{For: 2 * time.Second}).
			OnChange(func() { changes, seen = changes+1, undos })
	}, 500, 200)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Undo")
	if open.Peek() || undos != 1 || changes != 1 {
		t.Fatalf("open %v undos %d changes %d", open.Peek(), undos, changes)
	}
	if seen != 1 {
		t.Error("OnChange ran before onUndo")
	}
	change(tt, open, true)
	tt.Advance(1500 * time.Millisecond)
	if !open.Peek() {
		t.Error("the time of the closed toast ended the new one")
	}
	tt.Advance(time.Second)
	if open.Peek() || undos != 1 || changes != 2 {
		t.Errorf("not expired: open %v undos %d changes %d", open.Peek(), undos, changes)
	}
	change(tt, open, true)
	uitest.Click(t, tt, "Close")
	if open.Peek() || undos != 1 || changes != 3 {
		t.Errorf("not closed: open %v undos %d changes %d", open.Peek(), undos, changes)
	}
	uitest.Cues(t, before, sound.Tap, sound.Close)
	uitest.Rests(t, tt, "exit")
	if n := tt.Timers(); n != 0 || tt.HasText("Message deleted") {
		t.Errorf("%d timers and %q once closed", n, tt.Texts())
	}
	panics(t, "feedback: UndoToast needs a message, open state and a positive For", func() {
		UndoToast("x", open, func() {}, UndoToastOptions{For: -1})
	})
}

func TestUnlockToast(t *testing.T) {
	open := ui.NewSignal(true)
	before := uitest.Baseline()
	tt := uitest.Open(t, func() { UnlockToast("First streak", "Seven days in a row.", open) }, 500, 200)
	uitest.Find(t, tt, "First streak")
	uitest.Settles(t, tt, "shine")
	tt.Frame()
	uitest.Cues(t, before, sound.Success)
	change(tt, open, false)
	uitest.Settles(t, tt, "exit")
	if tt.HasText("First streak") {
		t.Error("toast still shown")
	}
	panics(t, "feedback: UnlockToast needs a title and open state", func() { UnlockToast("x", "", nil) })
}

func TestBatteryBoltOverFill(t *testing.T) {
	tt := uitest.Open(t, func() { Battery("Battery", 1, true) }, 200, 100)
	tt.Advance(2 * time.Second)
	r := uitest.Find(t, tt, "Battery")
	img, dark := tt.Image(), 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); int(p.R)+int(p.G)+int(p.B) < 200 {
				dark++
			}
		}
	}
	if dark < 30 {
		t.Errorf("the bolt is hidden under a full fill: %d dark pixels", dark)
	}
	accent := ui.LightTheme().Accent
	if spill := count(tt, ui.Rect{W: 200, H: 100}, accent) - count(tt, r, accent); spill > 0 {
		t.Errorf("the fill spills past the battery: %d pixels", spill)
	}
}
