package chat

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HoldToRecordOptions name the hints.
type HoldToRecordOptions struct {
	Hint, CancelHint string
}

var (
	micBase = s.Of(centered, kept, s.Size(44))
	micLook = s.Of(pill, hovering, s.Checked(s.Background(s.Palette.Danger), s.TextColor(s.Palette.AccentText)))
)

// HoldToRecord records while held; sliding away or Escape cancels.
func HoldToRecord(label string, recording *ui.Signal[bool], onCancel func(), o HoldToRecordOptions) ui.Element {
	if label == "" || recording == nil || onCancel == nil {
		panic(fmt.Sprintf("chat: HoldToRecord %q needs a label, recording and a cancel func", label))
	}
	def(&o.Hint, "Hold to record")
	def(&o.CancelHint, "Release to cancel")
	c := ui.Current()
	root := ui.Box().BaseStyle(across, s.Gap(8)).Style(hugged).Role(ui.RoleGroup).Label(label)
	record := func(on bool) {
		if recording.Peek() == on {
			return
		}
		recording.Set(on)
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("HoldToRecord", "recording", "on", on)
	}
	held, from := false, float32(0)
	cancel := func() {
		held = false
		recording.Set(false)
		onCancel()
		root.SetChanged()
		sound.Play(sound.Close)
		kit.Log("HoldToRecord", "cancelled")
	}
	// keyed says Space holds the mic.
	keyed := false
	release := func() {
		if keyed {
			keyed = false
			record(false)
		}
	}
	return root.Children(func() {
		mic := pressable(micBase, label, micLook).Tooltip(o.Hint).Checked(recording)
		mic.OnKey(func(k ui.KeyEvent) bool {
			switch {
			case k.Mods == 0 && k.Key == ui.KeySpace:
				if !k.Repeat {
					keyed = true
					record(true)
				}
				return true
			case k.Mods == 0 && k.Key == ui.KeyEscape && keyed:
				keyed = false
				cancel()
				return true
			}
			return false
		}).OnKeyUp(func(k ui.KeyEvent) bool {
			if k.Key != ui.KeySpace {
				return false
			}
			release()
			return true
		}).OnFocus(func(in bool) {
			if !in {
				release()
			}
		})
		mic.OnPointer(func(ev ui.PointerEvent) {
			switch {
			case ev.Kind == ui.PointerPress && ev.Button == 0:
				held, from = true, ev.Window.Y
				record(true)
			case ev.Kind == ui.PointerMove && held && recording.Peek() && ev.Window.Y-from < -c.Theme().Space(14):
				cancel()
			case held && (ev.Kind == ui.PointerCancel || ev.Kind == ui.PointerRelease && ev.Button == 0):
				held = false
				record(false)
			}
		}).Children(func() { glyph("mic") })
		ui.Show(recording, func() { kit.Arrive(note(o.CancelHint, 0.8), fadingIn, 0) })
	})
}
