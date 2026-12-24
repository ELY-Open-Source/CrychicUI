// Package project holds task management components.
package project

import (
	"fmt"
	"hash/fnv"
	"math"
	"reflect"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Task is one project task; Assignee and Due are optional.
type Task struct {
	ID, Title, Assignee, Due string
	Labels                   []string
	Done                     bool
}

// Person is someone to assign, list or show.
type Person struct{ ID, Name string }

// PriorityLevel is a task priority.
type PriorityLevel uint8

const (
	Urgent PriorityLevel = iota
	High
	Medium
	Low
)

// TaskStatus is a task state.
type TaskStatus uint8

const (
	Todo TaskStatus = iota
	Doing
	Done
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	across   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	centered = s.Of(s.Align(s.Center), s.Justify(s.Center))
	filled   = s.Width(s.Fill)
	kept     = s.NoShrink(true)
	flexible = s.Of(s.Grow(1), s.MinWidth(0))
	restLine = s.Of(flexible, s.SingleLine(true))
	bold     = s.FontWeight(s.Bold)
	muted    = s.TextColor(s.Palette.TextMuted)
	eased    = ui.Animate(&ui.Transition{Animation: ui.Snappy})

	dueBase  = s.Of(across, s.Gap(4))
	pillBase = s.Of(across, s.Gap(4), s.Padding(4, 10))
	pillLook = s.Of(kept, s.Radius(999), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover)))
	// chosenLook is a pill that is on, in the accent.
	chosenLook = s.Checked(s.Background(s.Palette.Accent.Alpha(0.14)), s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Accent))
	struck     = s.Of(muted, s.Strikethrough(true))
)

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// percent rounds a share; 100 only when full.
func percent(v float64) int {
	if v < 1 {
		return min(99, int(math.Round(v*100)))
	}
	return int(math.Round(v * 100))
}

// rem is a font size of n root sizes.
func rem(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// always is an ink that never changes.
func always(ink s.Color) func() s.Color { return func() s.Color { return ink } }

// blend follows the theme's mix of two palette colors.
func blend(from, to s.Color, k float32) func() s.Color {
	c := ui.Current()
	return func() s.Color {
		t := c.Theme()
		return t.Resolve(from).Mix(t.Resolve(to), k)
	}
}

func personID(p Person) string { return p.ID }

func taskID(task Task) string { return task.ID }

// people checks names and IDs, then returns the names.
func people(component string, all []Person) []string {
	names := make([]string, len(all))
	for i, p := range all {
		names[i] = p.Name
	}
	unique(component, names)
	kit.Unique(all, personID, "project: "+component)
	return names
}

func validTask(component string, task Task) {
	if task.ID == "" || task.Title == "" {
		panic(fmt.Sprintf("project: %s has a task %q without ID or title", component, task.ID))
	}
}

// checkedTask follows read and rejects an unnamed task.
func checkedTask(component string, read func() Task) func() Task {
	if read == nil {
		validTask(component, Task{})
	}
	return ui.NewMemoFunc(func() Task {
		task := read()
		validTask(component, task)
		return task
	}, nil).Get
}

func priorityText(level PriorityLevel, urgent, high, medium, low string) string {
	switch level {
	case Urgent:
		return urgent
	case High:
		return high
	case Medium:
		return medium
	default:
		return low
	}
}

func statusText(status TaskStatus, todo, doing, done string) string {
	switch status {
	case Todo:
		return todo
	case Doing:
		return doing
	default:
		return done
	}
}

// priorityLook is a level's icon and ink.
func priorityLook(level PriorityLevel) (string, s.Color) {
	switch level {
	case Urgent:
		return "flame", s.Palette.Danger
	case High:
		return "chevrons-up", s.Palette.Warning
	case Medium:
		return "equal", s.Palette.Accent
	}
	return "chevrons-down", s.Palette.TextMuted
}

// statusLook is a status's icon and ink.
func statusLook(status TaskStatus) (string, s.Color) {
	switch status {
	case Doing:
		return "circle-dot", s.Palette.Accent
	case Done:
		return "circle-check", s.Palette.Success
	}
	return "circle-dashed", s.Palette.TextMuted
}

// labelInk colors a label by its name, the same everywhere.
func labelInk(name string) s.Color {
	h := fnv.New32a()
	h.Write([]byte(name))
	return []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}[h.Sum32()%4]
}

