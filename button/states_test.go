package button

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestLoadingButton(t *testing.T) {
	busy, clicks := ui.NewSignal(false), 0
	tt := show(t, func() { LoadingButton("Save", busy, counts(&clicks)) })
	cues := uitest.Baseline()
	uitest.Click(t, tt, "Save")
	if clicks != 1 {
		t.Fatal("idle click failed")
	}
	uitest.Cues(t, cues, sound.Tap)
	uitest.Rests(t, tt, "idle")
	idle := box(t, tt, "Save").W
	busy.Set(true)
	tt.Frame()
	tt.Advance(3 * time.Second)
	if !tt.Animating() {
		t.Error("the spinner stopped while busy")
	}
	if a := access(t, tt, "Save"); a.UnclippedBounds.W <= idle || !a.Busy {
		t.Errorf("width %v busy, %v idle, busy state %v", a.UnclippedBounds.W, idle, a.Busy)
	}
	tt.ClickAt(middle(box(t, tt, "Save")))
	if clicks != 1 {
		t.Error("a busy button ran its action")
	}
	uitest.Cues(t, cues, sound.Tap)
	busy.Set(false)
	uitest.Rests(t, tt, "idle again")
	if got := box(t, tt, "Save").W; got != idle {
		t.Errorf("width %v after work, %v before", got, idle)
	}
	uitest.Click(t, tt, "Save")
	if clicks != 2 {
		t.Error("the button stays off after work")
	}
}

func TestRefreshButton(t *testing.T) {
	refreshing, clicks := ui.NewSignal(false), 0
	tt := show(t, func() {
		RefreshButton("Refresh", refreshing, func() {
			clicks++
			refreshing.Set(true)
		})
	})
	cues := uitest.Baseline()
	uitest.Click(t, tt, "Refresh")
	tt.Advance(3 * time.Second)
	if clicks != 1 || !tt.Animating() {
		t.Error("refresh did not start its loop")
	}
	uitest.Cues(t, cues, sound.Tap)
	refreshing.Set(false)
	tt.Frame()
	uitest.Rests(t, tt, "refresh loop")
}

func TestSubmitButton(t *testing.T) {
	state, clicks := ui.NewSignal(SubmitIdle), 0
	tt := show(t, func() { SubmitButton("Submit", state.Get, counts(&clicks)) })
	cues := uitest.Baseline()
	uitest.Click(t, tt, "Submit")
	if clicks != 1 {
		t.Error("idle click failed")
	}
	uitest.Cues(t, cues)
	for _, next := range []SubmitState{SubmitSuccess, SubmitError} {
		uitest.Rests(t, tt, "before")
		state.Set(next)
		tt.Frame()
		uitest.Settles(t, tt, "Submit state")
	}
	uitest.Cues(t, cues, sound.Success, sound.Error)
	state.Set(SubmitLoading)
	tt.Frame()
	tt.Advance(3 * time.Second)
	if !tt.Animating() || !access(t, tt, "Submit").Busy {
		t.Error("loading does not spin, or is not read")
	}
	tt.ClickAt(middle(box(t, tt, "Submit")))
	if clicks != 1 {
		t.Error("a loading button ran its action")
	}
	state.Set(SubmitIdle)
	tt.Frame()
	uitest.Rests(t, tt, "idle again")
	uitest.Cues(t, cues, sound.Success, sound.Error)
}

// TestSubmitButtonStartsSilent makes one that is done already.
func TestSubmitButtonStartsSilent(t *testing.T) {
	cues := uitest.Baseline()
	show(t, func() { SubmitButton("Submit", func() SubmitState { return SubmitSuccess }, nothing) })
	uitest.Cues(t, cues)
}

func TestDownloadButton(t *testing.T) {
	progress, clicks := ui.NewSignal(0.0), 0
	tt := show(t, func() { DownloadButton("Download", progress, counts(&clicks)) })
	cues := uitest.Baseline()
	uitest.Click(t, tt, "Download")
	if clicks != 1 {
		t.Error("idle click failed")
	}
	uitest.Cues(t, cues)
	tt.MoveTo(at(290, 190))
	empty := rest(tt)
	progress.Set(0.5)
	tt.Frame()
	uitest.Settles(t, tt, "Download progress")
	half, r := tt.Image(), box(t, tt, "Download")
	left, right, y := int(r.X+r.W*0.25), int(r.X+r.W*0.75), int(r.Y+4)
	if half.RGBAAt(left, y) == empty.RGBAAt(left, y) || half.RGBAAt(right, y) != empty.RGBAAt(right, y) {
		t.Error("half of the progress does not fill the left half")
	}
	uitest.Cues(t, cues)
	progress.Set(1)
	tt.Frame()
	uitest.Settles(t, tt, "Download done")
	uitest.Cues(t, cues, sound.Success)
	if got := box(t, tt, "Download").W; got >= r.W {
		t.Error("the label stays beside the check")
	}
}

