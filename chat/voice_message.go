package chat

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/media"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VoiceMessageOptions name the actions.
type VoiceMessageOptions struct {
	Play, Pause, Waveform string
}

// VoiceMessage is play, a waveform and the time left.
func VoiceMessage(label string, levels []float64, length time.Duration, playing *ui.Signal[bool], o VoiceMessageOptions) ui.Element {
	if label == "" || len(levels) == 0 || length <= 0 || playing == nil {
		panic(fmt.Sprintf("chat: VoiceMessage %q needs a label, levels, a length and playing", label))
	}
	def(&o.Play, "Play")
	def(&o.Pause, "Pause")
	def(&o.Waveform, "Waveform")
	root := shellRow(8).Style(s.Width(kit.Space(70))).Label(label)
	at := playhead(playing, length, func() {
		playing.Set(false)
		root.SetChanged()
		kit.Log("VoiceMessage", "ended")
	})
	name := pick(playing.Get, o.Pause, o.Play)
	return kit.Arrive(root, rising, 0).Children(func() {
		pressable(roundBase, name, pill, hovering).Tooltip(name).OnClick(func() {
			playing.Set(!playing.Peek())
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("VoiceMessage", "playing", "on", playing.Peek())
		}).Children(func() { swapping(pick(playing.Get, "pause", "play")) })
		media.Waveform(o.Waveform, levels, func() float64 { return float64(at.Get()) / float64(length) }, media.WaveformOptions{}).
			Style(flexible, s.Height(kit.Space(8)))
		kit.Numeric(func() string { return clock((length - at.Get() + time.Second - 1) / time.Second * time.Second) }).Style(muted, rem(0.85))
	})
}

// playhead runs to length while playing, second by second.
func playhead(playing *ui.Signal[bool], length time.Duration, ended func()) *ui.Signal[time.Duration] {
	c, at := ui.Current(), ui.NewSignal(time.Duration(0))
	var since time.Time
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	move := func() {
		now := c.Now()
		at.Set(min(length, at.Peek()+now.Sub(since)))
		since = now
	}
	var wait func()
	wait = func() {
		stop = c.After(time.Second-at.Peek()%time.Second, func() {
			move()
			if at.Peek() < length {
				wait()
				return
			}
			ended()
		})
	}
	ui.Watch(playing.Get, func(on, was bool) {
		stop()
		switch {
		case on:
			if at.Peek() >= length {
				at.Set(0)
			}
			since = c.Now()
			wait()
		case was:
			move()
		}
	})
	return at
}
