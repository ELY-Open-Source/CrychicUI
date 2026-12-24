package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/game"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var gameEntries2 = []Entry{
	{ID: 1316, Name: "Memory", Category: "game", Summary: "Card pairs to match; cue Swipe, Success.", Demo: demoGameMemory},
	{ID: 1317, Name: "SlotMachine", Category: "game", Summary: "Reels spin and stop; cue Tick.", Demo: demoGameSlotMachine},
	{ID: 1318, Name: "Hearts", Category: "game", Summary: "Lives as hearts; lost one breaks.", Demo: demoGameHearts},
	{ID: 1319, Name: "Combo", Category: "game", Summary: "Combo count that bounces.", Demo: demoGameCombo},
	{ID: 1320, Name: "LevelPick", Category: "game", Summary: "Level tiles with stars; cue Select.", Demo: demoGameLevelPick},
	{ID: 1321, Name: "Character", Category: "game", Summary: "Character card with stats.", Demo: demoGameCharacter},
	{ID: 1322, Name: "StatPoints", Category: "game", Summary: "Spend points on stats; cue Tick.", Demo: demoGameStatPoints},
	{ID: 1323, Name: "SkillTree", Category: "game", Summary: "Nodes unlock along links; cue Success.", Demo: demoGameSkillTree},
	{ID: 1324, Name: "Loot", Category: "game", Summary: "Chest opens to items; cue Pop.", Demo: demoGameLoot},
	{ID: 1325, Name: "DailyReward", Category: "game", Summary: "Days with claim; cue Success.", Demo: demoGameDailyReward},
	{ID: 1326, Name: "Lobby", Category: "game", Summary: "Players and ready marks.", Demo: demoGameLobby},
	{ID: 1327, Name: "ReadyCheck", Category: "game", Summary: "Ready and not ready; cue Select.", Demo: demoGameReadyCheck},
	{ID: 1328, Name: "ChessClock", Category: "game", Summary: "Two clocks switching; cue Tick.", Demo: demoGameChessClock},
	{ID: 1329, Name: "SlidePuzzle", Category: "game", Summary: "Tiles slide into the gap; cue Tick, Success.", Demo: demoGameSlidePuzzle},
	{ID: 1330, Name: "Joystick", Category: "game", Summary: "Thumb dragged in a circle; springs home.", Demo: demoGameJoystick},
}

func init() { register(gameEntries2...) }

func demoGameMemory(log func(string)) {
	faces := []string{"cat", "moon", "anchor", "cherry", "moon", "rocket", "cat", "clover", "anchor", "rocket", "clover", "cherry"}
	matched, turns := ui.NewSignalFunc(make([]bool, len(faces)), slices.Equal), ui.NewSignal(0)
	ui.Column().Style(s.Width(440)).Children(func() {
		game.Memory(faces, matched, game.MemoryOptions{Columns: 6, Turns: turns}).OnChange(func() {
			n := 0
			for _, m := range matched.Peek() {
				if m {
					n++
				}
			}
			log(fmt.Sprintf("turn %d, pairs %d", turns.Peek(), n/2))
		})
	})
}

func demoGameSlotMachine(log func(string)) {
	reels := ui.NewSignal([3]int{0, 3, 1})
	symbols := []string{"cherry", "citrus", "grape", "bell", "gem", "clover"}
	ui.Column().Style(s.Width(360)).Children(func() {
		game.SlotMachine(symbols, reels, game.SlotMachineOptions{}).OnChange(func() { log(fmt.Sprintf("spun %v", reels.Peek())) })
	})
}

func demoGameHearts(log func(string)) {
	lives := ui.NewSignal(3.0)
	step := func(by float64) func() {
		return func() {
			if to := lives.Peek() + by; to >= 0 && to <= 5 {
				lives.Set(to)
				log(fmt.Sprintf("lives %.0f", to))
			}
		}
	}
	ui.Column().Style(s.Width(340), s.Gap(12)).Children(func() {
		game.Hearts(lives, 5, game.HeartsOptions{})
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("Lose a life").OnClick(step(-1))
			ui.Button("Gain a life").OnClick(step(1))
		})
	})
}