func TestUploadButton(t *testing.T) {
	path, progress, changed, clicks := ui.NewSignal(""), ui.NewSignal(0.0), 0, 0
	tt := show(t, func() { heard(&changed, UploadButton("Upload", path, progress, counts(&clicks))) })
	cues := uitest.Baseline()
	uitest.Click(t, tt, "Upload")
	if clicks != 1 || changed != 0 {
		t.Errorf("clicks %d, changed %d", clicks, changed)
	}
	if !tt.DropFiles(middle(box(t, tt, "Upload")), "a.txt", "b.txt") {
		t.Fatal("the button takes no files")
	}
	if path.Peek() != "a.txt" || changed != 1 {
		t.Errorf("path %q, changed %d", path.Peek(), changed)
	}
	uitest.Cues(t, cues, sound.Drop)
	tt.DropFiles(middle(box(t, tt, "Upload")), "a.txt")
	if changed != 1 {
		t.Error("the same path was reported as an edit")
	}
	path.Set("c.txt")
	tt.Frame()
	if changed != 1 {
		t.Error("an outside change was reported as an edit")
	}
	progress.Set(1)
	tt.Frame()
	uitest.Settles(t, tt, "Upload done")
	uitest.Cues(t, cues, sound.Drop, sound.Drop, sound.Success)
}

func TestConfirmButton(t *testing.T) {
	confirmed := 0
	tt := show(t, func() { ConfirmButton("Delete", counts(&confirmed), ConfirmButtonOptions{}) })
	cues := uitest.Baseline()
	uitest.Click(t, tt, "Delete")
	if !tt.HasText("Sure?") || !has(tt, "Sure?") || confirmed != 0 {
		t.Error("first click did not arm")
	}
	uitest.Cues(t, cues, sound.Warning)
	// The first wait would end within the second.
	tt.Advance(time.Second)
	uitest.Click(t, tt, "Sure?")
	if confirmed != 1 || !tt.HasText("Delete") {
		t.Error("second click did not confirm")
	}
	uitest.Cues(t, cues, sound.Warning, sound.Delete)
	uitest.Click(t, tt, "Delete")
	tt.Advance(2900 * time.Millisecond)
	if !tt.HasText("Sure?") {
		t.Error("the button disarmed too early")
	}
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Delete") || confirmed != 1 {
		t.Error("armed button did not time out")
	}
	uitest.Cues(t, cues, sound.Warning, sound.Delete, sound.Warning)
}

// TestNewLabelsShowWhole finds the final width after 200 ms.
func TestNewLabelsShowWhole(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		from, to string
		view     func()
	}{
		{"Follow", "Following", func() { FollowButton(ui.NewSignal(false), FollowButtonOptions{}) }},
		{"Delete", "Really delete it?", func() { ConfirmButton("Delete", nothing, ConfirmButtonOptions{Prompt: "Really delete it?"}) }},
	} {
		ran++
		tt := show(t, tc.view)
		uitest.Click(t, tt, tc.from)
		tt.Advance(20 * time.Millisecond)
		growing := box(t, tt, tc.to).W
		tt.Advance(200 * time.Millisecond)
		var widths []float32
		for range 60 {
			widths = append(widths, box(t, tt, tc.to).W)
			tt.Frame()
		}
		final := widths[len(widths)-1]
		if growing >= final {
			t.Errorf("%s: %v wide at once, %v at the end", tc.to, growing, final)
		}
		if least := slices.Min(widths); least < final {
			t.Errorf("%s: cut at a width of %v, needs %v", tc.to, least, final)
		}
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestHoldButton(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		done := 0
		tt := show(t, func() { HoldButton("Hold", counts(&done), HoldButtonOptions{Duration: 100 * time.Millisecond}) })
		tt.SetPreferences(ui.Preferences{ReduceMotion: reduced})
		p := middle(box(t, tt, "Hold"))
		cues := uitest.Baseline()
		for i := range 2 {
			tt.Press(p, 0)
			tt.Advance(50 * time.Millisecond)
			if done != i {
				t.Fatalf("reduced %v: completed before its duration", reduced)
			}
			tt.Advance(60 * time.Millisecond)
			if done != i+1 {
				t.Errorf("reduced %v: %d completed after hold %d", reduced, done, i+1)
			}
			tt.Advance(300 * time.Millisecond)
			tt.Release(p)
			tt.Advance(150 * time.Millisecond)
		}
		if done != 2 {
			t.Errorf("reduced %v: one hold completed twice", reduced)
		}
		uitest.Cues(t, cues, sound.Success, sound.Success)
	}
}

