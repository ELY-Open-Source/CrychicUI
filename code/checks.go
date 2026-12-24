package code

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChecksOptions word the tally and a running check.
type ChecksOptions struct {
	Passing, Running string
}

var checkRow = s.Of(across, s.Gap(10), s.Padding(6, 8))

func checkName(k Check) string { return k.Name }

// Checks lists CI checks with spinners, results and run times.
func Checks[V ui.ListValue[Check]](label string, checks V, o ChecksOptions) ui.Element {
	bad := fmt.Sprintf("code: Checks %q needs a label and checks", label)
	read := kit.List[Check](checks)
	if label == "" || read == nil {
		panic(bad)
	}
	items := func() []Check {
		now := read()
		if len(now) == 0 {
			panic(bad)
		}
		seen := map[string]bool{}
		for _, k := range now {
			checkOne("Checks", k)
			if seen[k.Name] {
				panic(fmt.Sprintf("code: Checks %q needs unique names", label))
			}
			seen[k.Name] = true
		}
		return now
	}
	ui.Untrack(items)
	def(&o.Passing, "%d of %d passing")
	def(&o.Running, "Running…")
	root := kit.Card().Style(fill).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		kit.CardHead("shield-check", label, func() {
			bar := checkTally(items, o.Passing)
			if follows[Check](checks) {
				ui.Effect(func() {
					items()
					bar.Repaint()
				})
			}
		})
		ui.Column().BaseStyle(listBase).Style(fill).Children(func() {
			arrive := kit.Stagger()
			// Keyed by name: a new state fades within its row.
			ui.For(keys(items, checkName), same, func(name string) {
				now := lookup(items, checkName, name)
				is := func(st CheckState) func() bool { return func() bool { return now().State == st } }
				row := ui.Row().BaseStyle(checkRow).Style(fill, rounded(), snappy,
					s.When(is(CheckFail), s.Background(s.Palette.Danger.Alpha(0.06)))).Role(ui.RoleListItem).Label(name)
				arrive(row).Children(func() {
					ui.Show(is(CheckPending), func() {
						spin := ui.Loop(1200*time.Millisecond, ui.Linear)
						ui.Icon(iconSpin).Style(square(16), s.TextColor(s.Palette.Warning),
							s.Rotate(func() float32 { return spin.Get() * 360 }))
					}, func() {
						ui.Icon(func() *ui.SVG {
							if now().State == CheckFail {
								return iconXCircle
							}
							return iconCheckCircle
						}).Style(square(16), s.TextColor(s.Palette.Success), s.When(is(CheckFail), s.TextColor(s.Palette.Danger))).
							ContentTransition(cross)
					})
					ui.Text(name).Style(grows, single, font(0.85))
					kit.Numeric(func() string {
						if k := now(); k.State != CheckPending {
							return took(k.Duration)
						}
						return o.Running
					}).Style(muted, fixed, font(0.75)).ContentTransition(cross)
				})
			})
		})
	})
}
