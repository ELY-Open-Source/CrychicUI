package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/game"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var gameEntries = []Entry{
	{ID: 1301, Name: "Dice", Category: "game", Summary: "Die rolls with tumble; cue Drop.", Demo: demoGameDice},
	{ID: 1302, Name: "Coin", Category: "game", Summary: "Coin flips; cue Pop.", Demo: demoGameCoin},
	{ID: 1303, Name: "SpinWheel", Category: "game", Summary: "Wheel spins to a slice; cue Tick per slice.", Demo: demoGameSpinWheel},
	{ID: 1304, Name: "Scoreboard", Category: "game", Summary: "Two scores that roll; cue Pop.", Demo: demoGameScoreboard},
	{ID: 1305, Name: "Leaderboard", Category: "game", Summary: "Ranks with movement arrows.", Demo: demoGameLeaderboard},
	{ID: 1306, Name: "HealthBar", Category: "game", Summary: "HP bar with damage trail.", Demo: demoGameHealthBar},
	{ID: 1307, Name: "XPBar", Category: "game", Summary: "XP bar with level up; cue Success.", Demo: demoGameXPBar},
	{ID: 1308, Name: "Inventory", Category: "game", Summary: "Item slots; drag moves; cue Drop.", Demo: demoGameInventory},
	{ID: 1309, Name: "ItemTip", Category: "game", Summary: "Item card with stats.", Demo: demoGameItemTip},
	{ID: 1310, Name: "Achievements", Category: "game", Summary: "Locked and unlocked list.", Demo: demoGameAchievements},
	{ID: 1311, Name: "Quests", Category: "game", Summary: "Quest log with progress.", Demo: demoGameQuests},
	{ID: 1312, Name: "TurnTimer", Category: "game", Summary: "Ring timer for a turn; cue Warning.", Demo: demoGameTurnTimer},
	{ID: 1313, Name: "Hand", Category: "game", Summary: "Fanned cards; hover lifts; cue Swipe.", Demo: demoGameHand},
	{ID: 1314, Name: "PlayingCard", Category: "game", Summary: "Card that flips; cue Swipe.", Demo: demoGamePlayingCard},
	{ID: 1315, Name: "TicTacToe", Category: "game", Summary: "Board with win line; cue Pop, Success.", Demo: demoGameTicTacToe},
}

func init() { register(gameEntries...) }

func demoGameDice(log func(string)) {
	faces := ui.NewSignalFunc([]int{3, 5}, slices.Equal)
	ui.Column().Style(s.Width(360)).Children(func() {
		game.Dice(faces, game.DiceOptions{}).OnChange(func() { log(fmt.Sprintf("rolled %v", faces.Peek())) })
	})
}

func demoGameCoin(log func(string)) {
	heads := ui.NewSignal(true)
	ui.Column().Style(s.Width(340)).Children(func() {
		game.Coin(heads, game.CoinOptions{}).OnChange(func() { log(fmt.Sprintf("flipped heads=%v", heads.Peek())) })
	})
}

func demoGameSpinWheel(log func(string)) {
	picked := ui.NewSignal("")
	var prizes []game.WheelSlice
	for _, name := range []string{"50 coins", "Gem", "Spin again", "100 coins", "Shield", "Mystery box"} {
		prizes = append(prizes, game.WheelSlice{ID: name, Text: name})
	}
	ui.Column().Style(s.Width(400)).Children(func() {
		game.SpinWheel(prizes, picked, game.SpinWheelOptions{}).OnChange(func() { log("spun to " + picked.Peek()) })
	})
}

func demoGameScoreboard(log func(string)) {
	teams := ui.NewSignal([2]game.Team{{Name: "Kiln Comets", Score: 3}, {Name: "Glaze Giants", Score: 2}})
	ui.Column().Style(s.Width(420)).Children(func() {
		game.Scoreboard(teams, game.ScoreboardOptions{Period: "Q3"}).OnChange(func() {
			log(fmt.Sprintf("score %d-%d", teams.Peek()[0].Score, teams.Peek()[1].Score))
		})
	})
}