func demoGameCombo(log func(string)) {
	count := ui.NewSignal(7.0)
	set := func(to float64) {
		count.Set(to)
		log(fmt.Sprintf("combo %.0f", to))
	}
	ui.Column().Style(s.Width(380), s.Gap(12)).Children(func() {
		game.Combo(count, game.ComboOptions{})
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("Hit").OnClick(func() { set(count.Peek() + 1) })
			ui.Button("Miss").OnClick(func() { set(0) })
		})
	})
}

func demoGameLevelPick(log func(string)) {
	picked := ui.NewSignal("1-6")
	levels := []game.Level{{Name: "1-1", Stars: 3}, {Name: "1-2", Stars: 3}, {Name: "1-3", Stars: 2}, {Name: "1-4", Stars: 3},
		{Name: "1-5", Stars: 1}, {Name: "1-6"}, {Name: "1-7", Locked: true}, {Name: "1-8", Locked: true}}
	for i := range levels {
		levels[i].ID = levels[i].Name
	}
	ui.Column().Style(s.Width(420)).Children(func() {
		game.LevelPick(levels, picked, game.LevelPickOptions{Title: "Ember Valley"}).OnChange(func() { log("level " + picked.Peek()) })
	})
}

func demoGameCharacter(log func(string)) {
	hero := game.Hero{Name: "Priya Nair", Class: "Ember mage", Level: 14, HP: 84, MaxHP: 120, MP: 62, MaxMP: 90,
		Stats: []game.Stat{{ID: "str", Name: "Strength", Value: 9}, {ID: "agi", Name: "Agility", Value: 14}, {ID: "int", Name: "Intellect", Value: 22},
			{ID: "spi", Name: "Spirit", Value: 17}, {ID: "sta", Name: "Stamina", Value: 12}, {ID: "luck", Name: "Luck", Value: 6}}}
	ui.Column().Style(s.Width(380)).Children(func() { game.Character(func() game.Hero { return hero }, game.CharacterOptions{}) })
}

func demoGameStatPoints(log func(string)) {
	points := ui.NewSignal(5)
	stats := ui.NewSignalFunc([]game.Stat{{ID: "str", Name: "Strength", Value: 9}, {ID: "agi", Name: "Agility", Value: 14},
		{ID: "int", Name: "Intellect", Value: 22}, {ID: "sta", Name: "Stamina", Value: 12}}, slices.Equal)
	ui.Column().Style(s.Width(420)).Children(func() {
		game.StatPoints(stats, points, game.StatPointsOptions{}).OnChange(func() { log(fmt.Sprintf("points left %d", points.Peek())) })
	})
}

func demoGameSkillTree(log func(string)) {
	points, learned := ui.NewSignal(3), ui.NewSignalFunc([]string{"spark"}, slices.Equal)
	skills := []game.Skill{
		{ID: "spark", Name: "Spark", Icon: "zap", Cost: 1},
		{ID: "fireball", Name: "Fireball", Icon: "flame", Requires: []string{"spark"}, Cost: 1},
		{ID: "ward", Name: "Ward", Icon: "shield", Requires: []string{"spark"}, Cost: 1},
		{ID: "inferno", Name: "Inferno", Icon: "sun", Requires: []string{"fireball"}, Cost: 2},
		{ID: "aegis", Name: "Aegis", Icon: "shield-half", Requires: []string{"ward", "fireball"}, Cost: 2},
	}
	ui.Column().Style(s.Width(460)).Children(func() {
		game.SkillTree(skills, learned, points, game.SkillTreeOptions{}).OnChange(func() {
			log(fmt.Sprintf("learned %d points %d", len(learned.Peek()), points.Peek()))
		})
	})
}