func TestHoldButtonFills(t *testing.T) {
	tt := show(t, func() { HoldButton("Hold", nothing, HoldButtonOptions{}) })
	r, before := box(t, tt, "Hold"), tt.Image()
	tt.Press(middle(r), 0)
	tt.Advance(500 * time.Millisecond)
	img, left, right, y := tt.Image(), int(r.X+r.W*0.25), int(r.X+r.W*0.75), int(r.Y+4)
	if img.RGBAAt(left, y) == before.RGBAAt(left, y) || img.RGBAAt(right, y) != before.RGBAAt(right, y) {
		t.Error("half of the hold does not fill the left half")
	}
	tt.Release(middle(r))
}

// TestHoldButtonNeedsTheWholeHold lets go, then slides off.
func TestHoldButtonNeedsTheWholeHold(t *testing.T) {
	done := 0
	tt := show(t, func() { HoldButton("Hold", counts(&done), HoldButtonOptions{Duration: 100 * time.Millisecond}) })
	p, away := middle(box(t, tt, "Hold")), at(290, 190)
	tt.Press(p, 0)
	tt.Advance(60 * time.Millisecond)
	tt.Release(p)
	tt.Advance(time.Second)
	tt.Press(p, 0)
	tt.Advance(60 * time.Millisecond)
	tt.MoveTo(away)
	tt.Advance(time.Second)
	if done != 0 {
		t.Fatalf("%d completed without a whole hold", done)
	}
	tt.MoveTo(p)
	tt.Advance(60 * time.Millisecond)
	if done != 0 {
		t.Error("a return did not start over")
	}
	tt.Advance(60 * time.Millisecond)
	if done != 1 {
		t.Error("a hold after a return did not complete")
	}
	tt.Release(p)
}

func TestCopyButton(t *testing.T) {
	text, copied := ui.NewSignal("copy me"), 0
	tt := show(t, func() { CopyButton("Copy", text, CopyButtonOptions{OnCopy: counts(&copied)}) })
	uitest.Click(t, tt, "Copy")
	tt.Advance(1900 * time.Millisecond)
	checked := tt.Image()
	tt.Advance(3 * time.Second)
	if same(checked, tt.Image()) {
		t.Error("the check does not give way to the copy icon")
	}
	if tt.Clipboard() != "copy me" || copied != 1 {
		t.Errorf("clipboard %q, copied %d", tt.Clipboard(), copied)
	}
	text.Set("newer")
	cues := uitest.Baseline()
	uitest.Click(t, tt, "Copy")
	if tt.Clipboard() != "newer" || copied != 2 {
		t.Errorf("clipboard %q, copied %d", tt.Clipboard(), copied)
	}
	uitest.Cues(t, cues, sound.Pop)
	tt.Advance(1500 * time.Millisecond)
	uitest.Click(t, tt, "Copy")
	tt.Advance(1500 * time.Millisecond)
	if !same(checked, tt.Image()) {
		t.Error("the first copy's timer takes the second's check")
	}
}

func TestUndoButtonDrains(t *testing.T) {
	tt := show(t, func() { UndoButton("Undo", nothing, UndoButtonOptions{}) })
	if n := moves(tt); n != 10 {
		t.Errorf("the ring moves in %d of 10 steps", n)
	}
}

