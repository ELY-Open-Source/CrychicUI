package button

import (
	"fmt"
	"reflect"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle drops the button base's row, so they state it.
var (
	centered  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
	textRow   = s.Of(centered, s.Gap(6), s.Padding(6, 14))
	squareRow = s.Of(centered, s.Size(40, 40))
	badgeBase = s.Padding(2, 4)

	start     = s.AlignSelf(s.Start)
	edge      = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	surface   = s.Of(edge, s.Background(s.Palette.Surface))
	reacting  = s.Of(s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)))
	badgeLook = s.Of(s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)))
	small     = s.Size(16, 16)
	// A caller's Disabled on top dims no further.
	faded = s.Of(s.Opacity(0.5), s.Disabled(s.Opacity(0.5)))

	snappy = ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true})
	// These replace the Animate of kit.Press.
	resizing = ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Pose: true, Size: true})
	// A spring would cut the new label for longer.
	relabeling = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond}, Colors: true, Pose: true, Size: true})

	turning = ui.KeyframeOptions{Repeat: ui.RepeatForever}
	// Drawn loops go on under Reduce Motion.
	drawn = ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true}
)

// needsLabel panics on a nil label.
func needsLabel[L ui.StringValue](name string, label L) {
	if kit.IsNil(label) {
		panic("button: " + name + " requires non-nil label")
	}
}

// needs panics on a nil value for the parameter what.
func needs[L ui.StringValue](name string, label L, what string, value any) {
	if kit.IsNil(value) {
		panic(fmt.Sprintf("button: %s %q requires non-nil %s", name, current(label), what))
	}
}

// blank finds a nil or empty label.
func blank[L ui.StringValue](label L) bool { return reflect.ValueOf(label).IsZero() }

// follow reads a followed value; nil if v is plain.
func follow[T any](v any) func() T {
	switch x := v.(type) {
	case func() T:
		return x
	case ui.Reader[T]:
		return x.Get
	}
	return nil
}

func str[L ui.StringValue](label L) func() string {
	if read := follow[string](label); read != nil {
		return read
	}
	text := reflect.ValueOf(label).String()
	return func() string { return text }
}

func flag[B ui.BoolValue](on B) func() bool {
	if read := follow[bool](on); read != nil {
		return read
	}
	v := reflect.ValueOf(on).Bool()
	return func() bool { return v }
}

func num[F ui.FloatValue](n F) func() float64 {
	if read := follow[float64](n); read != nil {
		return read
	}
	v := reflect.ValueOf(n).Convert(reflect.TypeFor[float64]()).Float()
	return func() float64 { return v }
}

// current reads label untracked.
func current[L ui.StringValue](label L) string { return ui.Untrack(str(label)) }

// textBase returns the shared text-button geometry.
func textBase[L ui.StringValue](name string, label L) ui.Element {
	needsLabel(name, label)
	return kit.Press(ui.ButtonBase().BaseStyle(textRow).Label(label).Style(start, s.Radius(kit.Radius(1))))
}

// textButton is a textBase that plays cue and runs onClick.
func textButton[L ui.StringValue](name string, label L, cue sound.Cue, onClick func()) ui.Element {
	b := textBase(name, label)
	needs(name, label, "onClick", onClick)
	return kit.OnClick(b, cue, onClick)
}

// square is an icon button's geometry, named by its tooltip.
func square[L ui.StringValue](label L) ui.Element {
	return kit.Press(ui.ButtonBase().BaseStyle(squareRow).Label(label).Tooltip(label))
}

func words[L ui.StringValue](label L) ui.Element { return ui.Text(label).Style(s.SingleLine(true)) }

func glyph(name string) ui.Element { return ui.Icon(icon.Must(name)).Style(small) }

// swapping is a glyph that crosses over between names.
func swapping(name func() string) ui.Element {
	return ui.Icon(func() *ui.SVG { return icon.Must(name()) }).ContentTransition(ui.ContentTransition{}).Style(small)
}

func pick(on *ui.Signal[bool], yes, no string) func() string {
	return func() string {
		if on.Get() {
			return yes
		}
		return no
	}
}

// unit converts a boolean to an animation target.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// corners rounds each corner by a share of the radius.
func corners(topLeft, topRight, bottomRight, bottomLeft float32) s.Attr {
	radius := kit.Radius(1)
	return s.Dynamic(func() s.Attr {
		r := radius()
		return s.Radius(r*topLeft, r*topRight, r*bottomRight, r*bottomLeft)
	})
}

// toggles flips on with the toggle cue at each click.
func toggles(root ui.Element, on *ui.Signal[bool], name, state string) ui.Element {
	return kit.OnClick(root, sound.Toggle, func() {
		on.Set(!on.Peek())
		kit.Log(name, "toggled", state, on.Peek())
		root.SetChanged()
	})
}

// looping runs from zero to end while on.
func looping(on func() bool, period time.Duration, end float32, o ui.KeyframeOptions) *ui.Animated {
	x := ui.NewAnimated(0, ui.Animation{})
	ui.Watch(on, func(on, _ bool) {
		x.Jump(0)
		if on {
			x.Play([]ui.Keyframe{{}, {At: period, Value: end}}, o)
		}
	})
	return x
}

// spinning turns an element once a second while on.
func spinning(on func() bool) s.Attr {
	return ui.LivePose(ui.AnimatedPose{Rotate: looping(on, time.Second, 360, turning)})
}

// over reports whether x, y lie in e's own box.
func over(e ui.Element, x, y float32) bool {
	r := e.LayoutBounds()
	return ui.Rect{W: r.W, H: r.H}.Contains(ui.Point{X: x, Y: y})
}

func named[L ui.StringValue](name string, label L) string {
	return fmt.Sprintf("button: %s %q", name, current(label))
}

func itemID(it Item) string { return it.ID }

// choices checks items and that selected is one or empty.
func choices(name, bad string, items []Item, selected *ui.Signal[string]) {
	if len(items) == 0 || selected == nil {
		panic(bad)
	}
	if slices.ContainsFunc(items, func(it Item) bool { return it.ID == "" }) {
		panic(name + " requires non-empty item ID")
	}
	kit.Unique(items, itemID, name)
	ui.Effect(func() {
		if id := selected.Get(); id != "" && !slices.ContainsFunc(items, func(it Item) bool { return it.ID == id }) {
			panic(bad)
		}
	})
}

func openCue(open bool) sound.Cue {
	if open {
		return sound.Open
	}
	return sound.Close
}

// menu opens items below trigger; a new choice changes root.
func menu(root, trigger ui.Element, name string, items []Item, selected *ui.Signal[string]) {
	trigger.Menu(func(m *ui.Menu) {
		for i, it := range items {
			m.Item(it.Label).OnClick(func() {
				if selected.Peek() == it.ID {
					return
				}
				selected.Set(it.ID)
				kit.Log(name, "selected", "index", i)
				root.SetChanged()
			})
		}
		sound.Play(sound.Open)
	})
}
