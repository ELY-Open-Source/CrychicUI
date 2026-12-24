package project

import (
	"fmt"
	"math"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VoteCard is one card to vote for.
type VoteCard struct{ ID, Text string }

// VoteOptions word the card; Vote formats each button's label.
type VoteOptions struct{ Title, Vote, Total, One, Top string }

// ballot is checked cards with their counts.
type ballot struct {
	cards      []VoteCard
	votes      []int
	total, top int
}

func (b ballot) count(id string) int {
	i := slices.IndexFunc(b.cards, func(card VoteCard) bool { return card.ID == id })
	if i < 0 {
		return 0
	}
	return b.votes[i]
}

// Vote adds dot votes on cards; cue Pop.
func Vote[V ui.ListValue[VoteCard]](cards V, votes *ui.Signal[[]int], o VoteOptions) ui.Element {
	def(&o.Title, "Dot vote")
	def(&o.Vote, "Vote for %s")
	def(&o.Total, "%d votes")
	def(&o.One, "1 vote")
	def(&o.Top, "Top")
	bad := fmt.Sprintf("project: Vote %q needs one count per card", o.Title)
	read := kit.List[VoteCard](cards)
	if read == nil || votes == nil {
		panic(bad)
	}
	id := func(card VoteCard) string { return card.ID }
	now := ui.NewMemoFunc(func() ballot {
		b := ballot{cards: read(), votes: votes.Get()}
		if len(b.cards) == 0 || len(b.votes) != len(b.cards) {
			panic(bad)
		}
		texts := make([]string, len(b.cards))
		for i, card := range b.cards {
			texts[i] = card.Text
		}
		unique("Vote", texts)
		kit.Unique(b.cards, id, fmt.Sprintf("project: Vote %q", o.Title))
		for i, n := range b.votes {
			if n < 0 || b.total > math.MaxInt-n {
				panic(fmt.Sprintf("project: Vote %q has an invalid count %d for %q", o.Title, n, texts[i]))
			}
			b.total += n
			b.top = max(b.top, n)
		}
		return b
	}, nil)
	root := card()
	add := func(k string) {
		b := now.Get()
		if b.total == math.MaxInt {
			return
		}
		i := slices.IndexFunc(b.cards, func(card VoteCard) bool { return card.ID == k })
		all := slices.Clone(votes.Peek())
		all[i]++
		votes.Set(all)
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("Vote", "voted", "index", i, "count", all[i])
	}
	return root.Children(func() {
		kit.CardHead("vote", o.Title, func() {
			kit.Chip(func() string {
				if n := now.Get().total; n != 1 {
					return fmt.Sprintf(o.Total, n)
				}
				return o.One
			}, s.Palette.Accent)
		})
		ui.Column().BaseStyle(s.Gap(6), s.Padding(10)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(func() []VoteCard { return now.Get().cards }, id, func(k string, card func() VoteCard) {
				text, n := func() string { return card().Text }, func() int { return now.Get().count(k) }
				lead := func() bool { return n() > 0 && n() == now.Get().top }
				row := ui.Box().BaseStyle(across, s.Gap(10), s.Padding(8, 10)).Style(filled, s.Radius(kit.Radius(1)), eased,
					s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
					s.When(lead, s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.06))))
				arrive(row).Children(func() {
					ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
						ui.Box().BaseStyle(across, s.Gap(6)).Style(filled).Children(func() {
							ui.Text(text).Style(rem(0.82), flexible)
							ui.Show(lead, func() { kit.Arrive(kit.Chip(o.Top, s.Palette.Accent), kit.From{Scale: 0.7, Fade: 1}, 0) })
						})
						ui.Box().BaseStyle(across, s.Gap(4)).Children(func() {
							places(func() int { return min(n(), 5) }, func(int) {
								kit.Arrive(ui.Box().BaseStyle(s.Size(10)).Style(s.Radius(999), s.Background(s.Palette.Accent)), kit.From{Scale: 0.3, Fade: 1}, 0)
							})
							ui.Show(func() bool { return n() > 5 }, func() {
								kit.Muted(func() string { return fmt.Sprintf("+%d", n()-5) }).Style(rem(0.7), kept)
							})
						})
					})
					kit.Numeric(func() string { return fmt.Sprint(n()) }).Style(rem(0.95), bold, kept, s.TextColor(s.Palette.Text),
						s.When(lead, s.TextColor(s.Palette.Accent)))
					kit.Press(ui.ButtonBase().BaseStyle(centered, s.Size(32)).Style(kept, s.Radius(999), s.TextColor(s.Palette.Accent),
						s.Background(s.Palette.Accent.Alpha(0.12)), s.Hover(s.Background(s.Palette.Accent.Alpha(0.22))))).
						Label(func() string { return fmt.Sprintf(o.Vote, text()) }).
						Disabled(func() bool { return now.Get().total == math.MaxInt }).
						OnClick(func() { add(k) }).Children(func() { glyph("plus", 16) })
				})
			})
		})
	})
}
