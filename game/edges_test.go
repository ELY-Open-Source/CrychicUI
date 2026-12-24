package game

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestLobbySeatKeyName(t *testing.T) {
	ui.Render(func() {
		Lobby([]Seat{{ID: "game.emptySeat:1", Name: "game.emptySeat:1", Host: true}}, 2, LobbyOptions{})
	}, 400, 400, 1)
}

func TestChessClockKeepsUsedTime(t *testing.T) {
	left, turn := ui.NewSignal([2]time.Duration{5 * time.Minute, 5 * time.Minute}), ui.NewSignal(0)
	var born time.Time
	tt := start(t, func() {
		born = ui.Current().Now()
		ChessClock(left, turn, ChessClockOptions{})
	}, 420, 300)
	// Advance ends a 16 ms frame past its time.
	tt.Advance(10*time.Second - tt.Now().Sub(born) - 16*time.Millisecond)
	turn.Set(-1)
	tt.Frame()
	if left.Peek()[0] != 4*time.Minute+50*time.Second || !tt.HasExactText("4:50") {
		t.Errorf("paused by the caller: %v, %q", left.Peek()[0], tt.Texts())
	}
}

func TestSpinWheelFollowsPick(t *testing.T) {
	all := func(names ...string) (out []WheelSlice) {
		for _, n := range names {
			out = append(out, WheelSlice{ID: n, Text: n})
		}
		return out
	}
	wheel, picked := list(all("Gold", "Silver", "Bronze", "Iron")...), ui.NewSignal("Gold")
	tt := open(t, func() { SpinWheel(wheel, picked, SpinWheelOptions{}) }, 400, 500)
	top := func(when, want string) {
		t.Helper()
		uitest.Rests(t, tt, when)
		top, at := "", float32(math.Inf(1))
		for _, w := range wheel.Peek() {
			if r := uitest.Find(t, tt, w.Text); r.Y < at {
				top, at = w.Text, r.Y
			}
		}
		if top != want {
			t.Errorf("%s %s sits under the pointer, want %s", when, top, want)
		}
	}
	before := uitest.Baseline()
	picked.Set("Bronze")
	top("after a new pick", "Bronze")
	wheel.Set(all("Gold", "Silver", "Bronze", "Iron", "Potion", "Sword"))
	picked.Set("Silver")
	top("after two more slices", "Silver")
	wheel.Set(all("Gold", "Silver", "Bronze", "Iron"))
	top("with the pick kept and the count changed", "Silver")
	uitest.Cues(t, before)
}

func TestStatPointsRefundCap(t *testing.T) {
	stats, points := list(Stat{ID: "str", Name: "Strength", Value: 5}), ui.NewSignal(1)
	tt := open(t, func() { StatPoints(stats, points, StatPointsOptions{}) }, 400, 300)
	uitest.Click(t, tt, "Raise Strength")
	points.Set(math.MaxInt)
	tt.Frame()
	tryClick(tt, "Lower Strength")
	if points.Peek() != math.MaxInt || stats.Peek()[0].Value != 6 {
		t.Errorf("refund past MaxInt: points %d, value %d", points.Peek(), stats.Peek()[0].Value)
	}
}

func TestTurnTimerHugeTurn(t *testing.T) {
	total := time.Duration(math.MaxInt64)
	before := uitest.Baseline()
	tt := start(t, func() {
		end := ui.Current().Now().Add(total)
		TurnTimer("Maya Chen", func() time.Time { return end }, total, TurnTimerOptions{})
	}, 400, 300)
	tt.Frame()
	if got := heard(before); slices.Contains(got, sound.Warning) {
		t.Errorf("a 292-year turn warned at once: %v", got)
	}
}

func TestSlotMachineSpinKeepsFocus(t *testing.T) {
	reels := ui.NewSignal([3]int{0, 0, 0})
	symbols := []string{"cherry", "citrus", "grape", "bell"}
	tt := open(t, func() { SlotMachine(symbols, reels, SlotMachineOptions{Rand: fixed(3)}) }, 400, 400)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	reels.Set([3]int{0, 1, 0})
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if reels.Peek() != [3]int{3, 3, 3} {
		t.Errorf("Space after the win notice left: reels %v", reels.Peek())
	}
	if !tt.Focused("Spin") {
		t.Error("the spin took the focus away")
	}
}

