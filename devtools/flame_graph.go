package devtools

import (
	"fmt"
	"hash/fnv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Frame is one stack frame with its sample count.
type Frame struct {
	Name     string
	Value    int64
	Children []Frame
}

// FlameGraphOptions word the panel; Share takes name and percent.
type FlameGraphOptions struct{ Title, Samples, Share string }

// FlameGraph stacks frames by width; picks a name; cue Select.
func FlameGraph(root func() Frame, selected *ui.Signal[string], o FlameGraphOptions) ui.Element {
	if selected == nil {
		panic("devtools: FlameGraph needs a selection")
	}
	read := orZero(root)
	now := checked(func() Frame {
		f := read()
		check(f)
		return f
	})
	def(&o.Title, "CPU profile")
	def(&o.Samples, "%d samples")
	def(&o.Share, "%s · %.1f%% of samples")
	box := card(ui.RoleGroup)
	pick := func(name string) {
		if name == selected.Peek() {
			return
		}
		selected.Set(name)
		box.SetChanged()
		sound.Play(sound.Select)
		kit.Log("FlameGraph", "selected")
	}
	return box.Children(func() {
		kit.CardHead("flame", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Samples, now.Get().Value) }, s.Palette.Accent)
		})
		ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Padding(12)).Style(filled).Children(func() {
			flame(now.Get, 0, selected, pick)
		})
		ui.DynamicOn(selected.Get, func(name string) {
			if name == "" {
				return
			}
			note := ui.Box().BaseStyle(s.Padding(0, 12, 12, 12))
			kit.Arrive(note, kit.From{Fade: 1}, 0).Children(func() {
				kit.Muted(func() string {
					var total int64
					sum(now.Get(), name, &total)
					return fmt.Sprintf(o.Share, name, float64(total)/float64(now.Get().Value)*100)
				}).Style(rem(0.78))
			})
		})
	})
}

// kid is a child frame under a key that lasts.
type kid struct {
	key string
	Frame
}

// kids keys children by name and turn.
func kids(f Frame) []kid {
	out, seen := make([]kid, len(f.Children)), map[string]int{}
	for i, k := range f.Children {
		out[i] = kid{fmt.Sprintf("%q#%d", k.Name, seen[k.Name]), k}
		seen[k.Name]++
	}
	return out
}

// flame draws f over its children, sized by value.
func flame(f func() Frame, depth int, selected *ui.Signal[string], pick func(string)) {
	c, name := ui.Current(), func() string { return f().Name }
	ink := func() s.Color {
		h := fnv.New32a()
		h.Write([]byte(name()))
		return mixed(c.Theme(), s.Palette.Warning, s.Palette.Danger, float32(h.Sum32()%100)/100*0.7)
	}
	picked := s.Background(s.Palette.Accent.Alpha(0.45))
	ui.Column().Style(s.Grow(func() float32 { return float32(f().Value) }), s.Basis(0), s.MinWidth(0)).Children(func() {
		b := kit.Press(ui.ButtonBase().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Height(24), s.Padding(0, 4)).
			Style(fullLine, snappy, s.Radius(kit.Radius(0.4)), s.BorderWidth(1), s.BorderColor(s.Palette.Background),
				s.Dynamic(func() s.Attr {
					return s.Of(s.Background(ink().Alpha(0.3)), s.Hover(s.Background(ink().Alpha(0.5))))
				}), s.Checked(picked)))
		b.Label(name).Checked(func() bool { return selected.Get() == name() }).OnClick(func() { pick(ui.Untrack(name)) })
		kit.Arrive(b, kit.From{Y: 8, Fade: 1}, time.Duration(depth)*60*time.Millisecond).Children(func() {
			ui.Text(name).Style(mono, rem(0.65), fullLine)
		})
		ui.Show(func() bool { return len(f().Children) > 0 }, func() {
			ui.Box().BaseStyle(s.Direction(s.Horizontal)).Style(filled).Children(func() {
				rows(func() []kid { return kids(f()) }, func(k kid) string { return k.key }, func(_ string, k func() kid) {
					flame(func() Frame { return k().Frame }, depth+1, selected, pick)
				})
				rest := func() float32 {
					left := f().Value
					for _, k := range f().Children {
						left -= k.Value
					}
					return float32(left)
				}
				ui.Show(func() bool { return rest() > 0 }, func() { ui.Box().Style(s.Grow(rest), s.Basis(0)) })
			})
		})
	})
}

// check panics on frames that cannot be drawn.
func check(f Frame) {
	if f.Name == "" || f.Value <= 0 {
		panic(fmt.Sprintf("devtools: FlameGraph frame %q needs a name and a positive value", f.Name))
	}
	var kids int64
	for _, k := range f.Children {
		check(k)
		kids += k.Value
		if kids > f.Value || kids < 0 {
			panic(fmt.Sprintf("devtools: FlameGraph frame %q has children over its value", f.Name))
		}
	}
}

// sum adds the values of frames named name, outermost only.
func sum(f Frame, name string, total *int64) {
	if f.Name == name {
		*total += f.Value
		return
	}
	for _, k := range f.Children {
		sum(k, name, total)
	}
}
