package display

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

func TestBadge(t *testing.T) {
	th := ui.LightTheme()
	faces := map[BadgeVariant]s.Color{BadgeNeutral: th.Surface, BadgeAccent: th.Accent, BadgeSuccess: th.Success,
		BadgeWarning: th.Warning, BadgeDanger: th.Danger}
	ran := 0
	for variant, face := range faces {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			ran++
			text := ui.NewSignal("Live")
			tt := uitest.Open(t, func() { Badge(text, BadgeOptions{Variant: variant}) }, 300, 200)
			uitest.Settles(t, tt, "Badge")
			r := uitest.Find(t, tt, "Live")
			if !near(tt.Image(), int(r.X)-4, int(r.Y+r.H/2), face) {
				t.Errorf("variant %d is not filled with %v", variant, face)
			}
			change(tt, text, "Ended")
			shows(t, tt, "Ended")
		})
	}
	if ran == 0 {
		t.Error("ran no variant")
	}
	for _, bad := range []BadgeVariant{-1, 9} {
		refuses(t, "display: Badge variant out of range", func() { Badge("Live", BadgeOptions{Variant: bad}) })
	}
}

func TestDotBadge(t *testing.T) {
	for _, tc := range []struct {
		color, want s.Color
	}{{s.Color{}, ui.LightTheme().Accent}, {s.Color{R: 9, A: 255}, ui.LightTheme().Accent}, {orange, orange}} {
		tt := uitest.Open(t, uitest.Padded(func() {
			DotBadge(DotBadgeOptions{Color: tc.color}, func() { ui.Text("Inbox") })
		}), 300, 200)
		uitest.Settles(t, tt, "DotBadge")
		r := uitest.Find(t, tt, "Inbox")
		// The dot is 8 wide and 3 past the corner.
		if !near(tt.Image(), int(r.X+r.W)-1, int(r.Y)+1, tc.want) {
			t.Errorf("no dot in %v at the corner of %v", tc.want, r)
		}
	}
}

func TestCountBadge(t *testing.T) {
	const bad = "display: CountBadge count must be non-negative"
	count := ui.NewSignal(2)
	tt := uitest.Open(t, uitest.Padded(func() { CountBadge(count.Get, func() { ui.Text("Inbox") }) }), 300, 200)
	uitest.Rests(t, tt, "CountBadge")
	shows(t, tt, "Inbox", "2")
	change(tt, count, 99)
	uitest.Settles(t, tt, "CountBadge")
	shows(t, tt, "99")
	change(tt, count, 120)
	uitest.Settles(t, tt, "CountBadge")
	shows(t, tt, "99+")
	later(t, bad, count, -1, 3)
	refuses(t, bad, func() { CountBadge(fixed(-1), func() {}) })
}

func TestStatusBadge(t *testing.T) {
	text, live, th := ui.NewSignal("Deploy"), ui.NewSignal(false), ui.LightTheme()
	tt := uitest.Open(t, func() { StatusBadge(text, live) }, 300, 200)
	uitest.Find(t, tt, "Deploy")
	if tt.Animating() || painted(tt, all, th.TextMuted) < 30 {
		t.Error("the offline dot moves or is not muted")
	}
	change(tt, live, true)
	if !tt.Animating() {
		t.Error("live dot did not pulse")
	}
	faint := painted(tt, all, th.Success)
	// Short of the 1200 at which the pulse starts over.
	tt.Advance(1160 * time.Millisecond)
	if full := painted(tt, all, th.Success); faint != 0 || full < 30 {
		t.Errorf("pulse shows %d then %d full green pixels", faint, full)
	}
	change(tt, live, false)
	uitest.Rests(t, tt, "offline dot")
	change(tt, text, "Deployed")
	shows(t, tt, "Deployed")
}