func demoGameLeaderboard(log func(string)) {
	players := []game.Player{
		{ID: "priya", Name: "Priya Nair", Score: 18_420, Prev: 2},
		{ID: "maya", Name: "Maya Chen", Score: 17_905, Prev: 1},
		{ID: "lucas", Name: "Lucas Martin", Score: 15_310, Prev: 3},
		{ID: "sofia", Name: "Sofia Rossi", Score: 12_880},
		{ID: "daniel", Name: "Daniel Okafor", Score: 11_045, Prev: 4},
	}
	ui.Column().Style(s.Width(480)).Children(func() { game.Leaderboard(players, game.LeaderboardOptions{Title: "Season 4"}) })
}

func demoGameHealthBar(log func(string)) {
	hp := ui.NewSignal(96.0)
	set := func(to float64) {
		hp.Set(to)
		log(fmt.Sprintf("hp %.0f", to))
	}
	ui.Column().Style(s.Width(380), s.Gap(12)).Children(func() {
		game.HealthBar(hp, 120, game.HealthBarOptions{})
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("Take 30 damage").OnClick(func() { set(max(0, hp.Peek()-30)) })
			ui.Button("Drink potion").OnClick(func() { set(min(120, hp.Peek()+40)) })
		})
	})
}

func demoGameXPBar(log func(string)) {
	level, xp := ui.NewSignal(11.0), ui.NewSignal(2_150.0)
	ui.Column().Style(s.Width(440), s.Gap(12)).Children(func() {
		game.XPBar(level, xp, 3_000, game.XPBarOptions{})
		ui.Button("Finish quest (+600 XP)").OnClick(func() {
			to := xp.Peek() + 600
			if to >= 3_000 {
				to -= 3_000
				level.Set(level.Peek() + 1)
			}
			xp.Set(to)
			log(fmt.Sprintf("level %.0f xp %.0f", level.Peek(), to))
		})
	})
}

func demoGameInventory(log func(string)) {
	all := make([]game.Item, 10)
	all[0] = game.Item{ID: "sword", Name: "Ember sword", Icon: "sword", Count: 1, Rarity: game.Epic}
	all[1] = game.Item{ID: "shield", Name: "Oak shield", Icon: "shield", Count: 1, Rarity: game.Uncommon}
	all[2] = game.Item{ID: "potion", Name: "Healing potion", Icon: "flask-conical", Count: 5, Rarity: game.Common}
	all[4] = game.Item{ID: "moonstone", Name: "Moonstone", Icon: "gem", Count: 2, Rarity: game.Rare}
	all[6] = game.Item{ID: "crown", Name: "Crown of ash", Icon: "crown", Count: 1, Rarity: game.Legendary}
	all[7] = game.Item{ID: "map", Name: "Old map", Icon: "map", Count: 1, Rarity: game.Common}
	slots := ui.NewSignalFunc(all, slices.Equal)
	ui.Column().Style(s.Width(440)).Children(func() {
		game.Inventory(slots, game.InventoryOptions{}).OnChange(func() { log("inventory rearranged") })
	})
}

func demoGameItemTip(log func(string)) {
	item := game.ItemDetail{Name: "Ember sword", Kind: "One-handed sword", Icon: "sword", Rarity: game.Epic, Level: 12,
		Text: "Forged in the kiln at Hollow Peak. Warm to the touch.",
		Stats: []game.Stat{{ID: "damage", Name: "Damage", Value: 48, Delta: 12}, {ID: "speed", Name: "Speed", Value: 1, Delta: 0},
			{ID: "fire", Name: "Fire", Value: 15, Delta: 15}, {ID: "durability", Name: "Durability", Value: 80, Delta: -20}}}
	ui.Column().Style(s.Width(340)).Children(func() { game.ItemTip(func() game.ItemDetail { return item }, game.ItemTipOptions{}) })
}