func TestUndoButton(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		undone, committed := 0, 0
		tt := show(t, func() {
			UndoButton("Undo", counts(&undone), UndoButtonOptions{Duration: 100 * time.Millisecond, OnCommit: counts(&committed)})
		})
		tt.SetPreferences(ui.Preferences{ReduceMotion: reduced})
		cues := uitest.Baseline()
		tt.Advance(50 * time.Millisecond)
		if committed != 0 {
			t.Fatalf("reduced %v: committed before its duration", reduced)
		}
		tt.Advance(60 * time.Millisecond)
		if committed != 1 || !access(t, tt, "Undo").Disabled {
			t.Errorf("reduced %v: committed %d", reduced, committed)
		}
		bright := tt.Image()
		tt.ClickAt(middle(box(t, tt, "Undo")))
		uitest.Rests(t, tt, "committed")
		if x, y := int(box(t, tt, "Undo").W/2), 4; !near(tt.Image(), x, y, ui.LightTheme().Surface.Mix(ui.LightTheme().Background, 0.5)) {
			t.Errorf("committed look %v, %v before", tt.Image().RGBAAt(x, y), bright.RGBAAt(x, y))
		}
		if undone != 0 || committed != 1 {
			t.Errorf("reduced %v: undone %d after the commit", reduced, undone)
		}
		uitest.Cues(t, cues)
	}
}

func TestUndoButtonUndoes(t *testing.T) {
	undone, committed := 0, 0
	tt := show(t, func() { UndoButton("Undo", counts(&undone), UndoButtonOptions{OnCommit: counts(&committed)}) })
	cues := uitest.Baseline()
	tt.Advance(2900 * time.Millisecond)
	uitest.Click(t, tt, "Undo")
	tt.ClickAt(middle(box(t, tt, "Undo")))
	tt.Advance(3 * time.Second)
	if undone != 1 || committed != 0 {
		t.Errorf("undone %d, committed %d", undone, committed)
	}
	uitest.Cues(t, cues, sound.Close)
	uitest.Rests(t, tt, "undone")
}

// TestTimersEndWithTheButton removes buttons that still wait.
func TestTimersEndWithTheButton(t *testing.T) {
	ran := 0
	shown := ui.NewSignal(true)
	tt := show(t, func() {
		ui.Show(shown, func() {
			ui.Column().Children(func() {
				UndoButton("Undo", nothing, UndoButtonOptions{OnCommit: counts(&ran)})
				ConfirmButton("Delete", counts(&ran), ConfirmButtonOptions{})
				CopyButton("Copy", "text", CopyButtonOptions{})
				HoldButton("Hold", counts(&ran), HoldButtonOptions{})
			})
		})
	})
	uitest.Click(t, tt, "Delete")
	uitest.Click(t, tt, "Copy")
	tt.Press(middle(box(t, tt, "Hold")), 0)
	if n := tt.Timers(); n < 4 {
		t.Fatalf("%d timers wait, want 4", n)
	}
	shown.Set(false)
	tt.Frame()
	if n := tt.Timers(); n != 0 {
		t.Errorf("%d timers outlive their buttons", n)
	}
	tt.Advance(5 * time.Second)
	if ran != 0 {
		t.Errorf("%d actions ran after removal", ran)
	}
}

// TestIdleLooks finds half the opacity while busy or disabled.
func TestIdleLooks(t *testing.T) {
	ran := 0
	for name, build := range map[string]func(off *ui.Signal[bool]) ui.Element{
		"LoadingButton": func(off *ui.Signal[bool]) ui.Element { return LoadingButton("Go", off, nothing) },
		"SubmitButton": func(off *ui.Signal[bool]) ui.Element {
			return SubmitButton("Go", func() SubmitState { return SubmitState(unit(off.Get())) }, nothing)
		},
	} {
		ran++
		off, disabled := ui.NewSignal(false), ui.NewSignal(false)
		tt := show(t, func() { build(off).Disabled(disabled) })
		theme := ui.LightTheme()
		faint := theme.Surface.Mix(theme.Background, 0.5)
		x, y := int(box(t, tt, "Go").X+box(t, tt, "Go").W/2), 4
		check := func(what string, want s.Color) {
			t.Helper()
			if img := rest(tt); !near(img, x, y, want) {
				t.Errorf("%s %s: %v, want %v", name, what, img.RGBAAt(x, y), want)
			}
		}
		check("idle", theme.Surface)
		off.Set(true)
		check("busy", faint)
		disabled.Set(true)
		check("busy and disabled", faint)
		off.Set(false)
		check("disabled", faint)
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}