// rows keeps a row per key; item follows its value.
func rows[T any, K comparable](read func() []T, key func(T) K, row func(k K, item func() T)) {
	byKey := ui.NewMemoFunc(func() map[K]T {
		all := map[K]T{}
		for _, it := range read() {
			all[key(it)] = it
		}
		return all
	}, nil)
	ui.For(func() []K {
		var keys []K
		for _, it := range read() {
			keys = append(keys, key(it))
		}
		return keys
	}, func(k K) K { return k }, func(k K) {
		var last T
		row(k, func() T {
			// A row on its way out keeps what it showed.
			if it, ok := byKey.Get()[k]; ok {
				last = it
			}
			return last
		})
	})
}

// places makes a row for each place below n.
func places(n func() int, row func(i int)) {
	ui.For(func() []int {
		all := make([]int, n())
		for i := range all {
			all[i] = i
		}
		return all
	}, func(i int) int { return i }, row)
}

// progress is a bar filled to value in ink.
func progress[V ui.StringValue](label V, value func() float64, ink func() s.Color) ui.Element {
	share := func() float64 {
		v := value()
		if v < 0 || v > 1 || !finite(v) {
			panic("project: progress must be in [0,1]")
		}
		return v
	}
	bar := ui.Box().BaseStyle(s.Height(6)).Style(filled, s.Radius(999), s.Background(s.Palette.SurfaceHover)).
		Role(ui.RoleMeter).Label(label).Range(0, 1, share)
	at := ui.AnimateTo(func() float32 { return float32(share()) }, ui.Smooth)
	tint := ui.AnimateColorTo(ink, ui.Snappy)
	ui.Effect(func() {
		at.Get()
		tint.Get()
		bar.Repaint()
	})
	return bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * at.Peek(), H: r.H}, tint.Peek(), 999)
	}))
}

// card is the shared arriving card surface.
func card(base ...s.Attr) ui.Element {
	return kit.Arrive(kit.Card().BaseStyle(base...).Style(filled).Role(ui.RoleGroup), kit.From{Y: 8, Fade: 1}, 0)
}

// glyph is a square Lucide icon in the text color.
func glyph[V ui.StringValue](name V, size float32) ui.Element {
	var el ui.Element
	if read, ok := any(name).(func() string); ok {
		el = ui.Icon(func() *ui.SVG { return icon.Must(read()) })
	} else {
		el = ui.Icon(icon.Must(reflect.ValueOf(name).String()))
	}
	return el.Style(s.Size(size), kept)
}

// pill is a choice chip tinted by ink while on.
func pill(label func() string, on func() bool, ink func() s.Color, click, content func()) ui.Element {
	return kit.Press(ui.ButtonBase().BaseStyle(pillBase).Style(pillLook, s.Dynamic(func() s.Attr {
		return s.Checked(s.Background(ink().Alpha(0.14)), s.BorderColor(ink()), s.TextColor(ink()))
	}))).Label(label).Checked(on).OnClick(click).Children(content)
}

// tile is a tinted rounded icon square.
func tile[V ui.StringValue](mark V, ink func() s.Color) ui.Element {
	return ui.Box().BaseStyle(centered, s.Size(32)).Style(kept, s.Radius(kit.Radius(1)), s.TextColor(ink),
		s.Background(func() s.Color { return ink().Alpha(0.12) })).Children(func() { glyph(mark, 16) })
}

// face is an avatar, units spaces wide.
func face(name func() string, units, size float32) ui.Element {
	return display.Avatar(name, nil).Style(s.Size(kit.Space(units)), rem(size))
}

