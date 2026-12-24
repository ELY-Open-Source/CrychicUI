package mail

import (
	"fmt"
	"hash/fnv"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VoiceMessage is one voicemail and transcript; Length is optional.
type VoiceMessage struct {
	ID, Sender, Time, Transcript string
	Length                       time.Duration
}

// VoicemailOptions word the card and play buttons.
type VoicemailOptions struct{ Title, Play, Pause string }

var (
	playBase = s.Of(middle, s.Size(36))
	playLook = s.Of(sendLook, kept)
)

// Voicemail plays messages by ID, revealing transcripts; cue Toggle.
func Voicemail[V ui.ListValue[VoiceMessage]](messages V, playing *ui.Signal[string], o VoicemailOptions) ui.Element {
	const want = "mail: Voicemail needs messages and valid state"
	read, id := kit.List[VoiceMessage](messages), func(m VoiceMessage) string { return m.ID }
	if read == nil || playing == nil {
		panic(want)
	}
	def(&o.Title, "Voicemail")
	def(&o.Play, "Play")
	def(&o.Pause, "Pause")
	list := listed(read, id, func(all []VoiceMessage) {
		ids, now := column(all, id), playing.Get()
		if len(all) == 0 || now != "" && !slices.Contains(ids, now) {
			panic(want)
		}
		for _, m := range all {
			if m.Sender == "" || m.Time == "" || m.Transcript == "" || m.Length < 0 {
				panic(fmt.Sprintf("mail: Voicemail message %q needs sender, time, and transcript", m.ID))
			}
		}
		unique("Voicemail", ids)
	})
	root := card()
	return root.Children(func() {
		kit.CardHead("voicemail", o.Title, func() { kit.Chip(list.count, s.Palette.TextMuted) })
		ui.Column().Style(filled).Children(func() {
			stagger := kit.Stagger()
			list.each(func(id string, m func() VoiceMessage) {
				on := func() bool { return playing.Get() == id }
				item := ui.Column().BaseStyle(s.Gap(8), s.Padding(10, 12)).
					Style(filled, s.When(func() bool { return !list.last(id) }, below))
				stagger(item).Children(func() {
					voiceLine(id, m, on, o, func() {
						next := id
						if playing.Peek() == id {
							next = ""
						}
						playing.Set(next)
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("Voicemail", "toggled", "index", list.index(id), "playing", next == id)
					})
					layout.Collapse(on, func() {
						text(func() string { return m().Transcript }, 0.8, filled, s.Radius(kit.Radius(1)),
							s.Background(s.Palette.SurfaceHover.Alpha(0.6))).BaseStyle(s.Padding(8, 10))
					})
				})
			})
		})
	})
}

// voiceLine is a message's play button, sender, wave and length.
func voiceLine(id string, m func() VoiceMessage, on func() bool, o VoicemailOptions, play func()) {
	bar(s.Gap(10)).Style(filled).Children(func() {
		b := kit.Press(ui.ButtonBase().BaseStyle(playBase).Style(playLook).Label(pick(on, o.Pause, o.Play)).Checked(on))
		b.OnClick(play).Children(func() { swap(pick(on, "pause", "play"), 14, 0.5) })
		ui.Column().BaseStyle(s.Gap(4)).Style(rest).Children(func() {
			bar(s.Gap(8)).Style(filled).Children(func() {
				text(func() string { return m().Sender }, 0.85, bold, rest, cut)
				quiet(func() string { return m().Time }, 0.7, kept)
			})
			wave(id, func() time.Duration { return m().Length }, on)
		})
		ui.Show(func() bool { return m().Length > 0 }, func() {
			quiet(func() string { return clock(m().Length) }, 0.72, kept)
		})
	})
}

// wave draws a message's bars; playing sweeps them in accent.
func wave(id string, length func() time.Duration, on func() bool) {
	head := spin(func() time.Duration {
		switch d := length(); {
		case !on():
			return 0
		case d > 0:
			return d
		}
		return 8 * time.Second
	}, ui.Linear)
	h := fnv.New64a()
	h.Write([]byte(id))
	seed := h.Sum64()
	bars := ui.Box().BaseStyle(s.Height(24)).Style(filled)
	bars.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		const n = 32
		w, at := r.W/n, seed
		for k := range n {
			at = at*6364136223846793005 + 1442695040888963407
			bh := r.H * (0.25 + 0.75*float32(at>>40)/float32(1<<24))
			ink := s.Palette.Border
			if float32(k)/n < head.Peek() {
				ink = s.Palette.Accent
			}
			p.Fill(ui.Rect{X: r.X + float32(k)*w + w*0.2, Y: r.Y + (r.H-bh)/2, W: w * 0.6, H: bh}, ink, w*0.3)
		}
	}))
	repaint(bars, head.Get)
}
