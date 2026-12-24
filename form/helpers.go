// Package form holds form layouts, fields and whole forms.
package form

import (
	"reflect"
	"regexp"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	across = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	filled = s.Width(s.Fill)
	share  = s.Of(s.Grow(1), s.MinWidth(0))
	single = s.SingleLine(true)
	small  = s.Of(s.Size(16, 16), s.NoShrink(true))
	eased  = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	quick  = ui.Animation{Duration: 200 * time.Millisecond}

	formBase = s.Gap(16)
	cardBase = s.Of(s.Gap(16), s.Padding(24))
	rowBase  = s.Of(across, s.Gap(8))
	// swapped fades out as another takes its place.
	swapped = s.Of(ui.Animate(&ui.Transition{Animation: quick}), s.Exit(s.Opacity(0)))
	// sliding slides rows in and collapses them out.
	sliding = s.Of(ui.Animate(&ui.Transition{Animation: quick, Opacity: true, Pose: true, Position: true}),
		s.Enter(s.Y(-8), s.Opacity(0)), s.Exit(s.Collapse(true), s.Opacity(0)))
)

// needs panics on a nil value for the parameter what.
func needs(component, what string, v any) {
	if kit.IsNil(v) {
		panic("form: " + component + " requires non-nil " + what)
	}
}

// flag reads any on/off value.
func flag[V ui.BoolValue](v V) func() bool {
	switch x := any(v).(type) {
	case func() bool:
		return x
	case ui.Reader[bool]:
		return x.Get
	}
	fixed := reflect.ValueOf(v).Bool()
	return func() bool { return fixed }
}

// def sets an empty copy field to its English default.
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// blank reports whether s holds only spaces.
func blank(s string) bool { return strings.TrimSpace(s) == "" }

// when follows bad with msg, else empty.
func when(bad func() bool, msg string) func() string {
	return func() string {
		if bad() {
			return msg
		}
		return ""
	}
}

// unit is 1 when on, else 0.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// stack is the full-width column a form stands in.
func stack(base ...s.Attr) ui.Element { return ui.Column().BaseStyle(base...).Style(filled) }

// line is a full-width row of controls.
func line() ui.Element { return ui.Box().BaseStyle(rowBase).Style(filled) }

// edited tells root as the user changes e.
func edited(root, e ui.Element) ui.Element { return e.OnChange(func() { root.SetChanged() }) }

// entry is a FieldGroup whose problem shows once focus leaves.
func entry(label, problem string, bad func() bool, build func() ui.Element) (in ui.Element) {
	left := ui.NewSignal(false)
	FieldGroup(label, FieldGroupOptions{Error: when(func() bool { return left.Get() && bad() }, problem)}, func() {
		in = build().OnFocus(func(on bool) {
			if !on {
				left.Set(true)
			}
		})
	})
	return in
}

// bar is a bottom row sliding up when shown.
func bar(shown func() bool, lead, buttons func()) {
	down := ui.AnimateTo(func() float32 { return 1 - unit(shown()) }, ui.Snappy)
	row := ui.Box().BaseStyle(across, s.Gap(8), s.Padding(12, 16)).
		Style(filled, s.NoShrink(true), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			ui.LivePose(func() s.Transform { return s.Transform{YPercent: 100 * down.Get()} }))
	row.Disabled(func() bool { return !shown() }).Children(func() {
		ui.Box().Style(s.Grow(1)).Children(lead)
		buttons()
	})
}

// takes keeps the first file dropped on root; cue Drop.
func takes(root ui.Element, path *ui.Signal[string], name string) {
	root.OnFileDrop(func(files []string) {
		if len(files) == 0 {
			return
		}
		if path.Peek() != files[0] {
			path.Set(files[0])
			root.SetChanged()
		}
		sound.Play(sound.Drop)
		kit.Log(name, "dropped", "count", len(files))
	})
}

// str reads any string value.
func str[V ui.StringValue](v V) func() string {
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	fixed := reflect.ValueOf(v).String()
	return func() string { return fixed }
}