func demoGameLoot(log func(string)) {
	opened := ui.NewSignal(false)
	items := []game.Item{
		{ID: "moonstone", Name: "Moonstone", Icon: "gem", Count: 3, Rarity: game.Rare},
		{ID: "potion", Name: "Healing potion", Icon: "flask-conical", Count: 2, Rarity: game.Common},
		{ID: "gold", Name: "Gold", Icon: "coins", Count: 250, Rarity: game.Uncommon},
		{ID: "crown", Name: "Crown of ash", Icon: "crown", Count: 1, Rarity: game.Legendary},
	}
	ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
		game.Loot(items, opened, game.LootOptions{}).OnChange(func() { log("chest opened") })
		ui.Show(opened, func() {
			ui.Button("New chest").OnClick(func() {
				opened.Set(false)
				log("chest reset")
			})
		})
	})
}

func demoGameDailyReward(log func(string)) {
	claimed := ui.NewSignal(3)
	rewards := []game.Reward{{Icon: "coins", Amount: "100"}, {Icon: "flask-conical", Amount: "Potion"}, {Icon: "coins", Amount: "250"},
		{Icon: "gem", Amount: "Gem"}, {Icon: "coins", Amount: "500"}, {Icon: "key-round", Amount: "Key"}, {Icon: "crown", Amount: "Chest"}}
	for i := range rewards {
		rewards[i].ID = rewards[i].Amount
	}
	ui.Column().Style(s.Width(480)).Children(func() {
		game.DailyReward(rewards, claimed, game.DailyRewardOptions{}).OnChange(func() { log(fmt.Sprintf("claimed %d", claimed.Peek())) })
	})
}

func demoGameLobby(log func(string)) {
	players := []game.Seat{{ID: "maya", Name: "Maya Chen", Ready: true, Host: true}, {ID: "daniel", Name: "Daniel Okafor", Ready: true},
		{ID: "priya", Name: "Priya Nair"}, {ID: "lucas", Name: "Lucas Martin", Ready: true}}
	ui.Column().Style(s.Width(440)).Children(func() { game.Lobby(players, 6, game.LobbyOptions{Title: "Hollow Peak raid"}) })
}

func demoGameReadyCheck(log func(string)) {
	ready := ui.NewSignal(false)
	others := []game.Seat{{ID: "maya", Name: "Maya Chen", Ready: true}, {ID: "daniel", Name: "Daniel Okafor", Ready: true},
		{ID: "lucas", Name: "Lucas Martin"}, {ID: "sofia", Name: "Sofia Rossi", Ready: true}}
	ui.Column().Style(s.Width(440)).Children(func() {
		game.ReadyCheck(others, ready, game.ReadyCheckOptions{}).OnChange(func() { log(fmt.Sprintf("ready %v", ready.Peek())) })
	})
}

func demoGameChessClock(log func(string)) {
	left, turn := ui.NewSignal([2]time.Duration{5 * time.Minute, 4*time.Minute + 38*time.Second}), ui.NewSignal(-1)
	ui.Column().Style(s.Width(420)).Children(func() {
		game.ChessClock(left, turn, game.ChessClockOptions{}).OnChange(func() { log(fmt.Sprintf("turn %d", turn.Peek())) })
	})
}

func demoGameSlidePuzzle(log func(string)) {
	tiles := ui.NewSignalFunc([]int{1, 2, 3, 4, 5, 6, 0, 7, 8}, slices.Equal)
	ui.Column().Style(s.Width(340)).Children(func() {
		game.SlidePuzzle(tiles, game.SlidePuzzleOptions{}).OnChange(func() { log(fmt.Sprintf("tiles %v", tiles.Peek())) })
	})
}

func demoGameJoystick(log func(string)) {
	x, y := ui.NewSignal(float32(0)), ui.NewSignal(float32(0))
	ui.Column().Style(s.Width(340), s.Align(s.Center), s.Gap(12)).Children(func() {
		game.Joystick(x, y, game.JoystickOptions{}).OnChange(func() { log(fmt.Sprintf("stick %.2f %.2f", x.Peek(), y.Peek())) })
		ui.Text(func() string { return fmt.Sprintf("x %.2f · y %.2f", x.Get(), y.Get()) }).Style(s.Font("monospace"), s.FontSize(13))
	})
}
