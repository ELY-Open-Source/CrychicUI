package gallery

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var motionEntries2 = []Entry{
	{379, "Rings", "motion", "Rings expand and fade from a center.", demoRings},
	{380, "Morph", "motion", "A dot springs into a card and back.", demoMorph},
	{381, "SharedMove", "motion", "A row flies into its detail and back.", demoSharedMove},
	{382, "Shuffle", "motion", "Rows slide to a new order.", demoShuffle},
	{383, "ArriveList", "motion", "New rows slide in; the rest make room.", demoArriveList},
	{384, "Presence", "motion", "Content comes and goes with motion.", demoMotionPresence},
	{385, "Expand", "motion", "Height follows the content.", demoExpand},
	{386, "CrossFade", "motion", "Two contents fade into each other.", demoCrossFade},
	{387, "CardStack", "motion", "Drag the top card away to see the next.", demoCardStack},
	{388, "SwipeActions", "motion", "Drag a row aside to reveal actions.", demoSwipeActions},
	{389, "Throwable", "motion", "Throw the tile; it lands in a slot.", demoThrowable},
	{390, "PullRefresh", "motion", "Pull down past the line to refresh.", demoPullRefresh},
	{391, "Magnet", "motion", "Content leans toward the pointer.", demoMagnet},
	{392, "Follower", "motion", "A dot trails the pointer.", demoFollower},
	{393, "ScrollProgress", "motion", "A bar tracks the scroll.", demoScrollProgress},
	{394, "ScrollFade", "motion", "A header fades as the page scrolls.", demoScrollFade},
	{395, "ScrollReveal", "motion", "Rows rise in as they scroll into view.", demoScrollReveal},
	{396, "Sequence", "motion", "Title, body and action arrive in turn.", demoSequence},
	{397, "KeyPath", "motion", "A dot runs a path of keyframes.", demoKeyPath},
	{398, "ArcCounter", "motion", "An arc draws to a value and counts.", demoArcCounter},
	{399, "Sweep", "motion", "A marker sweeps under a phrase.", demoSweep},
	{400, "UnderlineGrow", "motion", "An underline grows on hover.", demoUnderlineGrow},
	{401, "Wipe", "motion", "Text revealed by a moving clip.", demoWipe},
	{402, "IconSwap", "motion", "An icon swaps with a transition.", demoIconSwap},
	{403, "DrawCheck", "motion", "A check draws itself in.", demoDrawCheck},
	{404, "TextShimmer", "motion", "A sheen passes over text.", demoTextShimmer},
	{405, "Magnify", "motion", "Icons swell near the pointer.", demoMagnify},
}

func init() { register(motionEntries2...) }

func demoRings(log func(string)) { motion.Rings(motion.RingsOptions{}) }

func demoMorph(log func(string)) {
	open := ui.NewSignal(false)
	motion.Morph("Expand", open, func() { ui.Text("Now a card.") }).OnChange(func() { log(fmt.Sprintf("open: %v", open.Peek())) })
}

// place is the index of id in items, or -1.
func place(items []motion.Item, id string) int {
	return slices.IndexFunc(items, func(it motion.Item) bool { return it.ID == id })
}

func demoSharedMove(log func(string)) {
	open, boxes := ui.NewSignal(""), []motion.Item{{ID: "inbox", Text: "Inbox"}, {ID: "drafts", Text: "Drafts"}, {ID: "sent", Text: "Sent"}}
	ui.Column().Style(s.Width(320)).Children(func() {
		motion.SharedMove(boxes, open, func(id string) {
			ui.Text(fmt.Sprintf("%d messages.", 3*place(boxes, id)+4))
		}, motion.SharedMoveOptions{}).OnChange(func() { log(fmt.Sprintf("open: %d", place(boxes, open.Peek()))) })
	})
}

func demoShuffle(log func(string)) {
	people := []motion.Item{{ID: "ada", Text: "Ada"}, {ID: "lin", Text: "Lin"}, {ID: "kai", Text: "Kai"}, {ID: "mo", Text: "Mo"}}
	motion.Shuffle(people, motion.ShuffleOptions{}).OnChange(func() { log("shuffled") })
}