func TestStatusBadgePulsesUnderReduceMotion(t *testing.T) {
	green := ui.LightTheme().Success
	tt := ui.NewTesterWith(func() { StatusBadge("Deploy", true) }, 300, 200, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(tt.Close)
	faint := painted(tt, all, green)
	tt.Advance(1160 * time.Millisecond)
	if full := painted(tt, all, green); !tt.Animating() || faint != 0 || full < 30 {
		t.Errorf("animating %v, %d then %d full green pixels", tt.Animating(), faint, full)
	}
}

func TestTag(t *testing.T) {
	tt := uitest.Open(t, func() { Tag("Design", TagOptions{Icon: "tag"}) }, 300, 200)
	uitest.Settles(t, tt, "Tag")
	with := uitest.Find(t, tt, "Design")
	plain := uitest.Open(t, func() { Tag("Design", TagOptions{}) }, 300, 200)
	if without := uitest.Find(t, plain, "Design"); with.X-without.X != 20 {
		t.Errorf("text at %v with an icon, %v without, want 20 apart", with.X, without.X)
	}
}

func TestRemovableTag(t *testing.T) {
	visible, changed := ui.NewSignal(true), 0
	tt := uitest.Open(t, func() { RemovableTag("Docs", visible).OnChange(func() { changed++ }) }, 300, 200)
	uitest.Rests(t, tt, "RemovableTag")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Remove Docs")
	uitest.Settles(t, tt, "RemovableTag exit")
	if visible.Peek() || changed != 1 || tt.HasText("Docs") {
		t.Errorf("visible %v, changed %d, texts %q", visible.Peek(), changed, tt.Texts())
	}
	uitest.Cues(t, before, sound.Delete)
	change(tt, visible, true)
	uitest.Settles(t, tt, "RemovableTag back")
	shows(t, tt, "Docs")
	change(tt, visible, false)
	uitest.Settles(t, tt, "RemovableTag hidden from outside")
	if tt.HasText("Docs") || changed != 1 {
		t.Errorf("changed %d, texts %q", changed, tt.Texts())
	}
	uitest.Cues(t, before, sound.Delete)
	refuses(t, "display: RemovableTag needs visibility", func() { RemovableTag("Docs", nil) })
}

func TestChip(t *testing.T) {
	const bad = "display: Chip needs an avatar"
	photo := ui.NewSignal(picture)
	tt := uitest.Open(t, uitest.Padded(func() { Chip("Ada", photo.Get) }), 300, 200)
	uitest.Rests(t, tt, "Chip")
	r := uitest.Find(t, tt, "Ada")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	uitest.Settles(t, tt, "Chip hover")
	if up := r.Y - uitest.Find(t, tt, "Ada").Y; up != 2 {
		t.Errorf("hover lifts the chip by %v, want 2", up)
	}
	change(tt, photo, other)
	uitest.Settles(t, tt, "Chip photo")
	if painted(tt, all, orange) < 100 || painted(tt, all, violet) > 0 {
		t.Error("the new photo does not show")
	}
	later(t, bad, photo, nil, picture)
	refuses(t, bad, func() { Chip("Ada", nil) })
	refuses(t, bad, func() { Chip("Ada", fixed[*ui.Bitmap](nil)) })
}

func TestAvatar(t *testing.T) {
	const bad = "display: initials need a name"
	name := ui.NewSignal("Crychic UI")
	tt := uitest.Open(t, func() { Avatar(name, nil) }, 300, 200)
	uitest.Settles(t, tt, "Avatar initials")
	shows(t, tt, "CU")
	change(tt, name, "ada")
	shows(t, tt, "A")
	later(t, bad, name, " ", "Ada")
	refuses(t, bad, func() { Avatar(" ", nil) })
}

func TestAvatarImage(t *testing.T) {
	tt := uitest.Open(t, func() { Avatar("Ada", testBitmap) }, 300, 200)
	uitest.Settles(t, tt, "Avatar image")
	if tt.HasText("A") {
		t.Error("image avatar still shows initials")
	}
	// A circle of 40 covers 1257 pixels.
	if n := painted(tt, all, violet); n < 1150 || n > 1260 {
		t.Errorf("photo covers %d pixels, want a circle of 40", n)
	}
}

func TestAvatarLateImage(t *testing.T) {
	name, image := ui.NewSignal("Ada"), ui.NewSignal[*ui.Bitmap](nil)
	tt := uitest.Open(t, func() { Avatar(name, image.Get) }, 300, 200)
	uitest.Rests(t, tt, "Avatar initials")
	shows(t, tt, "A")
	change(tt, image, picture)
	uitest.Settles(t, tt, "Avatar image fade")
	if tt.HasText("A") || painted(tt, all, violet) < 1150 {
		t.Error("initials remain after the image arrived")
	}
	// Only initials need a name.
	change(tt, name, "")
	change(tt, name, "Bo")
	change(tt, image, nil)
	uitest.Settles(t, tt, "Avatar initials again")
	shows(t, tt, "B")
	if painted(tt, all, violet) > 0 {
		t.Error("the image remains after it went")
	}
}

func TestAvatarTakesTheCallersSize(t *testing.T) {
	tt := uitest.Open(t, func() { Avatar("Ada", testBitmap).Style(s.Size(20, 20)) }, 300, 200)
	uitest.Rests(t, tt, "Avatar")
	if n := painted(tt, all, violet); n < 270 || n > 320 {
		t.Errorf("photo covers %d pixels, want a circle of 20", n)
	}
}

func people(names ...string) []AvatarGroupItem {
	var out []AvatarGroupItem
	for _, n := range names {
		out = append(out, AvatarGroupItem{ID: "id-" + n, Name: n})
	}
	return out
}

func TestAvatarGroup(t *testing.T) {
	names := ui.NewSignalFunc(people("Ada Lovelace", "Grace Hopper", "Alan Turing", "Katherine Johnson"), nil)
	tt := uitest.Open(t, func() { AvatarGroup(names, AvatarGroupOptions{Max: 3}) }, 400, 200)
	uitest.Settles(t, tt, "AvatarGroup arrival")
	more := uitest.Find(t, tt, "+1")
	second := uitest.Find(t, tt, "GH")
	tt.MoveTo(ui.Point{X: second.X + second.W/2, Y: second.Y + second.H/2})
	uitest.Settles(t, tt, "AvatarGroup spread")
	// Three gaps go from -8 to 4.
	if got := uitest.Find(t, tt, "+1").X; got-more.X != 36 {
		t.Errorf("group spread %v to %v, want 36 further", more.X, got)
	}
	change(tt, names, people("Grace Hopper", "Alan Turing"))
	uitest.Rests(t, tt, "AvatarGroup shorter")
	if tt.HasText("+") || tt.HasText("AL") {
		t.Errorf("texts %q after two left", tt.Texts())
	}
	shows(t, tt, "GH", "AT")
	change(tt, names, nil)
	if len(tt.Texts()) != 0 {
		t.Errorf("texts %q in an emptied group", tt.Texts())
	}
	refuses(t, "display: AvatarGroup needs names", func() { AvatarGroup([]AvatarGroupItem{}, AvatarGroupOptions{}) })
	refuses(t, "display: AvatarGroup Max must be positive", func() { AvatarGroup(people("Ada"), AvatarGroupOptions{Max: -1}) })
}

func TestAvatarGroupMax(t *testing.T) {
	for limit, want := range map[int][]string{0: {"A", "B", "C", "+2"}, 2: {"A", "B", "+3"}, 5: {"A", "B", "C", "D", "E"}} {
		tt := uitest.Open(t, func() { AvatarGroup(people("Ada", "Bo", "Cy", "Di", "Ed"), AvatarGroupOptions{Max: limit}) }, 400, 200)
		uitest.Rests(t, tt, "AvatarGroup")
		if got := tt.Texts(); !slices.Equal(got, want) {
			t.Errorf("Max %d shows %q, want %q", limit, got, want)
		}
	}
}

func TestAvatarStatus(t *testing.T) {
	const bad = "display: AvatarStatus status out of range"
	th, status := ui.LightTheme(), ui.NewSignal(PresenceOffline)
	tt := uitest.Open(t, func() { AvatarStatus("Ada", testBitmap, status.Get) }, 300, 200)
	uitest.Settles(t, tt, "AvatarStatus arrival")
	for _, next := range []struct {
		status PresenceStatus
		color  s.Color
	}{{PresenceBusy, th.Danger}, {PresenceAway, th.Warning}, {PresenceOnline, th.Success}, {PresenceOffline, th.TextMuted}} {
		change(tt, status, next.status)
		uitest.Settles(t, tt, "AvatarStatus color")
		// The dot is 10 wide in the lower right corner.
		if !near(tt.Image(), 35, 35, next.color) {
			t.Errorf("status %d is not %v", next.status, next.color)
		}
	}
	later(t, bad, status, 9, PresenceAway)
	refuses(t, bad, func() { AvatarStatus("Ada", nil, fixed(PresenceStatus(9))) })
	refuses(t, bad, func() { AvatarStatus("Ada", nil, fixed(PresenceStatus(-1))) })
	name := ui.NewSignal("Ada")
	named := uitest.Open(t, func() { AvatarStatus(name, nil, status.Get) }, 300, 200)
	shows(t, named, "A")
	change(named, name, "Grace Hopper")
	shows(t, named, "GH")
}

func TestPersona(t *testing.T) {
	name, role := ui.NewSignal("Ada Lovelace"), ui.NewSignal("Engineer")
	tt := uitest.Open(t, func() { Persona(name, role, nil) }, 400, 200)
	uitest.Settles(t, tt, "Persona")
	shows(t, tt, "AL", "Ada Lovelace", "Engineer")
	change(tt, name, "Grace Hopper")
	change(tt, role, "Admiral")
	shows(t, tt, "GH", "Grace Hopper", "Admiral")
}
