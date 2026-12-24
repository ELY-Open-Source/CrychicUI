package chat

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestPollMessage(t *testing.T) {
	options := []PollOption{{"pizza", "Pizza"}, {"sushi", "Sushi"}}
	votes, chosen, changed := ui.NewSignalFunc([]int{1, 2}, nil), ui.NewSignal("sushi"), 0
	tt := open(t, func() { counts(PollMessage("Lunch?", options, votes, chosen, PollMessageOptions{}), &changed) }, 500, 300)
	uitest.Settles(t, tt, "bars")
	if !tt.HasText("67%") {
		t.Errorf("texts %q", tt.Texts())
	}
	bar := func(name string) bool {
		r := uitest.Find(t, tt, name)
		a, b := tt.Image().RGBAAt(int(r.X+4), int(r.Y+r.H/2)), tt.Image().RGBAAt(int(r.X+r.W-4), int(r.Y+r.H/2))
		return a != b
	}
	if !bar("Pizza") || !bar("Sushi") {
		t.Error("no bars of the shares")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Pizza")
	if v := votes.Peek(); chosen.Peek() != "pizza" || v[0] != 2 || v[1] != 1 || changed != 1 {
		t.Fatalf("chosen %q votes %v changed %d", chosen.Peek(), v, changed)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Settles(t, tt, "poll")
	if !tt.HasText("67%") || !tt.HasText("33%") || !tt.HasText("3 votes") {
		t.Errorf("texts %q", tt.Texts())
	}
	uitest.Click(t, tt, "Pizza")
	if votes.Peek()[0] != 2 || changed != 1 {
		t.Errorf("revote on the same option: votes %v changed %d", votes.Peek(), changed)
	}
	votes.Set([]int{4, 0})
	tt.Frame()
	uitest.Settles(t, tt, "outside votes")
	if !tt.HasText("100%") || !tt.HasText("4 votes") || bar("Sushi") || changed != 1 {
		t.Errorf("texts %q changed %d after outside votes", tt.Texts(), changed)
	}
	poll := func(options []PollOption, pick string, v ...int) func() {
		return func() {
			PollMessage("q", options, ui.NewSignalFunc(v, nil), ui.NewSignal(pick), PollMessageOptions{})
		}
	}
	const bad = `chat: PollMessage "q" needs a question, options, votes each and a choice or -1`
	rejects(t, bad, poll(options, "", 1))
	rejects(t, bad, poll(options, "z", 1, 1))
	rejects(t, `chat: PollMessage "q" votes must not be negative`, poll(options, "", -1, 0))
	rejects(t, `chat: PollMessage "q" options must not be empty`, poll([]PollOption{{"a", "a"}, {"b", ""}}, "", 0, 0))
	rejects(t, `chat: PollMessage "q" votes must cover the choice`, poll(options, "pizza", 0, 1))
	uitest.Panics(t, `chat: PollMessage "Lunch?" votes must not be negative`, func() { votes.Set([]int{4, -1}) })
}

func TestChannelList(t *testing.T) {
	channels := ui.NewSignalFunc([]Channel{{ID: "g", Name: "general", Unread: 2}, {ID: "r", Name: "random"}, {ID: "d", Name: "design", Unread: 1}}, nil)
	selected, changed := ui.NewSignal("g"), 0
	tt := open(t, func() { counts(ChannelList("Channels", channels, selected), &changed) }, 400, 300)
	uitest.Settles(t, tt, "rows")
	before := uitest.Baseline()
	uitest.Click(t, tt, "random")
	if selected.Peek() != "r" || changed != 1 {
		t.Fatalf("selected %q changed %d", selected.Peek(), changed)
	}
	uitest.Click(t, tt, "random")
	if changed != 1 {
		t.Error("reselecting reported a change")
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Rests(t, tt, "rows")
	next := []Channel{{ID: "g", Name: "general"}, {ID: "r", Name: "random", Unread: 3}}
	selected.Set("g")
	channels.Set(next)
	tt.Frame()
	uitest.Settles(t, tt, "new dot")
	if !tt.Checked("general") || tt.Checked("random") || tt.HasText("design") || changed != 1 {
		t.Errorf("set from outside: texts %q changed %d", tt.Texts(), changed)
	}
	rejects(t, `chat: ChannelList "x" channels need a name and a count`, func() {
		ChannelList("x", []Channel{{Name: "a", Unread: -1}}, ui.NewSignal(""))
	})
	uitest.Panics(t, `chat: ChannelList "Channels" needs a label, channels and a choice or -1`, func() { selected.Set("z") })
}

func TestMembers(t *testing.T) {
	online := ui.NewSignalFunc([]Member{{"ana", "Ana"}, {"kai", "Kai"}}, nil)
	offline := []Member{{"bo", "Bo"}}
	chosen, changed := ui.NewSignal(""), 0
	tt := open(t, func() { counts(Members("Members", online, offline, chosen, MembersOptions{}), &changed) }, 400, 300)
	uitest.Rests(t, tt, "members")
	if !tt.HasText("Online · 2") || !tt.HasText("Offline · 1") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Bo")
	if chosen.Peek() != "bo" || changed != 1 {
		t.Fatalf("chosen %q changed %d", chosen.Peek(), changed)
	}
	uitest.Click(t, tt, "Bo")
	if changed != 1 {
		t.Error("picking the same member reported a change")
	}
	uitest.Cues(t, before, sound.Tap)
	chosen.Set("ana")
	online.Set([]Member{{"ana", "Ana"}})
	tt.Frame()
	if !tt.Checked("Ana") || tt.Checked("Bo") || !tt.HasText("Online · 1") || changed != 1 {
		t.Errorf("set from outside: texts %q changed %d", tt.Texts(), changed)
	}
	none := ui.NewSignal("")
	rejects(t, `chat: Members "x" needs a label, members and a choice or -1`, func() {
		Members("x", []Member(nil), []Member(nil), none, MembersOptions{})
	})
	rejects(t, `chat: Members "x" names must not be empty`, func() { Members("x", []Member{{}}, []Member(nil), none, MembersOptions{}) })
}

func TestOnlineBar(t *testing.T) {
	people := ui.NewSignalFunc([]Member{{"ana", "Ana Reyes"}}, nil)
	tt := open(t, func() { OnlineBar("Online", people) }, 400, 200)
	uitest.Settles(t, tt, "bar")
	if !tt.HasText("AR") {
		t.Errorf("texts %q", tt.Texts())
	}
	people.Set([]Member{{"ana", "Ana Reyes"}, {"kai", "Kai Mori"}})
	tt.Frame()
	uitest.Settles(t, tt, "new avatar")
	if !tt.HasText("KM") || !tt.HasText("AR") {
		t.Errorf("texts %q", tt.Texts())
	}
	rejects(t, `chat: OnlineBar "x" names must be unique and not empty`, func() { OnlineBar("x", []Member{{"1", "a"}, {"2", "a"}}) })
	rejects(t, `chat: OnlineBar "x" needs a label and names`, func() { OnlineBar("x", []Member(nil)) })
}
