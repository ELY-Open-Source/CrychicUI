package game

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// Every edit reports once; the app's own Set never does.
func TestChangeFiresPerEditOnly(t *testing.T) {
	type bound struct {
		view  func() ui.Element
		set   func()
		press string
	}
	flag := func() *ui.Signal[bool] { return ui.NewSignal(false) }
	pick := func() *ui.Signal[string] { return ui.NewSignal("") }
	cases := map[string]func() bound{
		"Dice": func() bound {
			v := list(1, 2)
			return bound{func() ui.Element { return Dice(v, DiceOptions{}) }, func() { v.Set([]int{3, 3, 3}) }, "Roll"}
		},
		"Coin": func() bound {
			v := flag()
			return bound{func() ui.Element { return Coin(v, CoinOptions{}) }, func() { v.Set(true) }, "Flip"}
		},
		"SpinWheel": func() bound {
			v := pick()
			return bound{func() ui.Element { return SpinWheel([]WheelSlice{{"a", "A"}, {"b", "B"}}, v, SpinWheelOptions{}) },
				func() { v.Set("b") }, "Spin"}
		},
		"Scoreboard": func() bound {
			v := ui.NewSignal([2]Team{{"A", 1}, {"B", 1}})
			return bound{func() ui.Element { return Scoreboard(v, ScoreboardOptions{}) }, func() { v.Set([2]Team{{"A", 5}, {"B", 1}}) }, "Add a point to B"}
		},
		"Quests": func() bound {
			v, step := pick(), []QuestStep{{ID: "s", Text: "s"}}
			return bound{func() ui.Element {
				return Quests([]Quest{{ID: "a", Title: "A", Steps: step}, {ID: "b", Title: "B", Steps: step}}, v, QuestsOptions{})
			}, func() { v.Set("a") }, "Track B"}
		},
		"Hand": func() bound {
			v := pick()
			return bound{func() ui.Element {
				return Hand([]Card{{"9", "9", SuitHearts}, {"K", "K", SuitSpades}}, v, HandOptions{})
			},
				func() { v.Set("9") }, "K of spades"}
		},
		"PlayingCard": func() bound {
			v := flag()
			return bound{func() ui.Element { return PlayingCard(Card{Rank: "A"}, v, PlayingCardOptions{}) }, func() { v.Set(true) }, "A of spades"}
		},
		"TicTacToe": func() bound {
			v := ui.NewSignal([9]Mark{})
			return bound{func() ui.Element { return TicTacToe(v, TicTacToeOptions{}) }, func() { v.Set([9]Mark{MarkX}) }, "Cell 2"}
		},
		"SlotMachine": func() bound {
			v := ui.NewSignal([3]int{})
			return bound{func() ui.Element { return SlotMachine([]string{"cherry", "bell", "gem"}, v, SlotMachineOptions{}) },
				func() { v.Set([3]int{0, 1, 2}) }, "Spin"}
		},
		"LevelPick": func() bound {
			v := pick()
			return bound{func() ui.Element {
				return LevelPick([]Level{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}}, v, LevelPickOptions{})
			}, func() { v.Set("a") }, "Level B"}
		},
		"StatPoints": func() bound {
			v := ui.NewSignal(1)
			return bound{func() ui.Element { return StatPoints(list(Stat{ID: "a", Name: "A"}), v, StatPointsOptions{}) }, func() { v.Set(4) }, "Raise A"}
		},
		"SkillTree": func() bound {
			v := list[string]()
			return bound{func() ui.Element {
				return SkillTree([]Skill{{ID: "a", Name: "A", Icon: "zap", Cost: 1}, {ID: "b", Name: "B", Icon: "zap", Cost: 1, Requires: []string{"a"}}},
					v, ui.NewSignal(3), SkillTreeOptions{})
			}, func() { v.Set([]string{"a"}) }, "Learn B"}
		},
		"Loot": func() bound {
			v := ui.NewSignal(true)
			return bound{func() ui.Element { return Loot([]Item{{ID: "a", Name: "A", Icon: "gem", Count: 1}}, v, LootOptions{}) },
				func() { v.Set(false) }, "Open chest"}
		},
		"DailyReward": func() bound {
			v := ui.NewSignal(0)
			return bound{func() ui.Element {
				return DailyReward([]Reward{{"1", "gem", "1"}, {"2", "gem", "2"}, {"3", "gem", "3"}}, v, DailyRewardOptions{})
			}, func() { v.Set(1) }, "Claim"}
		},
		"ReadyCheck": func() bound {
			v := flag()
			return bound{func() ui.Element { return ReadyCheck([]Seat{{ID: "m", Name: "Maya"}}, v, ReadyCheckOptions{}) }, func() { v.Set(true) }, "Not ready"}
		},
		"ChessClock": func() bound {
			v := ui.NewSignal(-1)
			return bound{func() ui.Element {
				return ChessClock(ui.NewSignal([2]time.Duration{time.Minute, time.Minute}), v, ChessClockOptions{})
			}, func() { v.Set(0) }, "End White's move"}
		},
		"SlidePuzzle": func() bound {
			v := list(1, 2, 3, 4, 5, 6, 0, 7, 8)
			return bound{func() ui.Element { return SlidePuzzle(v, SlidePuzzleOptions{}) }, func() { v.Set([]int{1, 2, 3, 4, 5, 6, 7, 0, 8}) }, "Tile 8"}
		},
	}
	for name, make := range cases {
		t.Run(name, func(t *testing.T) {
			b, changes := make(), 0
			tt := start(t, func() { b.view().OnChange(func() { changes++ }) }, 600, 600)
			tt.Advance(2 * time.Second)
			before := uitest.Baseline()
			b.set()
			tt.Advance(2 * time.Second)
			uitest.Cues(t, before)
			if changes != 0 {
				t.Errorf("an outside set reported %d changes", changes)
			}
			uitest.Click(t, tt, b.press)
			tt.Advance(4 * time.Second)
			if changes != 1 {
				t.Errorf("a press on %q reported %d changes", b.press, changes)
			}
		})
	}
}

func TestAnotherSpacing(t *testing.T) {
	var c *ui.Context
	tt := open(t, func() {
		c = ui.Current()
		Dice(list(3), DiceOptions{})
		SlidePuzzle(list(1, 2, 3, 4, 5, 6, 0, 7, 8), SlidePuzzleOptions{})
		Hand([]Card{{"9", "9", SuitHearts}}, ui.NewSignal(""), HandOptions{})
		Joystick(ui.NewSignal(float32(0)), ui.NewSignal(float32(0)), JoystickOptions{})
	}, 600, 1400)
	check := func(at string, k float64) {
		t.Helper()
		one, two := uitest.Find(t, tt, "Tile 1"), uitest.Find(t, tt, "Tile 2")
		card := uitest.Find(t, tt, "9 of hearts")
		die, ok := tt.AccessByRole(ui.RoleImage, "3")
		if !ok {
			t.Fatal("no die")
		}
		for i, v := range [][2]float64{{float64(die.Bounds.W), 60}, {float64(one.W), 60}, {float64(two.X - one.X), 66},
			{float64(card.W), 72}, {float64(card.H), 104}, {float64(uitest.Find(t, tt, "Joystick").W), 56}} {
			if math.Abs(v[0]-v[1]*k) > 0.01 {
				t.Errorf("at %s, size %d is %v, want %v", at, i, v[0], v[1]*k)
			}
		}
	}
	check("4", 1)
	theme := ui.LightTheme()
	theme.Spacing = 5
	c.SetTheme(theme)
	uitest.Rests(t, tt, "another spacing")
	check("5", 1.25)
}
