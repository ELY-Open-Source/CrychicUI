package game

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestDiceRoll(t *testing.T) {
	faces, changes := list(1, 2), 0
	tt := open(t, func() { Dice(faces, DiceOptions{Rand: fixed(5)}).OnChange(func() { changes++ }) }, 400, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Roll")
	uitest.Cues(t, before, sound.Drop)
	uitest.Settles(t, tt, "roll")
	if !slices.Equal(faces.Peek(), []int{6, 6}) || changes != 1 {
		t.Errorf("faces %v, changes %d", faces.Peek(), changes)
	}
	shows(t, tt, "Total 12")
	bad := open(t, func() { Dice(list(1), DiceOptions{Rand: fixed(6)}) }, 400, 300)
	uitest.Panics(t, `game: Dice "Roll" Rand gave 6 for 6 faces`, func() { _ = bad.Click("Roll") })
	panics(t, `game: Dice "Roll" die 0 shows 7, not 1 to 6`, func() { Dice(list(7), DiceOptions{}) })
}

func TestCoinFlip(t *testing.T) {
	heads := ui.NewSignal(true)
	tt := open(t, func() { Coin(heads, CoinOptions{Rand: fixed(1)}) }, 400, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Flip")
	uitest.Cues(t, before, sound.Pop)
	uitest.Settles(t, tt, "flip")
	if heads.Peek() {
		t.Error("still heads")
	}
	shows(t, tt, "Tails 1", "Heads 0", "Tails")
}

func TestSpinWheelTicks(t *testing.T) {
	picked := ui.NewSignal("")
	four := []WheelSlice{{"gold", "Gold"}, {"gem", "Gem"}, {"shield", "Shield"}, {"key", "Key"}}
	tt := open(t, func() { SpinWheel(four, picked, SpinWheelOptions{Rand: fixed(2)}) }, 400, 500)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Spin")
	for range 200 {
		tt.Advance(16 * time.Millisecond)
	}
	ticks := 0
	for _, q := range heard(before) {
		if q == sound.Tick {
			ticks++
		}
	}
	// Four turns pass at least sixteen slices.
	if picked.Peek() != "shield" || ticks < 16 {
		t.Errorf("picked %q, %d ticks", picked.Peek(), ticks)
	}
	shows(t, tt, "Landed on Shield")
	panics(t, `game: SpinWheel "Spin" needs 2 to 12 slices and a pick in range`, func() {
		SpinWheel([]WheelSlice{{"a", "a"}}, ui.NewSignal(""), SpinWheelOptions{})
	})
}

func TestScoreboardAdds(t *testing.T) {
	teams := ui.NewSignal([2]Team{{Name: "Comets", Score: 3}, {Name: "Giants", Score: math.MaxInt}})
	tt := open(t, func() { Scoreboard(teams, ScoreboardOptions{}) }, 420, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Add a point to Comets")
	tryClick(tt, "Add a point to Giants")
	uitest.Cues(t, before, sound.Pop)
	if v := teams.Peek(); v[0].Score != 4 || v[1].Score != math.MaxInt {
		t.Errorf("scores %+v", v)
	}
	panics(t, `game: Scoreboard has two teams named "A"`, func() {
		Scoreboard(ui.NewSignal([2]Team{{Name: "A"}, {Name: "A"}}), ScoreboardOptions{})
	})
}

func TestLeaderboardMoves(t *testing.T) {
	players := list(Player{"p", "Priya", 9, 3}, Player{"m", "Maya", 8, 1}, Player{"s", "Sofia", 5, 0})
	tt := open(t, func() { Leaderboard(players, LeaderboardOptions{}) }, 480, 400)
	shows(t, tt, "2", "New")
	players.Set([]Player{{"s", "Sofia", 1200, 3}, {"p", "Priya", 9, 1}, {"m", "Maya", 8, 2}})
	uitest.Settles(t, tt, "new ranks")
	shows(t, tt, "1,200")
	lacks(t, tt, "New")
	if a, b := uitest.Find(t, tt, "Sofia"), uitest.Find(t, tt, "Priya"); a.Y >= b.Y {
		t.Errorf("Sofia at %v is not above Priya at %v", a, b)
	}
	panics(t, `game: Leaderboard "b" needs scores high to low and a last rank of at least 0`, func() {
		Leaderboard([]Player{{ID: "a", Name: "a", Score: 1}, {ID: "b", Name: "b", Score: 2}}, LeaderboardOptions{})
	})
}

func TestHealthBarTrail(t *testing.T) {
	hp := ui.NewSignal(96.0)
	tt := start(t, func() { HealthBar(hp, 120, HealthBarOptions{}) }, 420, 120)
	tt.Advance(2 * time.Second)
	bar, ok := tt.AccessByRole(ui.RoleMeter, "HP")
	if !ok {
		t.Fatal("no HP meter")
	}
	r := bar.Bounds
	x, y := int(r.X+r.W*0.65), int(r.Y+r.H-10)
	calm := tt.Image().RGBAAt(x, y)
	hp.Set(60)
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	trail := tt.Image().RGBAAt(x, y)
	tt.Advance(2 * time.Second)
	drained := tt.Image().RGBAAt(x, y)
	if trail == drained || trail == calm {
		t.Errorf("no trail between 50%% and 80%%: before %v, during %v, after %v", calm, trail, drained)
	}
	shows(t, tt, "60 / 120")
	panics(t, `game: HealthBar "HP" needs 0 <= hp <= max and a positive max`, func() { HealthBar(5, 4, HealthBarOptions{}) })
}

func TestXPBarLevelUpOnce(t *testing.T) {
	level, xp := ui.NewSignal(11.0), ui.NewSignal(2900.0)
	tt := open(t, func() { XPBar(level, xp, 3000, XPBarOptions{}) }, 440, 200)
	before := uitest.Baseline()
	level.Set(12)
	xp.Set(500)
	for range 5 {
		tt.Frame()
	}
	tt.Advance(2 * time.Second)
	uitest.Rests(t, tt, "level up")
	uitest.Cues(t, before, sound.Success)
	shows(t, tt, "Level 12", "500 / 3,000 XP")
	panics(t, `game: XPBar "Level 1" needs a level of 1 or more and 0 <= xp < need`, func() { XPBar(1, 10, 10, XPBarOptions{}) })
}

func TestInventoryDragSwaps(t *testing.T) {
	slots := list(Item{Name: "Sword", Icon: "sword", Count: 1}, Item{}, Item{Name: "Gem", Icon: "gem", Count: 3, Rarity: Rare})
	changes := 0
	tt := open(t, func() { Inventory(slots, InventoryOptions{Columns: 3}).OnChange(func() { changes++ }) }, 420, 300)
	a, b := uitest.Find(t, tt, "Sword").Center(), uitest.Find(t, tt, "Empty slot 2").Center()
	before := uitest.Baseline()
	tt.Drag(a, b)
	tt.Frame()
	uitest.Cues(t, before, sound.Drop)
	if v := slots.Peek(); v[0].Name != "" || v[1].Name != "Sword" || changes != 1 {
		t.Errorf("slots %+v, changes %d", v, changes)
	}
	shows(t, tt, "2 / 3")
	uitest.Find(t, tt, "Gem × 3")
	// An empty slot has nothing to drag.
	tt.Drag(a, uitest.Find(t, tt, "Gem × 3").Center())
	if v := slots.Peek(); v[2].Name != "Gem" || changes != 1 {
		t.Errorf("an empty slot moved: %+v, changes %d", v, changes)
	}
	panics(t, `game: Inventory "x" slot 0 needs an icon and a count of at least 1`, func() {
		Inventory(list(Item{Name: "x", Icon: "gem"}), InventoryOptions{})
	})
}

func TestItemTipStats(t *testing.T) {
	it := ui.NewSignalFunc(ItemDetail{Name: "Ember sword", Kind: "Sword", Icon: "sword", Rarity: Epic, Level: 12,
		Stats: []Stat{{"dmg", "Damage", 48, 12}, {"dur", "Durability", 80, -20}, {"spd", "Speed", 1, 0}}}, nil)
	tt := open(t, func() { ItemTip(it.Get, ItemTipOptions{}) }, 400, 400)
	shows(t, tt, "+12", "-20", "Epic", "Requires level 12")
	lacks(t, tt, "+0")
	it.Set(ItemDetail{Name: "Oak shield", Kind: "Shield", Icon: "shield"})
	tt.Advance(2 * time.Second)
	shows(t, tt, "Oak shield", "Common")
	lacks(t, tt, "+12", "Requires level 12")
	panics(t, `game: ItemTip item "x" is blank or repeated`, func() {
		ItemTip(func() ItemDetail {
			return ItemDetail{Name: "a", Kind: "k", Icon: "gem", Stats: []Stat{{ID: "1", Name: "x"}, {ID: "2", Name: "x"}}}
		}, ItemTipOptions{})
	})
}

func TestAchievementsCount(t *testing.T) {
	all := list(Achievement{ID: "1", Name: "First", Icon: "star", Unlocked: true},
		Achievement{ID: "2", Name: "Collector", Icon: "gem", Goal: 50, Progress: 34})
	tt := open(t, func() { Achievements(all, AchievementsOptions{}) }, 460, 300)
	shows(t, tt, "1 of 2 unlocked", "34 / 50")
	next := slices.Clone(all.Peek())
	next[1].Unlocked = true
	all.Set(next)
	uitest.Settles(t, tt, "unlock")
	shows(t, tt, "2 of 2 unlocked")
	lacks(t, tt, "34 / 50")
	panics(t, `game: Achievements "x" needs an icon and 0 <= progress <= goal`, func() {
		Achievements([]Achievement{{ID: "x", Name: "x", Icon: "gem", Goal: 1, Progress: 2}}, AchievementsOptions{})
	})
}

func TestQuestsTrack(t *testing.T) {
	quests := []Quest{{ID: "drake", Title: "Drake", Steps: []QuestStep{{ID: "a", Text: "a", Done: true}, {ID: "b", Text: "b"}}},
		{ID: "gift", Title: "Gift", Steps: []QuestStep{{ID: "c", Text: "c", Done: true}}}}
	tracked := ui.NewSignal("")
	tt := open(t, func() { Quests(quests, tracked, QuestsOptions{}) }, 460, 500)
	shows(t, tt, "1 of 2", "Complete")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Track Drake")
	if tracked.Peek() != "drake" {
		t.Errorf("tracked %q", tracked.Peek())
	}
	tt.Frame()
	uitest.Click(t, tt, "Stop tracking Drake")
	uitest.Cues(t, before, sound.Select, sound.Select)
	if tracked.Peek() != "" {
		t.Errorf("tracked %q", tracked.Peek())
	}
	panics(t, `game: Quests "x" needs steps`, func() { Quests([]Quest{{ID: "x", Title: "x"}}, ui.NewSignal(""), QuestsOptions{}) })
}

func TestTurnTimerWarnsOnce(t *testing.T) {
	var end *ui.Signal[time.Time]
	tt := start(t, func() {
		end = ui.NewSignal(ui.Current().Now().Add(30 * time.Second))
		TurnTimer("Maya", end.Get, time.Minute, TurnTimerOptions{})
	}, 420, 200)
	tt.Frame()
	shows(t, tt, "0:30")
	before := uitest.Baseline()
	tt.Advance(25 * time.Second)
	uitest.Cues(t, before, sound.Warning)
	tt.Advance(6 * time.Second)
	shows(t, tt, "Time's up")
	uitest.Cues(t, before, sound.Warning)
	end.Set(tt.Now().Add(5 * time.Second))
	tt.Advance(time.Second)
	lacks(t, tt, "Time's up")
	uitest.Cues(t, before, sound.Warning, sound.Warning)
}

func TestHandPicks(t *testing.T) {
	cards, picked := list(Card{"9", "9", SuitHearts}, Card{"K", "K", SuitSpades}), ui.NewSignal("")
	tt := open(t, func() { Hand(cards, picked, HandOptions{}) }, 420, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "K of spades")
	if picked.Peek() != "K" {
		t.Fatalf("picked %q", picked.Peek())
	}
	uitest.Click(t, tt, "K of spades")
	uitest.Cues(t, before, sound.Swipe, sound.Swipe)
	if picked.Peek() != "" {
		t.Errorf("second click left %q", picked.Peek())
	}
	swapUnderPress(t, tt, "9 of hearts", func() { swapped(cards) })
	if picked.Peek() == "K" {
		t.Error("a press on the 9 picked the king after the swap")
	}
	panics(t, `game: Hand item "A/0" is blank or repeated`, func() {
		Hand([]Card{{ID: "1", Rank: "A"}, {ID: "2", Rank: "A"}}, ui.NewSignal(""), HandOptions{})
	})
}

func TestPlayingCardFlips(t *testing.T) {
	up := ui.NewSignal(false)
	tt := start(t, func() { PlayingCard(Card{Rank: "A", Suit: SuitSpades}, up, PlayingCardOptions{}) }, 300, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Face-down card")
	uitest.Cues(t, before, sound.Swipe)
	tt.Advance(flipTime)
	if tt.HasExactText("A") {
		t.Error("the face shows before the card turns edge-on")
	}
	uitest.Settles(t, tt, "flip")
	if !up.Peek() {
		t.Error("still face down")
	}
	shows(t, tt, "A")
	uitest.Find(t, tt, "A of spades")
}

func TestTicTacToeWins(t *testing.T) {
	board := ui.NewSignal([9]Mark{MarkX, Blank, MarkO, Blank, MarkX, Blank, Blank, MarkO, Blank})
	tt := open(t, func() { TicTacToe(board, TicTacToeOptions{}) }, 400, 500)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Cell 9")
	uitest.Cues(t, before, sound.Success)
	uitest.Settles(t, tt, "win")
	if board.Peek()[8] != MarkX {
		t.Errorf("board %v", board.Peek())
	}
	shows(t, tt, "X wins")
	uitest.Find(t, tt, "Cell 1, X")
	uitest.Click(t, tt, "New game")
	if board.Peek() != [9]Mark{} {
		t.Errorf("reset left %v", board.Peek())
	}
	panics(t, "game: TicTacToe has 0 X and 1 O; X moves first", func() { TicTacToe(ui.NewSignal([9]Mark{MarkO}), TicTacToeOptions{}) })
}
