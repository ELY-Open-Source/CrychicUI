package game

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestMemoryPairs(t *testing.T) {
	matched, changes := list(make([]bool, 4)...), 0
	tt := open(t, func() {
		Memory([]string{"cat", "moon", "cat", "moon"}, matched, MemoryOptions{}).OnChange(func() { changes++ })
	}, 400, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Card 1")
	uitest.Click(t, tt, "Card 2")
	tt.Frame()
	if !tt.HasExactText("1 moves") || matched.Peek()[0] {
		t.Fatalf("mismatch: %q", tt.Texts())
	}
	tt.Advance(time.Second)
	uitest.Find(t, tt, "Card 1")
	for _, name := range []string{"Card 1", "Card 3", "Card 2", "Card 4"} {
		uitest.Click(t, tt, name)
	}
	uitest.Cues(t, before, sound.Swipe, sound.Swipe, sound.Swipe, sound.Success, sound.Swipe, sound.Success)
	uitest.Settles(t, tt, "all pairs")
	if !slices.Equal(matched.Peek(), []bool{true, true, true, true}) || changes != 2 {
		t.Errorf("matched %v, changes %d", matched.Peek(), changes)
	}
	shows(t, tt, "All pairs in 3 moves")
	panics(t, `game: Memory face "a" appears 3 times, not twice`, func() {
		Memory([]string{"a", "a", "a", "b"}, list(make([]bool, 4)...), MemoryOptions{})
	})
}

func TestSlotMachineStops(t *testing.T) {
	reels := ui.NewSignal([3]int{0, 1, 2})
	tt := open(t, func() { SlotMachine([]string{"cherry", "bell", "gem"}, reels, SlotMachineOptions{Rand: fixed(1)}) }, 400, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Spin")
	tryClick(tt, "Spin")
	lacks(t, tt, "Three of a kind!")
	for range 150 {
		tt.Advance(16 * time.Millisecond)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	if reels.Peek() != [3]int{1, 1, 1} {
		t.Errorf("reels %v", reels.Peek())
	}
	shows(t, tt, "Three of a kind!")
}

func TestHeartsBreak(t *testing.T) {
	lives := ui.NewSignal(3.0)
	tt := start(t, func() { Hearts(lives, 5, HeartsOptions{}) }, 300, 120)
	tt.Advance(2 * time.Second)
	if moving(tt) {
		t.Fatal("hearts at rest still animate")
	}
	uitest.Find(t, tt, "3 of 5 lives")
	lives.Set(2)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if !moving(tt) {
		t.Error("a lost heart did not break")
	}
	uitest.Rests(t, tt, "break")
	panics(t, "game: Hearts needs 1 to 20 hearts and 0 <= lives <= max, got 6 of 5", func() { Hearts(6, 5, HeartsOptions{}) })
}

func TestComboBest(t *testing.T) {
	count := ui.NewSignal(9.0)
	tt := open(t, func() { Combo(count, ComboOptions{}) }, 400, 200)
	count.Set(12)
	tt.Frame()
	if !moving(tt) {
		t.Error("a rising combo did not bounce")
	}
	count.Set(0)
	tt.Frame()
	tt.Advance(time.Second)
	shows(t, tt, "Combo lost")
	uitest.Settles(t, tt, "lost combo")
	shows(t, tt, "Best 12", "×0")
	panics(t, `game: Combo "" count -1 is negative`, func() { Combo(-1, ComboOptions{}) })
}

func TestLevelPickPicks(t *testing.T) {
	levels := list(Level{ID: "a", Name: "1-1", Stars: 3}, Level{ID: "b", Name: "1-2", Stars: 1}, Level{ID: "c", Name: "1-3", Locked: true})
	picked := ui.NewSignal("a")
	tt := open(t, func() { LevelPick(levels, picked, LevelPickOptions{}) }, 420, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Level 1-2")
	tryClick(tt, "Level 1-3, locked")
	uitest.Cues(t, before, sound.Select)
	if picked.Peek() != "b" {
		t.Errorf("picked %q", picked.Peek())
	}
	shows(t, tt, "4 / 9")
	picked.Set("")
	tt.Frame()
	swapUnderPress(t, tt, "Level 1-1", func() { swapped(levels) })
	if picked.Peek() == "b" {
		t.Error("a press on 1-1 picked the level that slid under it")
	}
	panics(t, `game: LevelPick "x" needs 0 to 3 stars, and none while locked`, func() {
		LevelPick([]Level{{ID: "x", Name: "x", Stars: 2, Locked: true}}, ui.NewSignal(""), LevelPickOptions{})
	})
}

func TestCharacterCard(t *testing.T) {
	h := ui.NewSignalFunc(Hero{Name: "Priya Nair", Class: "Ember mage", Level: 14, HP: 84, MaxHP: 120, MP: 62, MaxMP: 90,
		Stats: []Stat{{ID: "int", Name: "Intellect", Value: 22}}}, nil)
	tt := open(t, func() { Character(h.Get, CharacterOptions{}) }, 400, 400)
	shows(t, tt, "Lv 14", "84 / 120", "62 / 90", "22")
	next := h.Peek()
	next.Level, next.HP, next.MaxMP, next.MP = 15, 100, 0, 0
	h.Set(next)
	uitest.Settles(t, tt, "new hero")
	shows(t, tt, "Lv 15", "100 / 120")
	lacks(t, tt, "62 / 90")
	panics(t, `game: Character "a" needs a name, class, level and 0 <= mp <= max`, func() {
		Character(func() Hero { return Hero{Name: "a", Class: "b", Level: 1, MaxHP: 1, MP: 3, MaxMP: 2} }, CharacterOptions{})
	})
}

func TestStatPointsFloor(t *testing.T) {
	stats, points := list(Stat{ID: "str", Name: "Strength", Value: 9}), ui.NewSignal(1)
	tt := open(t, func() { StatPoints(stats, points, StatPointsOptions{}) }, 420, 200)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Raise Strength")
	tryClick(tt, "Raise Strength")
	uitest.Click(t, tt, "Lower Strength")
	tryClick(tt, "Lower Strength")
	uitest.Cues(t, before, sound.Tick, sound.Tick)
	if stats.Peek()[0].Value != 9 || points.Peek() != 1 {
		t.Errorf("value %d, points %d", stats.Peek()[0].Value, points.Peek())
	}
}

func TestSkillTreeUnlocks(t *testing.T) {
	skills := []Skill{{ID: "spark", Name: "Spark", Icon: "zap", Cost: 1},
		{ID: "fire", Name: "Fireball", Icon: "flame", Requires: []string{"spark"}, Cost: 1},
		{ID: "inferno", Name: "Inferno", Icon: "sun", Requires: []string{"fire"}, Cost: 1}}
	learned, points := list("spark"), ui.NewSignal(1)
	tt := open(t, func() { SkillTree(skills, learned, points, SkillTreeOptions{}) }, 460, 500)
	before := uitest.Baseline()
	tryClick(tt, "Learn Inferno")
	uitest.Click(t, tt, "Learn Fireball")
	tryClick(tt, "Learn Inferno")
	uitest.Cues(t, before, sound.Success)
	if !slices.Equal(learned.Peek(), []string{"spark", "fire"}) || points.Peek() != 0 {
		t.Errorf("learned %v, points %d", learned.Peek(), points.Peek())
	}
	panics(t, `game: SkillTree "Skills" requirements form a loop at "a"`, func() {
		SkillTree([]Skill{{ID: "a", Name: "A", Icon: "zap", Cost: 1, Requires: []string{"b"}},
			{ID: "b", Name: "B", Icon: "zap", Cost: 1, Requires: []string{"a"}}}, list[string](), ui.NewSignal(0), SkillTreeOptions{})
	})
	panics(t, `game: SkillTree "a" requires unknown skill "z"`, func() {
		SkillTree([]Skill{{ID: "a", Name: "A", Icon: "zap", Cost: 1, Requires: []string{"z"}}}, list[string](), ui.NewSignal(0), SkillTreeOptions{})
	})
}

func TestLootOpens(t *testing.T) {
	opened := ui.NewSignal(false)
	items := []Item{{ID: "m", Name: "Moonstone", Icon: "gem", Count: 3, Rarity: Rare}}
	tt := open(t, func() { Loot(items, opened, LootOptions{}) }, 400, 400)
	if tt.HasExactText("Moonstone") {
		t.Fatal("items show before the chest opens")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Open chest")
	uitest.Cues(t, before, sound.Pop)
	uitest.Settles(t, tt, "opening")
	if !opened.Peek() {
		t.Error("still closed")
	}
	shows(t, tt, "Moonstone", "× 3")
	opened.Set(false)
	uitest.Settles(t, tt, "closing")
	lacks(t, tt, "Moonstone")
}

func TestDailyRewardClaims(t *testing.T) {
	claimed := ui.NewSignal(1)
	tt := open(t, func() {
		DailyReward([]Reward{{"1", "coins", "100"}, {"2", "gem", "Gem"}}, claimed, DailyRewardOptions{})
	}, 480, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Claim")
	tryClick(tt, "All claimed")
	uitest.Cues(t, before, sound.Success)
	if claimed.Peek() != 2 {
		t.Errorf("claimed %d", claimed.Peek())
	}
	shows(t, tt, "2-day streak", "All claimed")
}

func TestLobbySeats(t *testing.T) {
	players := list(Seat{ID: "m", Name: "Maya", Ready: true, Host: true}, Seat{ID: "p", Name: "Priya"})
	tt := start(t, func() { Lobby(players, 4, LobbyOptions{}) }, 440, 400)
	tt.Advance(2 * time.Second)
	waiting := func() (n int) {
		for _, s := range tt.Texts() {
			if s == "Waiting for a player" {
				n++
			}
		}
		return n
	}
	if n := waiting(); n != 2 {
		t.Errorf("%d empty seats: %q", n, tt.Texts())
	}
	shows(t, tt, "1 of 4 ready", "Host")
	players.Set(append(slices.Clone(players.Peek()), Seat{ID: "l", Name: "Lucas", Ready: true}))
	tt.Advance(2 * time.Second)
	if n := waiting(); n != 1 {
		t.Errorf("%d empty seats after a join: %q", n, tt.Texts())
	}
	shows(t, tt, "2 of 4 ready", "Lucas")
	panics(t, `game: Lobby "Lobby" has 2 hosts`, func() {
		Lobby([]Seat{{ID: "a", Name: "a", Host: true}, {ID: "b", Name: "b", Host: true}}, 2, LobbyOptions{})
	})
}

func TestReadyCheckToggles(t *testing.T) {
	ready := ui.NewSignal(false)
	tt := open(t, func() { ReadyCheck([]Seat{{ID: "m", Name: "Maya", Ready: true}}, ready, ReadyCheckOptions{}) }, 440, 300)
	shows(t, tt, "1 of 2 ready")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Ready")
	uitest.Cues(t, before, sound.Select)
	uitest.Settles(t, tt, "ready")
	if !ready.Peek() {
		t.Error("not ready")
	}
	shows(t, tt, "Everyone is ready")
}

func TestChessClockRuns(t *testing.T) {
	left, turn := ui.NewSignal([2]time.Duration{5 * time.Minute, 12 * time.Second}), ui.NewSignal(-1)
	tt := open(t, func() { ChessClock(left, turn, ChessClockOptions{}) }, 420, 300)
	before, pressed := uitest.Baseline(), tt.Now()
	uitest.Click(t, tt, "End White's move")
	if turn.Peek() != 1 {
		t.Fatalf("turn %d", turn.Peek())
	}
	// Advance ends a 16 ms frame past its time.
	tt.Advance(2484*time.Millisecond - tt.Now().Sub(pressed))
	shows(t, tt, "0:09.5")
	uitest.Click(t, tt, "End Black's move")
	uitest.Cues(t, before, sound.Tick, sound.Tick)
	if l := left.Peek()[1]; turn.Peek() != 0 || l > 9600*time.Millisecond || l < 9400*time.Millisecond {
		t.Errorf("turn %d, black left %v", turn.Peek(), l)
	}
	turn.Set(1)
	tt.Frame()
	tt.Advance(11 * time.Second)
	shows(t, tt, "Time")
}

func TestSlidePuzzleSolves(t *testing.T) {
	tiles := list(1, 2, 3, 4, 5, 6, 0, 7, 8)
	tt := open(t, func() { SlidePuzzle(tiles, SlidePuzzleOptions{}) }, 400, 400)
	before := uitest.Baseline()
	tryClick(tt, "Tile 1")
	uitest.Click(t, tt, "Tile 7")
	tt.Advance(time.Second)
	uitest.Click(t, tt, "Tile 8")
	uitest.Cues(t, before, sound.Tick, sound.Success)
	uitest.Settles(t, tt, "solved")
	if !slices.Equal(tiles.Peek(), []int{1, 2, 3, 4, 5, 6, 7, 8, 0}) {
		t.Errorf("tiles %v", tiles.Peek())
	}
	shows(t, tt, "Solved in 2 moves")
	panics(t, "game: SlidePuzzle cannot be solved from this order", func() {
		SlidePuzzle(list(2, 1, 3, 4, 5, 6, 7, 8, 0), SlidePuzzleOptions{})
	})
}

func TestJoystickSprings(t *testing.T) {
	x, y, changes := ui.NewSignal(float32(0)), ui.NewSignal(float32(0)), 0
	tt := start(t, func() { Joystick(x, y, JoystickOptions{}).OnChange(func() { changes++ }) }, 300, 300)
	tt.Advance(2 * time.Second)
	at := uitest.Find(t, tt, "Joystick").Center()
	far := ui.Point{X: at.X + 200, Y: at.Y}
	before := uitest.Baseline()
	tt.PressButton(at, 0, 1)
	tt.MoveTo(far)
	tt.Frame()
	if x.Peek() < 0.99 || x.Peek() > 1 || y.Peek() != 0 || changes != 1 {
		t.Errorf("held far right: x %v y %v, changes %d", x.Peek(), y.Peek(), changes)
	}
	tt.ReleaseButton(far, 0)
	tt.Frame()
	uitest.Cues(t, before, sound.Tick)
	if x.Peek() != 0 || y.Peek() != 0 || changes != 2 {
		t.Errorf("released at %v, %v, changes %d", x.Peek(), y.Peek(), changes)
	}
	uitest.Rests(t, tt, "release")
	x.Set(0.5)
	uitest.Settles(t, tt, "outside set")
	if now := uitest.Find(t, tt, "Joystick").Center(); now.X <= at.X+5 || changes != 2 {
		t.Errorf("thumb at %v after an outside set, changes %d", now, changes)
	}
}