func demoArriveList(log func(string)) {
	n := ui.NewSignal(2)
	ui.Column().Style(s.Gap(12), s.Width(280)).Children(func() {
		ui.Button("New message").OnClick(func() {
			n.Set(n.Peek() + 1)
			log(fmt.Sprintf("messages %d", n.Peek()))
		})
		motion.ArriveList(func() []motion.Item {
			var items []motion.Item
			for i := n.Get(); i > 0; i-- {
				items = append(items, motion.Item{ID: fmt.Sprint(i), Text: fmt.Sprintf("Message %d", i)})
			}
			return items
		})
	})
}

func demoMotionPresence(log func(string)) {
	shown := ui.NewSignal(true)
	ui.Column().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.Button("Toggle").OnClick(func() {
			shown.Set(!shown.Peek())
			log(fmt.Sprintf("shown: %v", shown.Peek()))
		})
		motion.Presence(shown, func() { tile("Here now", 44) })
	})
}

func demoExpand(log func(string)) {
	more := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12), s.Align(s.Start), s.Width(280)).Children(func() {
		ui.Button("More").OnClick(func() {
			more.Set(!more.Peek())
			log(fmt.Sprintf("more: %v", more.Peek()))
		})
		motion.Expand(func() {
			ui.Text("Every part moves.")
			ui.Show(more, func() { ui.Text("Height follows what the box holds, on a spring, with nothing to measure.") })
		})
	})
}

func demoCrossFade(log func(string)) {
	b := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.Button("Swap").OnClick(func() {
			b.Set(!b.Peek())
			log(fmt.Sprintf("second: %v", b.Peek()))
		})
		motion.CrossFade(b, func() { tile("Day", 44) }, func() { tile("Night", 44) })
	})
}

func demoCardStack(log func(string)) {
	top := ui.NewSignal(0)
	ui.Column().Style(s.Gap(12), s.Align(s.Start), s.Width(260)).Children(func() {
		motion.CardStack(numbers(4), itself[int], top, func(card int) { ui.Text(fmt.Sprintf("Card %d of 4", card)) }, motion.CardStackOptions{}).
			OnChange(func() { log(fmt.Sprintf("top %d", top.Peek())) })
		ui.Button("Restack").OnClick(func() {
			top.Set(0)
			log("restacked")
		})
	})
}

func demoSwipeActions(log func(string)) {
	chosen, actions := ui.NewSignal(""), []motion.Item{{ID: "archive", Text: "Archive"}, {ID: "delete", Text: "Delete"}}
	ui.Column().Style(s.Width(340)).Children(func() {
		motion.SwipeActions(actions, chosen, func() {
			ui.Row().Style(s.Padding(14, 16)).Children(func() { ui.Text("Swipe this row left") })
		}).OnChange(func() { log(fmt.Sprintf("action %d", place(actions, chosen.Peek()))) })
	})
}

func demoThrowable(log func(string)) {
	slot := ui.NewSignal(0)
	motion.Throwable("Go", slot, motion.ThrowableOptions{}).OnChange(func() { log(fmt.Sprintf("slot %d", slot.Peek())) })
}

func demoPullRefresh(log func(string)) {
	c, busy, stop := ui.Current(), ui.NewSignal(false), func() {}
	ui.OnCleanup(func() { stop() })
	ui.Column().Style(s.Width(300)).Children(func() {
		motion.PullRefresh(busy, motion.PullRefreshOptions{}, func() {
			ui.Column().Style(s.Gap(8), s.Padding(12)).Children(func() {
				for _, text := range []string{"Morning run", "Lunch with Lin", "Ship the build"} {
					ui.Text(text)
				}
			})
		}).OnChange(func() {
			log("refreshing")
			stop = c.After(1500*time.Millisecond, func() {
				busy.Set(false)
				log("refreshed")
			})
		})
	})
}

func demoMagnet(log func(string)) {
	hover(log, "near", "away", func() { motion.Magnet(func() { tile("Pull me", 44) }) })
}

func demoFollower(log func(string)) {
	hover(log, "following", "resting", func() { motion.Follower(motion.FollowerOptions{Height: 160}) }).Style(s.Width(320))
}

// ends logs the scroll reaching its end or its top.
func ends(st *ui.ScrollState, log func(string)) {
	const top, between, end = 0, 1, 2
	ui.Watch(func() int {
		switch {
		case st.Y() <= 0:
			return top
		case st.MaxY() > 0 && st.Y() >= st.MaxY():
			return end
		}
		return between
	}, func(at, was int) {
		switch {
		case at == top && was != top:
			log("at the top")
		case at == end:
			log("at the end")
		}
	})
}

