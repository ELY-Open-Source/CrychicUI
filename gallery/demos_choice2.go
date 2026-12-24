package gallery

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var choiceEntries2 = []Entry{
	{271, "Knob", "choice", "Dial dragged or keyed; its arc fills.", demoKnob},
	{272, "StarRating", "choice", "Stars with a hover preview; the chosen star bounces.", demoStarRating},
	{273, "EmojiRating", "choice", "Five faces; the chosen face grows.", demoEmojiRating},
	{274, "NPS", "choice", "0 to 10 scale colored by band.", demoNPS},
	{275, "Likert", "choice", "Disagree to agree scale.", demoLikert},
	{276, "Thumbs", "choice", "Up and down votes; the chosen thumb bounces.", demoThumbs},
	{277, "NumberStepper", "choice", "Minus and plus around a rolling value.", demoNumberStepper},
	{278, "Wheel", "choice", "Picker wheel that snaps and ticks per row.", demoWheel},
	{279, "YesNo", "choice", "Two joined buttons; the answer tints.", demoYesNo},
	{280, "ImageChoice", "choice", "Picture tiles; the chosen one rings.", demoImageChoice},
	{281, "ColorChoice", "choice", "Swatch radios; the chosen one rings.", demoColorChoice},
	{282, "SizeChoice", "choice", "Size boxes; unavailable ones struck.", demoSizeChoice},
	{283, "PlanChoice", "choice", "Plan radio cards with prices.", demoPlanChoice},
	{284, "ChoiceMatrix", "choice", "Rows of radios across shared columns.", demoChoiceMatrix},
	{285, "Ranking", "choice", "Rows dragged into order; rows slide.", demoRanking},
	{286, "IconToggle", "choice", "Pressable icon that swaps when toggled.", demoIconToggle},
	{287, "VisibilityToggle", "choice", "Eye that opens and closes.", demoVisibilityToggle},
	{288, "LockToggle", "choice", "Lock whose shackle lifts.", demoLockToggle},
	{289, "MuteToggle", "choice", "Speaker that mutes and unmutes.", demoMuteToggle},
	{290, "DayToggles", "choice", "Weekday letters toggled on and off.", demoDayToggles},
	{291, "SlotPicker", "choice", "Time slot chips; taken ones dim.", demoSlotPicker},
	{292, "OptionTiles", "choice", "Icon tiles choosing several; checks pop.", demoOptionTiles},
	{293, "TriCheck", "choice", "Check box whose mark morphs to a dash.", demoTriCheck},
	{294, "LabeledSwitch", "choice", "Switch whose inner text cross-fades.", demoLabeledSwitch},
	{295, "PickN", "choice", "Chips limited to n; extra choices shake.", demoPickN},
}

func init() { register(choiceEntries2...) }

func demoKnob(log func(string)) {
	v := ui.NewSignal(40.0)
	choice.Knob("Gain", v, 0, 100, choice.KnobOptions{Step: 5}).OnChange(func() { log(fmt.Sprintf("gain: %.0f", v.Peek())) })
}

func demoStarRating(log func(string)) {
	v := ui.NewSignal(3)
	choice.StarRating("Rating", v, choice.StarRatingOptions{}).OnChange(func() { log(fmt.Sprintf("stars: %d", v.Peek())) })
}

func demoEmojiRating(log func(string)) {
	v := ui.NewSignal(0)
	choice.EmojiRating("Mood", v, choice.EmojiRatingOptions{}).OnChange(func() { log(fmt.Sprintf("mood: %d", v.Peek())) })
}

func demoNPS(log func(string)) {
	v := ui.NewSignal(-1)
	choice.NPS("How likely are you to recommend us?", v, choice.NPSOptions{}).
		OnChange(func() { log(fmt.Sprintf("score: %d", v.Peek())) })
}

func demoLikert(log func(string)) {
	v := ui.NewSignal(-1)
	ui.Box().Style(s.MaxWidth(560)).Children(func() {
		choice.Likert("The setup took little time.", v, choice.LikertOptions{}).
			OnChange(func() { log(fmt.Sprintf("answer: %d", v.Peek())) })
	})
}

