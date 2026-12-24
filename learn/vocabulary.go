package learn

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Word is a term; Tone is Hz, 0 for none.
type Word struct {
	ID, Term, Reading, Meaning, Example string
	Tone                                float64
}

// VocabularyOptions word the list; Played, if set, counts tones.
type VocabularyOptions struct {
	Title, Count, Listen string
	Played               *ui.Signal[int]
}

// tonePlayed is how long a played tone shows.
const tonePlayed = 300 * time.Millisecond

var (
	termBase = s.Of(across, s.Gap(10), s.Padding(8, 10))
	toneBase = s.Of(centered, s.Size(36))
)

// Vocabulary lists words; a row opens its example; cue Tap.
func Vocabulary[V ui.ListValue[Word]](words V, open *ui.Signal[string], o VocabularyOptions) ui.Element {
	def(&o.Title, "Vocabulary")
	bad := fmt.Sprintf("learn: Vocabulary %q needs words and an open row in range", o.Title)
	read := kit.List[Word](words)
	if open == nil || read == nil {
		panic(bad)
	}
	all := listed(fmt.Sprintf("learn: Vocabulary %q", o.Title), read, func(w Word) string { return w.ID }, func(all []Word) {
		if len(all) == 0 {
			panic(bad)
		}
		for _, w := range all {
			if blank(w.Meaning) || w.Tone != 0 && !(w.Tone >= 20 && w.Tone <= 20000) {
				panic(fmt.Sprintf("learn: Vocabulary %q needs a meaning and a tone of 0 or 20–20000 Hz", w.Term))
			}
		}
		unique("Vocabulary", column(all, func(w Word) string { return w.Term }))
		unique("Vocabulary", column(all, func(w Word) string { return w.ID }))
	})
	ui.Effect(func() {
		if open.Get() != "" && all.index(open.Get()) < 0 || o.Played != nil && o.Played.Get() < 0 {
			panic(bad)
		}
	})
	def(&o.Count, "%d words")
	def(&o.Listen, "Listen to %s")
	root := card().Role(ui.RoleList).Label(o.Title)
	toggle := func(id string) {
		if open.Peek() == id {
			id = ""
		}
		open.Set(id)
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("Vocabulary", "opened", "row", all.index(id))
	}
	listen := func(id string) {
		sound.PlayNote(all.find(id).Tone)
		if o.Played != nil && o.Played.Peek() < math.MaxInt {
			o.Played.Set(o.Played.Peek() + 1)
			root.SetChanged()
		}
		kit.Log("Vocabulary", "listened", "row", all.index(id))
	}
	return root.Children(func() {
		kit.CardHead("languages", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Count, len(all.all.Get())) }, s.Palette.Accent)
		})
		ui.Column().BaseStyle(s.Gap(4), s.Padding(8)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			all.each(func(id string, word func() Word, _ func() int) {
				on := func() bool { return open.Get() == id }
				item := ui.Column().Style(filled, eased, s.Radius(kit.Radius(1)),
					s.Background(either(on, s.Palette.Accent.Alpha(0.07), s.Palette.Background)))
				arrive(item).Children(func() {
					ui.Box().BaseStyle(across, s.Gap(4)).Style(filled).Children(func() {
						wordButton(word, on, func() { toggle(id) })
						ui.Show(func() bool { return word().Tone != 0 }, func() {
							toneButton(func() string { return fmt.Sprintf(o.Listen, word().Term) }, func() { listen(id) })
						})
					})
					layout.Collapse(func() bool { return on() && word().Example != "" }, func() { wordExample(word) })
				})
			})
		})
	})
}

// wordButton is a term, its reading and its meaning.
func wordButton(word func() Word, on func() bool, toggle func()) {
	term := func() string { return word().Term }
	b := kit.Press(ui.ButtonBase().BaseStyle(termBase).Style(flexible, s.Radius(kit.Radius(1)),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Checked(s.Background(s.Palette.SurfaceHover.Alpha(0))))).
		Label(term).Checked(on).OnClick(toggle)
	b.Children(func() {
		ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
			ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
				ui.Text(term).BaseStyle(s.MaxWidth(144)).Style(rem(0.95), bold, kept, s.SingleLine(true))
				ui.Show(func() bool { return word().Reading != "" }, func() {
					kit.Muted(func() string { return word().Reading }).Style(rem(0.72), restLine)
				})
			})
			kit.Muted(func() string { return word().Meaning }).Style(rem(0.78), filled)
		})
		chevron(on)
	})
}

// toneButton plays a word's tone, bumping its icon.
func toneButton(label func() string, play func()) {
	c, fresh, stop := ui.Current(), ui.NewSignal(false), func() {}
	ui.OnCleanup(func() { stop() })
	b := kit.Press(ui.ButtonBase().BaseStyle(toneBase).Style(kept, round, s.TextColor(s.Palette.Accent),
		s.Background(either(fresh.Get, s.Palette.Accent.Alpha(0.22), s.Palette.Accent.Alpha(0.1))),
		s.Hover(s.Background(s.Palette.Accent.Alpha(0.22))))).Label(label)
	b.OnClick(func() {
		play()
		fresh.Set(true)
		stop()
		stop = c.After(tonePlayed, func() { fresh.Set(false) })
	})
	b.Children(func() { popped(glyph("volume-2", 16), fresh.Get, 1.25) })
}

// wordExample is a quoted sentence beside a bar.
func wordExample(word func() Word) {
	ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(8), s.Padding(0, 12, 10, 12)).Style(filled).Children(func() {
		ui.Box().BaseStyle(s.Width(3)).Style(kept, round, s.Background(s.Palette.Accent.Alpha(0.5)))
		ui.Text(func() string { return word().Example }).
			Style(rem(0.78), flexible, s.TextColor(blend(s.Palette.Text, s.Palette.TextMuted, 0.3)))
	})
}
