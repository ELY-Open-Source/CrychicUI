package code

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EnvVar is one environment variable.
type EnvVar struct {
	Key, Value string
}

func envKey(v EnvVar) string { return v.Key }

// EnvOptions are the copy knobs of Env.
type EnvOptions struct {
	Show, Hide, Empty string
}

// mask hides a value without telling its length.
const mask = "••••••••"

var envRow = s.Of(across, s.Gap(8), s.Padding(5, 12))

// Env shows KEY=value rows, values masked until shown; cue Toggle.
func Env[V ui.ListValue[EnvVar]](label string, vars V, shown *ui.Signal[bool], o EnvOptions) ui.Element {
	if label == "" || shown == nil {
		panic(fmt.Sprintf("code: Env %q needs a label and a bound toggle", label))
	}
	read := kit.List[EnvVar](vars)
	if read == nil {
		read = func() []EnvVar { return nil }
	}
	items := func() []EnvVar {
		now := read()
		seen := map[string]bool{}
		for _, v := range now {
			if v.Key == "" || seen[v.Key] {
				panic(fmt.Sprintf("code: Env %q needs a unique key in every variable", label))
			}
			seen[v.Key] = true
		}
		return now
	}
	ui.Untrack(items)
	def(&o.Show, "Show values")
	def(&o.Hide, "Hide values")
	def(&o.Empty, "No variables")
	either := func(on, off string) func() string {
		return func() string {
			if shown.Get() {
				return on
			}
			return off
		}
	}
	tint := s.Background(s.Palette.Accent.Alpha(0.14))
	root := kit.Card().Style(fill).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		kit.CardHead("key-round", label, func() {
			round(either(o.Hide, o.Show), either("eye-off", "eye"), smallRound, func() {
				shown.Set(!shown.Peek())
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("Env", "shown", "on", shown.Peek())
			}).Style(s.When(shown.Get, tint, s.Hover(tint)))
		})
		ui.Column().BaseStyle(traceBody).Style(fill).Children(func() {
			ui.Show(func() bool { return len(items()) == 0 }, func() {
				kit.Muted(o.Empty).BaseStyle(s.Padding(12)).Style(s.AlignSelf(s.Center), font(0.85))
			})
			arrive := kit.Stagger()
			ui.For(keys(items, envKey), same, func(key string) {
				now := lookup(items, envKey, key)
				last := func() bool { all := items(); return len(all) > 0 && all[len(all)-1].Key == key }
				row := ui.Row().BaseStyle(envRow).Style(fill, under, s.When(last, s.BorderColor(s.Palette.Border.Alpha(0))))
				arrive(row).Children(func() {
					ui.Text(key).Style(mono, bold, fixed, font(0.8))
					kit.Muted("=").Style(hintMono, font(0.8))
					ui.Text(func() string {
						if shown.Get() {
							return now().Value
						}
						return mask
					}).Style(mono, muted, grows, single, font(0.8), s.When(shown.Get, s.TextColor(s.Palette.Text))).ContentTransition(cross)
					ui.Icon(svg("lock")).Style(square(12), muted, snappy, s.When(shown.Get, s.Opacity(0)))
				})
			})
		})
	})
}