func demoThumbs(log func(string)) {
	v := ui.NewSignal(0)
	ui.Row().Style(s.Gap(12)).Children(func() {
		ui.Text("Was this answer useful?")
		choice.Thumbs("Feedback", v, choice.ThumbsOptions{}).OnChange(func() { log(fmt.Sprintf("vote: %d", v.Peek())) })
	})
}

func demoNumberStepper(log func(string)) {
	v := ui.NewSignal(2.0)
	choice.NumberStepper("Guests", v, 1, 12, 1, choice.NumberStepperOptions{}).
		OnChange(func() { log(fmt.Sprintf("guests: %.0f", v.Peek())) })
}

func demoWheel(log func(string)) {
	v := ui.NewSignal("March")
	months := []string{"January", "February", "March", "April", "May", "June", "July", "August"}
	choice.Wheel("Month", months, v).OnChange(func() { log("month: " + v.Peek()) })
}

func demoYesNo(log func(string)) {
	v := ui.NewSignal(-1)
	choice.YesNo("Attending", v, choice.YesNoOptions{}).OnChange(func() { log(fmt.Sprintf("answer: %d", v.Peek())) })
}

func demoImageChoice(log func(string)) {
	v, p := ui.NewSignal("dunes"), photos()
	items := []choice.ImageItem{{ID: "dunes", Label: "Dunes", Image: p[0]}, {ID: "sea", Label: "Sea", Image: p[1]}, {ID: "forest", Label: "Forest", Image: p[2]}}
	choice.ImageChoice("Cover", items, v).OnChange(func() {
		i := slices.IndexFunc(items, func(it choice.ImageItem) bool { return it.ID == v.Peek() })
		log("cover: " + items[i].Label)
	})
}

func demoColorChoice(log func(string)) {
	v, p := ui.NewSignal("accent"), s.Palette
	swatches := []choice.Swatch{{ID: "accent", Name: "Accent", Color: p.Accent}, {ID: "success", Name: "Success", Color: p.Success}, {ID: "warning", Name: "Warning", Color: p.Warning}, {ID: "danger", Name: "Danger", Color: p.Danger}, {ID: "text", Name: "Text", Color: p.Text}}
	choice.ColorChoice("Color", swatches, v).OnChange(func() {
		i := slices.IndexFunc(swatches, func(it choice.Swatch) bool { return it.ID == v.Peek() })
		log("color: " + swatches[i].Name)
	})
}

func demoSizeChoice(log func(string)) {
	v := ui.NewSignal("M")
	choice.SizeChoice("Size", []string{"XS", "S", "M", "L", "XL"}, []string{"XS", "XL"}, v).
		OnChange(func() { log("size: " + v.Peek()) })
}

func demoPlanChoice(log func(string)) {
	v := ui.NewSignal("pro")
	plans := []choice.Plan{
		{ID: "free", Name: "Free", Price: "$0", Period: "/month", Note: "For trying things out."},
		{ID: "pro", Name: "Pro", Price: "$12", Period: "/month", Note: "For one person shipping."},
		{ID: "team", Name: "Team", Price: "$40", Period: "/month", Note: "For five seats or more."},
	}
	ui.Box().Style(s.MaxWidth(640)).Children(func() {
		choice.PlanChoice("Plan", plans, v).OnChange(func() {
			i := slices.IndexFunc(plans, func(p choice.Plan) bool { return p.ID == v.Peek() })
			log("plan: " + plans[i].Name)
		})
	})
}

func demoChoiceMatrix(log func(string)) {
	rows, columns := []string{"Speed", "Price", "Support"}, []string{"Poor", "Fair", "Good"}
	v := ui.NewSignalFunc(map[string]string{}, maps.Equal)
	ui.Box().Style(s.MaxWidth(560)).Children(func() {
		choice.ChoiceMatrix(rows, columns, v).OnChange(func() {
			answers := make([]int, len(rows))
			for i, row := range rows {
				answers[i] = slices.Index(columns, v.Peek()[row])
			}
			log(fmt.Sprintf("answers: %v", answers))
		})
	})
}

