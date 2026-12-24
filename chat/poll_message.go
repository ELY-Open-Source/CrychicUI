package chat

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PollOption is one answer of a PollMessage.
type PollOption struct{ ID, Text string }

// PollMessageOptions tune a PollMessage.
type PollMessageOptions struct {
	// Total words the vote count, "%d" taking it.
	Total string
}

var (
	pollBase   = s.Of(s.Width(304), s.Gap(6), s.Padding(12))
	answerBase = s.Of(across, kept, s.Gap(8), s.Padding(6, 8))
	answerLook = s.Of(filled, bordered, s.Background(s.Palette.Background), chosen)
)

// PollMessage shows options with vote bars; bars grow.
func PollMessage(question string, options []PollOption, votes *ui.Signal[[]int], chosenID *ui.Signal[string], o PollMessageOptions) ui.Element {
	bad := fmt.Sprintf("chat: PollMessage %q needs a question, options, votes each and a choice or -1", question)
	if question == "" || len(options) == 0 || votes == nil || chosenID == nil {
		panic(bad)
	}
	id := func(p PollOption) string { return p.ID }
	kit.Unique(options, id, fmt.Sprintf("chat: PollMessage %q", question))
	index := func(pick string) int {
		return slices.IndexFunc(options, func(p PollOption) bool { return p.ID == pick })
	}
	counts := ui.NewMemoFunc(func() []int {
		now, pick := votes.Get(), chosenID.Get()
		if len(now) != len(options) || !offers(options, id, pick) {
			panic(bad)
		}
		if i := index(pick); i >= 0 && now[i] == 0 {
			panic(fmt.Sprintf("chat: PollMessage %q votes must cover the choice", question))
		}
		if slices.Min(now) < 0 {
			panic(fmt.Sprintf("chat: PollMessage %q votes must not be negative", question))
		}
		return now
	}, nil)
	counts.Peek()
	for _, p := range options {
		if p.Text == "" {
			panic(fmt.Sprintf("chat: PollMessage %q options must not be empty", question))
		}
	}
	def(&o.Total, "%d votes")
	total := ui.NewMemo(func() int {
		n := 0
		for _, v := range counts.Get() {
			n += v
		}
		return n
	})
	root := surfaced(pollBase, theirLook).FocusGroup(ui.Vertical).Role(ui.RoleGroup).Label(question)
	return root.Children(func() {
		grow := ui.Keyframes([]ui.Keyframe{{}, {At: 500 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		ui.Text(question).Style(bold)
		for i, p := range options {
			share := func() float64 {
				if total.Get() == 0 {
					return 0
				}
				return float64(counts.Get()[i]) / float64(total.Get())
			}
			answer(p.Text, share, func() bool { return chosenID.Get() == p.ID }, grow).OnClick(func() {
				was := chosenID.Peek()
				if was == p.ID {
					return
				}
				next := slices.Clone(votes.Peek())
				if was != "" {
					next[index(was)]--
				}
				next[i]++
				votes.Set(next)
				chosenID.Set(p.ID)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("PollMessage", "voted", "index", i)
			})
		}
		note(func() string { return sprintf(o.Total, total.Get()) }, 0.8).ContentTransition(ui.ContentTransition{})
	})
}

// answer is an option over a bar of its share.
func answer(text string, share func() float64, on func() bool, grow *ui.Animated) ui.Element {
	b := pressable(answerBase, text, answerLook, rounded()).Checked(on)
	part := ui.AnimateTo(func() float32 { return float32(share()) }, ui.Smooth)
	ui.Effect(func() {
		part.Get()
		grow.Get()
		b.Repaint()
	})
	return b.Draw(func(p *ui.Painter, r ui.Rect) {
		bar, radius := part.Peek()*grow.Peek(), p.Theme().Radius
		if bar > 0 {
			kit.Inside(radius, func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * bar, H: r.H}, s.Palette.Accent.Alpha(0.18), radius)
			})(p, r)
		}
	}).Children(func() {
		ui.Show(on, func() { glyph("check").Style(accent) })
		ui.Text(text).Style(restLine)
		kit.Numeric(func() string { return strconv.Itoa(int(share()*100+0.5)) + "%" }).Style(muted, rem(0.85))
	})
}
