package media

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PianoOptions tune a Piano.
type PianoOptions struct {
	// From is the lowest white MIDI key; zero gives C4.
	From int
	// Keys counts white keys; zero gives 14.
	Keys int
	// Height of the keys; zero gives the default.
	Height float32
}

// Piano keys play notes and press down.
func Piano(label string, note *ui.Signal[int], o PianoOptions) ui.Element {
	if o.From == 0 {
		o.From = 60
	}
	if o.Keys == 0 {
		o.Keys = 14
	}
	if label == "" || o.From < 16 || !white(o.From) || o.Keys < 2 {
		panic(fmt.Sprintf("media: Piano %q needs a label, a white lowest key from 16 and two keys", label))
	}
	var whites []int
	for m := o.From; len(whites) < o.Keys && m <= 128; m++ {
		if white(m) {
			whites = append(whites, m)
		}
	}
	top := whites[len(whites)-1]
	if top > 127 || len(whites) < o.Keys {
		panic(fmt.Sprintf("media: Piano %q keys must end by MIDI 127", label))
	}
	none := fmt.Sprintf("media: Piano %q needs a choice from -1 to %d", label, top)
	if note == nil {
		panic(none)
	}
	needs(func() bool { return note.Get() >= -1 && note.Get() <= top }, none)
	needs(func() bool { return note.Get() < 0 || note.Get() >= o.From }, fmt.Sprintf("media: Piano %q note must be -1 or on the keys", label))
	height := size("Piano", label, o.Height, 36)
	root := group(ui.Box(), label).Style(wide, s.Height(height))
	n := float32(len(whites))
	return root.Children(func() {
		ui.Row().Style(fill, s.Gap(kit.Space(0.5)), s.Align(s.Stretch)).Children(func() {
			for _, m := range whites {
				pianoKey(root, note, m).Style(share, edged)
			}
		})
		for i, m := range whites[:len(whites)-1] {
			if white(m + 1) {
				continue
			}
			pianoKey(root, note, m+1).Style(absolute, s.Top(0), s.Height(s.Percent(62)),
				s.Left(s.Percent((float32(i+1)-0.3)/n*100)), s.Width(s.Percent(0.6/n*100)))
		}
	})
}

// pianoKey plays note m, tinted and lowered as it sounds.
func pianoKey(root ui.Element, note *ui.Signal[int], m int) ui.Element {
	c, low, held := ui.Current(), kit.Space(0.75), ui.NewSignal(false)
	e := ui.ButtonBase().BaseStyle(center).Label(named(m)).OnPress(held.Set)
	lit := strike(e, func() {
		note.Set(m)
		root.SetChanged()
		sound.PlayNote(pitch(m))
		kit.Log("Piano", "played", "note", m)
	})
	down := ui.AnimateTo(func() float32 { return unit(held.Get()) }, ui.Snappy)
	depth := func() float32 { return max(down.Get(), lit.Get()) }
	return e.Style(s.Radius(kit.Radius(0.5)), s.Background(func() s.Color {
		t := c.Theme()
		face := t.Background
		if !white(m) {
			face = t.Text
		}
		return t.Resolve(face).Mix(t.Resolve(t.Accent), 0.35*depth())
	}), ui.LivePose(func() s.Transform { return s.Transform{Y: depth() * low()} }))
}
