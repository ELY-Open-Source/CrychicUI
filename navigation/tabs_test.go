package navigation

import (
	"fmt"
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestTabsSlide(t *testing.T) {
	names, ran := []string{"One", "Two", "Three"}, 0
	for name, build := range map[string]func(string, []string, *ui.Signal[string]) ui.Element{
		"UnderlineTabs": UnderlineTabs, "PillTabs": PillTabs, "VerticalTabs": VerticalTabs,
	} {
		ran++
		active, changed, heard := ui.NewSignal("One"), 0, ""
		tt := open(t, func() { build("Tabs", names, active).OnChange(func() { changed++; heard = active.Peek() }) }, 500, 300)
		before := uitest.Baseline()
		uitest.Click(t, tt, "Two")
		if active.Peek() != "Two" || heard != "Two" || changed != 1 || !moving(tt) {
			t.Errorf("%s: active %q, heard %q, changed %d, sliding %v", name, active.Peek(), heard, changed, moving(tt))
		}
		uitest.Rests(t, tt, name)
		key := ui.KeyRight
		if name == "VerticalTabs" {
			key = ui.KeyDown
		}
		tt.Key(0, key)
		if active.Peek() != "Three" {
			t.Errorf("%s: key moved to %q", name, active.Peek())
		}
		uitest.Cues(t, before, sound.Select, sound.Select)
		active.Set("One")
		tt.Frame()
		if !tt.Checked("One") || tt.Checked("Three") || changed != 2 {
			t.Errorf("%s from outside: One %v, changed %d", name, tt.Checked("One"), changed)
		}
	}
	if ran != 3 {
		t.Errorf("ran %d cases", ran)
	}
}

func tabNames(list []Tab) []string {
	var out []string
	for _, t := range list {
		out = append(out, t.Name)
	}
	return out
}

func TestClosableTabs(t *testing.T) {
	files, active, changed := ui.NewSignalFunc([]Tab{{"a", "A"}, {"b", "B"}, {"c", "C"}}, slices.Equal), ui.NewSignal("b"), 0
	tt := open(t, func() { ClosableTabs("Files", files, active, ClosableTabsOptions{}).OnChange(tally(&changed)) }, 700, 100)
	uitest.Click(t, tt, "A")
	if active.Peek() != "a" || changed != 1 {
		t.Errorf("pick A: active %q, changed %d", active.Peek(), changed)
	}
	active.Set("b")
	uitest.Rests(t, tt, "picked")
	if !tt.Checked("B") || changed != 1 {
		t.Errorf("from outside: B %v, changed %d", tt.Checked("B"), changed)
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Close C")
	if !slices.Equal(tabNames(files.Peek()), []string{"A", "B"}) || active.Peek() != "b" || changed != 2 {
		t.Errorf("close C: %v, active %q, changed %d", files.Peek(), active.Peek(), changed)
	}
	uitest.Click(t, tt, "Close B")
	if !slices.Equal(tabNames(files.Peek()), []string{"A"}) || active.Peek() != "a" {
		t.Errorf("close the active last: %v, active %q", files.Peek(), active.Peek())
	}
	uitest.Click(t, tt, "New tab")
	now := files.Peek()
	if !slices.Equal(tabNames(now), []string{"A", "Untitled 2"}) || active.Peek() != now[1].ID {
		t.Errorf("add: %v, active %q", now, active.Peek())
	}
	uitest.Cues(t, before, sound.Close, sound.Close, sound.Pop)
	uitest.Settles(t, tt, "added")
	uitest.Click(t, tt, "Close A")
	uitest.Settles(t, tt, "closed A")
	uitest.Click(t, tt, "Close Untitled 2")
	if len(files.Peek()) != 0 || active.Peek() != "" || changed != 6 {
		t.Errorf("close all: %v, active %q, changed %d", files.Peek(), active.Peek(), changed)
	}
	uitest.Rests(t, tt, "ClosableTabs")
	uitest.Click(t, tt, "New tab")
	if !tt.HasText("Untitled 1") {
		t.Errorf("add to none: %q", tt.Texts())
	}
	twins := ui.NewSignalFunc([]Tab{{"1", "A"}, {"2", "A"}}, slices.Equal)
	open(t, func() { ClosableTabs("x", twins, ui.NewSignal("1"), ClosableTabsOptions{}) }, 400, 100)
}

func TestScrollTabs(t *testing.T) {
	var names []string
	for i := range 20 {
		names = append(names, fmt.Sprintf("Tab %d", i+1))
	}
	active, changed, backs, forths := ui.NewSignal("Tab 1"), 0, 0, 0
	tt := open(t, func() {
		ScrollTabs("Tabs", names, active, ScrollTabsOptions{OnBack: tally(&backs), OnForth: tally(&forths)}).OnChange(tally(&changed))
	}, 400, 100)
	uitest.Rests(t, tt, "ScrollTabs")
	uitest.Click(t, tt, "Tab 2")
	if active.Peek() != "Tab 2" || changed != 1 {
		t.Errorf("pick: active %q, changed %d", active.Peek(), changed)
	}
	uitest.Rests(t, tt, "picked")
	first := uitest.Find(t, tt, "Tab 1").X
	before := uitest.Baseline()
	uitest.Click(t, tt, "Scroll forward")
	scrolls(t, tt, "scrolling")
	if uitest.Find(t, tt, "Tab 1").X >= first {
		t.Error("the tabs did not scroll")
	}
	uitest.Click(t, tt, "Scroll back")
	scrolls(t, tt, "scrolling back")
	if uitest.Find(t, tt, "Tab 1").X != first {
		t.Error("the tabs did not scroll back")
	}
	if backs != 1 || forths != 1 {
		t.Errorf("arrows reported %d and %d clicks", backs, forths)
	}
	uitest.Cues(t, before, sound.Tap, sound.Tap)
	width := uitest.Find(t, tt, "Tab 1").W
	uitest.Click(t, tt, "Tab 1")
	tt.Key(0, ui.KeyEnd)
	uitest.Rests(t, tt, "End")
	if active.Peek() != "Tab 20" {
		t.Errorf("End: active %q", active.Peek())
	}
	tt.Key(0, ui.KeyHome)
	uitest.Rests(t, tt, "Home")
	if active.Peek() != "Tab 1" || uitest.Find(t, tt, "Tab 1").W != width {
		t.Errorf("Home: active %q, Tab 1 shows %v of %v", active.Peek(), uitest.Find(t, tt, "Tab 1").W, width)
	}
	active.Set("Tab 20")
	uitest.Rests(t, tt, "from outside")
	if r := uitest.Find(t, tt, "Tab 20"); r.X+r.W > 400 {
		t.Errorf("from outside: the active tab stays out of view at %v", r)
	}
}
