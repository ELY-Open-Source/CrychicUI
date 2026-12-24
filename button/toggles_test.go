package button

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestToggles holds every button bound to one bool.
func TestToggles(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name, label string
		loops       bool
		build       func(on *ui.Signal[bool]) ui.Element
	}{
		{"ToggleButton", "Bold", false, func(on *ui.Signal[bool]) ui.Element { return ToggleButton("Bold", on) }},
		{"ChipButton", "Active", false, func(on *ui.Signal[bool]) ui.Element { return ChipButton("Active", on) }},
		{"StarButton", "Star", false, func(on *ui.Signal[bool]) ui.Element { return StarButton(on, StarButtonOptions{}) }},
		{"ThemeToggle", "Toggle theme", false, func(on *ui.Signal[bool]) ui.Element { return ThemeToggle(on, ThemeToggleOptions{}) }},
		{"VoiceButton", "Voice", true, func(on *ui.Signal[bool]) ui.Element { return VoiceButton(on, VoiceButtonOptions{}) }},
		{"PlayButton", "Play", false, func(on *ui.Signal[bool]) ui.Element { return PlayButton(on, PlayButtonOptions{}) }},
		{"ExpandButton", "Expand", false, func(on *ui.Signal[bool]) ui.Element { return ExpandButton(on, ExpandButtonOptions{}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			on, changed := ui.NewSignal(false), 0
			tt := show(t, func() { heard(&changed, tc.build(on)) })
			off := rest(tt)
			cues := uitest.Baseline()
			uitest.Click(t, tt, tc.label)
			if !on.Peek() || changed != 1 {
				t.Errorf("on %v, changed %d after a click", on.Peek(), changed)
			}
			uitest.Cues(t, cues, sound.Toggle)
			if tc.loops {
				tt.Advance(3 * time.Second)
				if !tt.Animating() {
					t.Error("active rings did not loop")
				}
			} else {
				uitest.Settles(t, tt, tc.name)
			}
			uitest.Click(t, tt, tc.label)
			uitest.Settles(t, tt, tc.name+" off")
			if on.Peek() || changed != 2 {
				t.Errorf("on %v, changed %d after two clicks", on.Peek(), changed)
			}
			uitest.Cues(t, cues, sound.Toggle, sound.Toggle)
			tt.MoveTo(at(290, 190))
			if !same(rest(tt), off) {
				t.Error("two clicks do not lead back to the first look")
			}
			on.Set(true)
			tt.Frame()
			tt.Advance(2100 * time.Millisecond)
			if same(tt.Image(), off) {
				t.Error("an outside change shows nothing")
			}
			if changed != 2 {
				t.Error("an outside change was reported as an edit")
			}
			uitest.Cues(t, cues, sound.Toggle, sound.Toggle)
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestToggleStatesAreRead(t *testing.T) {
	on := ui.NewSignal(true)
	tt := show(t, func() {
		ui.Column().Children(func() {
			ToggleButton("Bold", on)
			ChipButton("Active", on)
			StarButton(on, StarButtonOptions{Label: "Keep"})
			ExpandButton(on, ExpandButtonOptions{Label: "Details"})
		})
	})
	for _, want := range []bool{true, false} {
		on.Set(want)
		tt.Frame()
		for _, name := range []string{"Bold", "Active", "Keep"} {
			if tt.Checked(name) != want {
				t.Errorf("%s checked %v, want %v", name, !want, want)
			}
		}
		if got := access(t, tt, "Details").Expanded; got != want {
			t.Errorf("Details expanded %v, want %v", got, want)
		}
	}
}

func TestFollowButton(t *testing.T) {
	following, changed := ui.NewSignal(false), 0
	tt := show(t, func() { heard(&changed, FollowButton(following, FollowButtonOptions{})) })
	uitest.Rests(t, tt, "arrival")
	idle := box(t, tt, "Follow").W
	cues := uitest.Baseline()
	uitest.Click(t, tt, "Follow")
	uitest.Settles(t, tt, "FollowButton")
	if wide := box(t, tt, "Following").W; wide <= idle {
		t.Errorf("width %v following, %v before", wide, idle)
	}
	if !following.Peek() || changed != 1 || !tt.HasExactText("Following") {
		t.Errorf("following %v, changed %d", following.Peek(), changed)
	}
	uitest.Cues(t, cues, sound.Toggle)
	uitest.Click(t, tt, "Following")
	if following.Peek() || changed != 2 {
		t.Error("unfollow failed")
	}
	following.Set(true)
	rest(tt)
	if !tt.HasExactText("Following") || changed != 2 {
		t.Errorf("outside change: %q, changed %d", tt.Texts(), changed)
	}
}

func TestLikeButton(t *testing.T) {
	liked, likes, changed := ui.NewSignal(false), ui.NewSignal(4), 0
	tt := show(t, func() { heard(&changed, LikeButton(liked, likes, LikeButtonOptions{})) })
	cues := uitest.Baseline()
	uitest.Click(t, tt, "Like")
	uitest.Settles(t, tt, "LikeButton burst")
	if !liked.Peek() || likes.Peek() != 5 || changed != 1 {
		t.Errorf("liked %v, likes %d, changed %d", liked.Peek(), likes.Peek(), changed)
	}
	uitest.Cues(t, cues, sound.Pop)
	uitest.Click(t, tt, "Like")
	if liked.Peek() || likes.Peek() != 4 || changed != 2 {
		t.Errorf("liked %v, likes %d, changed %d after unlike", liked.Peek(), likes.Peek(), changed)
	}
	before := rest(tt)
	liked.Set(true)
	if same(rest(tt), before) {
		t.Error("an outside like shows nothing")
	}
	likes.Set(17)
	rest(tt)
	if !tt.HasText("17") || changed != 2 {
		t.Errorf("outside count: %q, changed %d", tt.Texts(), changed)
	}
}

func TestCounterButton(t *testing.T) {
	n, changed := ui.NewSignal(2), 0
	tt := show(t, func() { heard(&changed, CounterButton("Notifications", n)) })
	cues := uitest.Baseline()
	uitest.Click(t, tt, "Notifications")
	uitest.Settles(t, tt, "CounterButton")
	if n.Peek() != 3 || changed != 1 || !tt.HasText("3") {
		t.Errorf("count %d, changed %d, shows %q", n.Peek(), changed, tt.Texts())
	}
	uitest.Cues(t, cues, sound.Tick)
	n.Set(12)
	rest(tt)
	if !tt.HasText("12") || changed != 1 {
		t.Errorf("outside change: %q, changed %d", tt.Texts(), changed)
	}
}

func TestSortButton(t *testing.T) {
	direction, changed := ui.NewSignal(SortNone), 0
	tt := show(t, func() { heard(&changed, SortButton("Sort", direction)) })
	cues := uitest.Baseline()
	for i, want := range []SortDirection{SortAscending, SortDescending, SortNone} {
		uitest.Click(t, tt, "Sort")
		if direction.Peek() != want || changed != i+1 {
			t.Fatalf("direction %v, changed %d, want %v", direction.Peek(), changed, want)
		}
		uitest.Settles(t, tt, "SortButton")
	}
	uitest.Cues(t, cues, sound.Tick, sound.Tick, sound.Tick)
	none := rest(tt)
	direction.Set(SortAscending)
	up := rest(tt)
	direction.Set(SortDescending)
	down := rest(tt)
	if same(none, up) || same(up, down) || same(none, down) {
		t.Error("two directions look alike")
	}
	if changed != 3 {
		t.Error("an outside change was reported as an edit")
	}
}

func TestButtonGroup(t *testing.T) {
	selected, changed := ui.NewSignal("id-A"), 0
	tt := show(t, func() { heard(&changed, ButtonGroup(items("A", "B", "C"), selected)) })
	cues := uitest.Baseline()
	uitest.Click(t, tt, "B")
	if selected.Peek() != "id-B" || changed != 1 || !tt.Checked("B") || tt.Checked("A") {
		t.Errorf("selected %q, changed %d", selected.Peek(), changed)
	}
	uitest.Cues(t, cues, sound.Tap)
	uitest.Click(t, tt, "B")
	if selected.Peek() != "id-B" || changed != 1 {
		t.Error("a click on the chosen button was an edit")
	}
	selected.Set("id-C")
	tt.Frame()
	if !tt.Checked("C") || tt.Checked("B") || changed != 1 {
		t.Error("an outside change is not shown, or was reported")
	}
	a, b := box(t, tt, "A"), box(t, tt, "B")
	if a.X+a.W != b.X || a.Y != b.Y {
		t.Errorf("A at %v and B at %v do not join", a, b)
	}
}

// TestJoinedCorners finds round ends and square seams.
func TestJoinedCorners(t *testing.T) {
	back := ui.LightTheme().Background
	tt := show(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() { SplitButton("Publish", items("Draft"), ui.NewSignal(""), nothing) })
	})
	img := rest(tt)
	l, r := box(t, tt, "Publish"), box(t, tt, "Publish menu")
	corner := func(x, y float32) bool { return near(img, int(x), int(y), back) }
	if !corner(l.X, l.Y) || !corner(r.X+r.W-1, r.Y) {
		t.Error("an outer corner is square")
	}
	if corner(l.X+l.W-1, l.Y) || corner(r.X, r.Y) {
		t.Error("an inner corner is round")
	}
	if l.H != r.H {
		t.Errorf("heights %v and %v differ", l.H, r.H)
	}
}