// due is a calendar and a date, hidden while empty.
func due(date func() string) {
	ui.Show(func() bool { return date() != "" }, func() {
		ui.Box().BaseStyle(dueBase).Style(kept, muted).Children(func() {
			glyph("calendar", 12)
			ui.Text(date).Style(rem(0.7), kept)
		})
	})
}

// tag is a small rounded label in ink.
func tag(text func() string, ink func() s.Color) ui.Element {
	return fitTag(text, ink, func() float32 { return math.MaxFloat32 })
}

// fitTag is a tag at most room wide.
func fitTag(text func() string, ink func() s.Color, room func() float32) ui.Element {
	most, around := kit.Space(40), kit.Space(5.5)
	return ui.Box().BaseStyle(across, s.Gap(4), s.Padding(1, 6)).Style(kept, s.Radius(999), s.TextColor(ink),
		s.Background(func() s.Color { return ink().Alpha(0.12) })).Children(func() {
		ui.Box().BaseStyle(s.Size(6)).Style(kept, s.Radius(999), s.Background(ink))
		ui.Text(text).Style(rem(0.65), bold, kept, s.SingleLine(true),
			s.MaxWidth(func() float32 { return min(most(), max(0, room()-around())) }))
	})
}

// unique panics when names repeat or are empty.
func unique(component string, names []string) {
	seen := map[string]bool{}
	for _, name := range names {
		if name == "" || seen[name] {
			panic(fmt.Sprintf("project: %s has an empty or repeated %q", component, name))
		}
		seen[name] = true
	}
}

// num reads v; nil is NaN, outside every range.
func num[V ui.FloatValue](v V) func() float64 {
	if kit.IsNil(v) {
		return math.NaN
	}
	switch x := any(v).(type) {
	case func() float64:
		return x
	case ui.Reader[float64]:
		return x.Get
	}
	r := reflect.ValueOf(v)
	if r.CanInt() {
		return func() float64 { return float64(r.Int()) }
	}
	return r.Float
}

// avatars are people as an avatar group takes them.
func avatars(all []Person) []display.AvatarGroupItem {
	items := make([]display.AvatarGroupItem, len(all))
	for i, p := range all {
		items[i] = display.AvatarGroupItem{ID: p.ID, Name: p.Name}
	}
	return items
}

// reachedInk is the accent, or success once full.
func reachedInk(full func() bool) func() s.Color {
	return func() s.Color {
		if full() {
			return s.Palette.Success
		}
		return s.Palette.Accent
	}
}

// tinted is the opaque background mixed k toward ink.
func tinted(ink func() s.Color, k float32) func() s.Color {
	c := ui.Current()
	return func() s.Color {
		t := c.Theme()
		return t.Resolve(s.Palette.Background).Mix(t.Resolve(ink()), k)
	}
}

// turnIn arrives from scale and degrees, fading in.
func turnIn(e ui.Element, scale, degrees float32) ui.Element {
	ease := func(from, to float32, fade bool) *ui.Animated {
		return ui.Keyframes([]ui.Keyframe{{Value: from}, {At: 200 * time.Millisecond, Value: to, Ease: ui.EaseOut}},
			ui.KeyframeOptions{NonMotion: fade})
	}
	return e.Style(ui.LivePose(ui.AnimatedPose{Scale: ease(scale, 1, false), Rotate: ease(degrees, 0, false)}),
		ui.LiveOpacity(ease(0, 1, true)))
}

// freshID is the first numbered ID that is not taken.
func freshID(prefix string, taken func(id string) bool) string {
	for n := 1; ; n++ {
		if id := fmt.Sprintf("%s-%d", prefix, n); !taken(id) {
			return id
		}
	}
}

// ticking is the time, read after each wait; zero stops.
func ticking(wait func(now time.Time) time.Duration) *ui.Signal[time.Time] {
	c := ui.Current()
	now := ui.NewSignal(c.Now())
	stop := func() {}
	var arm func()
	arm = func() {
		if d := wait(now.Peek()); d > 0 {
			stop = c.After(d, func() {
				now.Set(c.Now())
				arm()
			})
		}
	}
	arm()
	ui.OnCleanup(func() { stop() })
	return now
}