func demoGameAchievements(log func(string)) {
	list := []game.Achievement{
		{ID: "steps", Name: "First steps", Text: "Finish the tutorial.", Icon: "footprints", Unlocked: true, When: "Oct 2"},
		{ID: "dragon", Name: "Dragon slayer", Text: "Defeat the ember drake.", Icon: "flame", Unlocked: true, When: "Oct 19"},
		{ID: "gems", Name: "Collector", Text: "Find 50 gems.", Icon: "gem", Goal: 50, Progress: 34},
		{ID: "dungeon", Name: "Untouchable", Text: "Clear a dungeon without damage.", Icon: "shield", Goal: 1},
		{ID: "map", Name: "Cartographer", Text: "Discover every region.", Icon: "map", Goal: 12, Progress: 9},
	}
	ui.Column().Style(s.Width(460)).Children(func() { game.Achievements(list, game.AchievementsOptions{}) })
}

func demoGameQuests(log func(string)) {
	tracked := ui.NewSignal("drake")
	quests := []game.Quest{
		{ID: "drake", Title: "The ember drake", Reward: "800 XP · Ember sword", Steps: []game.QuestStep{
			{ID: "smith", Text: "Speak to the smith", Done: true}, {ID: "cave", Text: "Find the cave entrance", Done: true}, {ID: "fight", Text: "Defeat the drake"}}},
		{ID: "shipment", Title: "Lost shipment", Reward: "250 coins", Steps: []game.QuestStep{
			{ID: "road", Text: "Search the old road"}, {ID: "crates", Text: "Return the crates"}}},
		{ID: "gift", Title: "A gift for Maya", Reward: "Friendship +1", Steps: []game.QuestStep{
			{ID: "flowers", Text: "Gather moonflowers", Done: true}, {ID: "bouquet", Text: "Deliver the bouquet", Done: true}}},
	}
	ui.Column().Style(s.Width(460)).Children(func() {
		game.Quests(quests, tracked, game.QuestsOptions{}).OnChange(func() {
			title := ""
			for _, q := range quests {
				if q.ID == tracked.Peek() {
					title = q.Title
				}
			}
			log("tracking " + title)
		})
	})
}

func demoGameTurnTimer(log func(string)) {
	end := ui.NewSignal(ui.Current().Now().Add(45 * time.Second))
	ui.Column().Style(s.Width(380)).Children(func() {
		game.TurnTimer("Maya", end.Get, time.Minute, game.TurnTimerOptions{})
	})
}

func demoGameHand(log func(string)) {
	picked := ui.NewSignal("")
	cards := []game.Card{{ID: "9h", Rank: "9", Suit: game.SuitHearts}, {ID: "jc", Rank: "J", Suit: game.SuitClubs},
		{ID: "qd", Rank: "Q", Suit: game.SuitDiamonds}, {ID: "ks", Rank: "K", Suit: game.SuitSpades}, {ID: "ah", Rank: "A", Suit: game.SuitHearts}}
	ui.Column().Style(s.Width(420), s.Align(s.Center)).Children(func() {
		game.Hand(cards, picked, game.HandOptions{}).OnChange(func() {
			log(fmt.Sprintf("picked %d", slices.IndexFunc(cards, func(k game.Card) bool { return k.ID == picked.Peek() })))
		})
	})
}

func demoGamePlayingCard(log func(string)) {
	a, b := ui.NewSignal(true), ui.NewSignal(false)
	ui.Row().Style(s.Width(340), s.Gap(16), s.Justify(s.Center)).Children(func() {
		game.PlayingCard(game.Card{Rank: "A", Suit: game.SuitSpades}, a, game.PlayingCardOptions{}).
			OnChange(func() { log(fmt.Sprintf("ace up=%v", a.Peek())) })
		game.PlayingCard(game.Card{Rank: "Q", Suit: game.SuitHearts}, b, game.PlayingCardOptions{}).
			OnChange(func() { log(fmt.Sprintf("queen up=%v", b.Peek())) })
	})
}

func demoGameTicTacToe(log func(string)) {
	board := ui.NewSignal([9]game.Mark{game.MarkX, game.Blank, game.MarkO, game.Blank, game.MarkX, game.Blank, game.Blank, game.MarkO, game.Blank})
	ui.Column().Style(s.Width(360)).Children(func() {
		game.TicTacToe(board, game.TicTacToeOptions{}).OnChange(func() {
			n := 0
			for _, m := range board.Peek() {
				if m != game.Blank {
					n++
				}
			}
			log(fmt.Sprintf("marks %d", n))
		})
	})
}