func demoRanking(log func(string)) {
	v := ui.NewSignalFunc([]string{"Speed", "Price", "Support", "Design"}, slices.Equal)
	ui.Box().Style(s.MaxWidth(360)).Children(func() {
		choice.Ranking("Priorities", v).OnChange(func() { log("order: " + strings.Join(v.Peek(), ", ")) })
	})
}

func demoIconToggle(log func(string)) {
	v := ui.NewSignal(false)
	choice.IconToggle("Favorite", "heart", "heart-off", v).OnChange(func() { log(fmt.Sprintf("favorite: %v", v.Peek())) })
}

func demoVisibilityToggle(log func(string)) {
	v := ui.NewSignal(false)
	choice.VisibilityToggle("Show password", v).OnChange(func() { log(fmt.Sprintf("visible: %v", v.Peek())) })
}

func demoLockToggle(log func(string)) {
	v := ui.NewSignal(false)
	choice.LockToggle("Unlock layer", v).OnChange(func() { log(fmt.Sprintf("unlocked: %v", v.Peek())) })
}

func demoMuteToggle(log func(string)) {
	v := ui.NewSignal(false)
	choice.MuteToggle("Mute", v).OnChange(func() { log(fmt.Sprintf("muted: %v", v.Peek())) })
}

func demoDayToggles(log func(string)) {
	v := ui.NewSignal([7]bool{1: true, 3: true, 5: true})
	choice.DayToggles("Repeat on", v, choice.DayTogglesOptions{}).OnChange(func() { log(fmt.Sprintf("days: %v", v.Peek())) })
}

func demoSlotPicker(log func(string)) {
	v := ui.NewSignal("")
	slots := []string{"9:00", "9:30", "10:00", "10:30", "11:00", "13:00", "13:30", "14:00"}
	ui.Box().Style(s.MaxWidth(420)).Children(func() {
		choice.SlotPicker("Time", slots, []string{"9:30", "11:00", "13:30"}, v).OnChange(func() { log("slot: " + v.Peek()) })
	})
}

func demoOptionTiles(log func(string)) {
	v := ui.NewSignalFunc([]string{"sleep"}, slices.Equal)
	tiles := []choice.Tile{{ID: "fitness", Label: "Fitness", Icon: "dumbbell"}, {ID: "sleep", Label: "Sleep", Icon: "moon"}, {ID: "focus", Label: "Focus", Icon: "target"}, {ID: "food", Label: "Food", Icon: "apple"}}
	choice.OptionTiles("Goals", tiles, v).OnChange(func() {
		var names []string
		for _, id := range v.Peek() {
			i := slices.IndexFunc(tiles, func(it choice.Tile) bool { return it.ID == id })
			names = append(names, tiles[i].Label)
		}
		log("goals: " + strings.Join(names, ", "))
	})
}

func demoTriCheck(log func(string)) {
	v := ui.NewSignal(choice.TriMixed)
	choice.TriCheck("Select all files", v).OnChange(func() { log(fmt.Sprintf("state: %d", v.Peek())) })
}

func demoLabeledSwitch(log func(string)) {
	v := ui.NewSignal(true)
	choice.LabeledSwitch("Autosave", v, choice.LabeledSwitchOptions{}).
		OnChange(func() { log(fmt.Sprintf("autosave: %v", v.Peek())) })
}

func demoPickN(log func(string)) {
	v := ui.NewSignalFunc([]string{"Go"}, slices.Equal)
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Text("Pick up to three")
		o := choice.PickNOptions{Refused: func() { log("refused: three at most") }}
		choice.PickN("Languages", []string{"Go", "Rust", "Zig", "Swift", "Kotlin", "Elixir"}, 3, v, o).
			OnChange(func() { log("picked: " + strings.Join(v.Peek(), ", ")) })
	})
}