func TestPlayingCardInterruptAndStill(t *testing.T) {
	up := ui.NewSignal(false)
	tt := start(t, func() { PlayingCard(Card{Rank: "Q", Suit: SuitHearts}, up, PlayingCardOptions{}) }, 300, 300)
	uitest.Click(t, tt, "Face-down card")
	tt.Advance(flipTime)
	uitest.Click(t, tt, "Q of hearts")
	for range 6 {
		if tt.HasExactText("Q") {
			t.Fatal("a flip turned back before edge-on showed the face")
		}
		tt.Advance(60 * time.Millisecond)
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(2 * time.Second)
	uitest.Click(t, tt, "Face-down card")
	tt.Frame()
	if !tt.HasExactText("Q") {
		t.Error("with Reduce Motion the face waits")
	}
}

func TestHandReservesFan(t *testing.T) {
	ranks := []string{"A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"}
	cards := make([]Card, len(ranks))
	for i, r := range ranks {
		cards[i] = Card{ID: r, Rank: r, Suit: SuitClubs}
	}
	tt := open(t, func() {
		Hand(cards, ui.NewSignal(""), HandOptions{})
		ui.Text("After the hand")
	}, 900, 600)
	after := uitest.Find(t, tt, "After the hand")
	for _, r := range ranks {
		if b := uitest.Find(t, tt, r+" of clubs"); b.Y+b.H > after.Y+0.5 {
			t.Errorf("%s of clubs reaches %.1f, past the next line at %.1f", r, b.Y+b.H, after.Y)
		}
	}
}

// narrow is a 300 DIP wide column around view.
func narrow(view func()) func() {
	return func() { ui.Column().Style(s.Width(300)).Children(view) }
}

func TestSkillTreeWideRow(t *testing.T) {
	skills := make([]Skill, 7)
	for i := range skills {
		skills[i] = Skill{ID: fmt.Sprint(i), Name: fmt.Sprintf("Skill %d", i+1), Icon: "star", Cost: 1}
	}
	tt := open(t, narrow(func() { SkillTree(skills, list[string](), ui.NewSignal(3), SkillTreeOptions{}) }), 320, 400)
	a, b := uitest.Find(t, tt, "Learn Skill 1"), uitest.Find(t, tt, "Learn Skill 2")
	if a.X < 10 || a.X+a.W > b.X {
		t.Errorf("first two skills overlap or leave the card: %v %v", a, b)
	}
}

func TestBigNumbersStayInside(t *testing.T) {
	teams := ui.NewSignal([2]Team{{"Kiln", math.MaxInt}, {"Glaze", math.MaxInt - 1}})
	tt := open(t, narrow(func() { Scoreboard(teams, ScoreboardOptions{}) }), 320, 400)
	l, r := uitest.Find(t, tt, fmt.Sprint(math.MaxInt)), uitest.Find(t, tt, fmt.Sprint(math.MaxInt-1))
	if l.X < 10 || l.X+l.W > r.X || r.X+r.W > 310 {
		t.Errorf("scores %v %v overlap or leave the card", l, r)
	}
	tt = open(t, narrow(func() {
		Leaderboard([]Player{{ID: "maya", Name: "Maya Chen", Score: 42, Prev: math.MaxInt}}, LeaderboardOptions{})
	}), 320, 400)
	if m, s := uitest.Find(t, tt, fmt.Sprint(math.MaxInt-1)), uitest.Find(t, tt, "42"); m.X+m.W > s.X {
		t.Errorf("movement %v runs into the score %v", m, s)
	}
	tt = open(t, narrow(func() { XPBar(math.MaxInt, 1, 2, XPBarOptions{}) }), 320, 400)
	n, xp := uitest.Find(t, tt, fmt.Sprint(math.MaxInt)), uitest.Find(t, tt, "1 / 2 XP")
	if n.W > 44 || xp.W < 20 || xp.X+xp.W > 310 {
		t.Errorf("level %v leaves its badge or XP %v has no room", n, xp)
	}
}

func TestHeartsBreakInside(t *testing.T) {
	lives := ui.NewSignal(3.0)
	tt := start(t, func() { Hearts(lives, 3, HeartsOptions{}) }, 300, 200)
	tt.Advance(2 * time.Second)
	lives.Set(2)
	tt.Frame()
	row := uitest.Find(t, tt, "2 of 3 lives")
	for range 4 {
		tt.Advance(100 * time.Millisecond)
		img := tt.Image()
		for y := int(row.Y+row.H) + 1; y < int(row.Y+row.H)+30; y++ {
			for x := int(row.X); x < int(row.X+row.W); x++ {
				if p := img.RGBAAt(x, y); int(p.R)-int(p.G) > 8 {
					t.Fatalf("the break paints below the row at %d,%d", x, y)
				}
			}
		}
	}
}

func TestJoystickNaN(t *testing.T) {
	panics(t, `game: Joystick "Joystick" needs x and y in -1..1`, func() {
		Joystick(ui.NewSignal(float32(math.NaN())), ui.NewSignal(float32(0)), JoystickOptions{})
	})
}

func TestDefaultRandStaysInRange(t *testing.T) {
	ui.Render(func() {
		pick := chance()
		for range 500 {
			if n := pick(6); n < 0 || n > 5 {
				t.Fatalf("%d of 6", n)
			}
		}
	}, 10, 10, 1)
}