func demoScrollProgress(log func(string)) {
	st := ui.NewScrollState()
	ends(st, log)
	ui.Column().Style(s.Gap(8), s.Width(300)).Children(func() {
		motion.ScrollProgress("Reading", st)
		ui.ScrollView().TrackScroll(st).Focusable().Label("Reading").Style(s.Height(140), s.Gap(8)).Children(func() {
			for _, i := range numbers(12) {
				ui.Text(fmt.Sprintf("Paragraph %d", i))
			}
		})
	})
}

func demoScrollFade(log func(string)) {
	st := ui.NewScrollState()
	ends(st, log)
	ui.Column().Style(s.Width(300)).Children(func() {
		var header ui.Element
		view := ui.ScrollView().TrackScroll(st).Focusable().Style(s.Height(160), s.Gap(8)).Children(func() {
			motion.ScrollFade(st, motion.ScrollFadeOptions{}, func() { header = ui.Text("Header").Style(bold, s.FontSize(24)) })
			for _, i := range numbers(12) {
				ui.Text(fmt.Sprintf("Line %d", i))
			}
		})
		view.LabelledBy(header)
	})
}

func demoScrollReveal(log func(string)) {
	st := ui.NewScrollState()
	ends(st, log)
	ui.Column().Style(s.Width(300)).Children(func() {
		ui.ScrollView().TrackScroll(st).Focusable().Label("Scroll reveal list").Style(s.Height(180)).Children(func() {
			motion.ScrollReveal(numbers(12), itself[int], func(row int) { tile(fmt.Sprintf("Row %d", row), 40) })
		})
	})
}

func demoSequence(log func(string)) {
	run := ui.NewSignal(uint64(0))
	ui.Column().Style(s.Gap(12), s.Align(s.Start), s.Width(320)).Children(func() {
		ui.Button("Replay").OnClick(func() {
			run.Set(run.Peek() + 1)
			log(fmt.Sprintf("run %d", run.Peek()))
		})
		motion.Sequence(run.Get, "Welcome", "Three short steps to start.", motion.SequenceOptions{OnAction: func() { log("continue") }})
	})
}

func demoKeyPath(log func(string)) { motion.KeyPath() }

func demoArcCounter(log func(string)) {
	v := ui.NewSignal(72.0)
	ui.Row().Style(s.Gap(16)).Children(func() {
		motion.ArcCounter("Score", v, 100, motion.ArcCounterOptions{})
		ui.Button("New score").OnClick(func() {
			v.Set(math.Mod(v.Peek()+37, 101))
			log(fmt.Sprintf("score %.0f", v.Peek()))
		})
	})
}

func demoSweep(log func(string)) {
	trigger(log, "Mark", func(run *ui.Signal[uint64]) { motion.Sweep(run.Get, "The part that matters") })
}

func demoUnderlineGrow(log func(string)) {
	hover(log, "underline", "plain", func() { motion.UnderlineGrow("Read the story") }).Style(s.AlignSelf(s.Start))
}

func demoWipe(log func(string)) {
	trigger(log, "Wipe again", func(run *ui.Signal[uint64]) { motion.Wipe(run.Get, "Revealed, left to right.") })
}

func demoIconSwap(log func(string)) {
	day := ui.NewSignal(true)
	ui.Row().Style(s.Gap(16)).Children(func() {
		motion.IconSwap(func() string {
			if day.Get() {
				return "sun"
			}
			return "moon"
		})
		ui.Button("Swap").OnClick(func() {
			day.Set(!day.Peek())
			log(fmt.Sprintf("day: %v", day.Peek()))
		})
	})
}

func demoDrawCheck(log func(string)) {
	trigger(log, "Save", func(run *ui.Signal[uint64]) { motion.DrawCheck("Saved", run.Get) })
}

func demoTextShimmer(log func(string)) { motion.TextShimmer("Loading your feed…") }

func demoMagnify(log func(string)) {
	picked := ui.NewSignal("")
	items := []motion.MagnifyItem{{ID: "home", Icon: "house", Label: "Home"}, {ID: "mail", Icon: "mail", Label: "Mail"},
		{ID: "camera", Icon: "camera", Label: "Camera"}, {ID: "music", Icon: "music", Label: "Music"},
		{ID: "settings", Icon: "settings", Label: "Settings"}}
	motion.Magnify(items, picked).OnChange(func() {
		i := slices.IndexFunc(items, func(it motion.MagnifyItem) bool { return it.ID == picked.Peek() })
		log("picked " + items[i].Label)
	})
}
