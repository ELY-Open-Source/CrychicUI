package button

import (
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SubmitState is a SubmitButton's current phase.
type SubmitState int

// Submit phases.
const (
	SubmitIdle SubmitState = iota
	SubmitLoading
	SubmitSuccess
	SubmitError
)

// SubmitButton morphs through idle, loading, success and error.
func SubmitButton[L ui.StringValue](label L, state func() SubmitState, onClick func()) ui.Element {
	b := textBase("SubmitButton", label).Style(surface)
	needs("SubmitButton", label, "state", state)
	needs("SubmitButton", label, "onClick", onClick)
	now := ui.NewMemo(func() SubmitState {
		v := state()
		if v < SubmitIdle || v > SubmitError {
			panic("button: SubmitButton state out of range")
		}
		return v
	})
	loading := func() bool { return now.Get() == SubmitLoading }
	last := now.Peek()
	ui.Watch(now.Get, func(v, _ SubmitState) {
		switch {
		case v == last:
		case v == SubmitSuccess:
			sound.Play(sound.Success)
		case v == SubmitError:
			sound.Play(sound.Error)
		}
		last = v
	})
	return b.Style(s.When(loading, faded)).Busy(loading).OnClick(func() {
		if now.Peek() != SubmitLoading {
			onClick()
		}
	}).Children(func() {
		swapping(func() string {
			return [...]string{"arrow-up", "loader-circle", "check", "x"}[now.Get()]
		}).Style(spinning(loading))
		words(label)
	})
}
