package content

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CodeSample is one language's code under a tab name.
type CodeSample struct{ ID, Name, Lang, Code string }

// DocCodeTabsOptions word the copy button.
type DocCodeTabsOptions struct {
	Copy string
	// OnCopy runs once the shown code is copied.
	OnCopy func()
}

var (
	tabStrip = s.Of(across, s.Overflow(s.ScrollX))
	tabRow   = s.Of(across, s.Padding(0, 8))
	tabBase  = s.Of(s.Gap(8), s.Align(s.Stretch), s.Padding(10, 12, 0, 12))
	tabLit   = s.Of(kept, snappy, accented)
	tabDim   = s.Of(kept, snappy, muted, s.Hover(s.TextColor(s.Palette.Text)))
	tabLine  = s.Of(filled, pill, snappy, s.Background(s.Palette.Accent.Alpha(0)))
	codeText = s.Of(mono, filled, s.LineHeight(1.6))
)

// DocCodeTabs shows code per language tab; cue Select.
func DocCodeTabs(samples []CodeSample, picked *ui.Signal[string], o DocCodeTabsOptions) ui.Element {
	def(&o.Copy, "Copy code")
	for _, smp := range samples {
		if blank(smp.Code) {
			panic(fmt.Sprintf("content: DocCodeTabs sample %q needs code", smp.Name))
		}
	}
	distinct("DocCodeTabs", samples, func(c CodeSample) string { return c.Name }, func(c CodeSample) string { return c.ID })
	const bad = "content: DocCodeTabs needs samples and a picked one"
	if len(samples) == 0 || picked == nil {
		panic(bad)
	}
	at := ui.NewMemo(func() CodeSample {
		i := slices.IndexFunc(samples, func(c CodeSample) bool { return c.ID == picked.Get() })
		if i < 0 {
			panic(bad)
		}
		return samples[i]
	})
	root := card().Style(clipped).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Box().BaseStyle(across).Style(barLook).Children(func() {
			ui.ScrollView().BaseStyle(tabStrip).Style(flexible).FocusGroup(ui.Horizontal).Role(ui.RoleTabList).Children(func() {
				ui.Box().BaseStyle(tabRow).Style(kept).Children(func() {
					for i, smp := range samples {
						codeTab(smp.Name, func() bool { return at.Get().ID == smp.ID }, func() {
							if picked.Peek() == smp.ID {
								return
							}
							picked.Set(smp.ID)
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("DocCodeTabs", "picked", "index", i)
						})
					}
				})
			})
			ui.Box().BaseStyle(tabRow).Style(kept).Children(func() {
				ui.DynamicOn(func() string { return at.Get().Code }, func(code string) {
					button.CopyButton(o.Copy, code, button.CopyButtonOptions{OnCopy: o.OnCopy})
				})
			})
		})
		ui.DynamicOn(at.Get, func(smp CodeSample) {
			body := ui.Column().BaseStyle(s.Padding(12, 0)).Style(filled)
			kit.Arrive(body, noted, 0).Children(func() {
				for _, toks := range tokenize(smp.Lang, strings.Split(strings.TrimRight(smp.Code, "\n"), "\n")) {
					codeLine(toks).BaseStyle(s.Padding(0, 16)).Style(codeText, rem(0.8))
				}
			})
		})
	})
}

// codeTab is a tab whose line lights while on.
func codeTab(name string, on func() bool, pick func()) {
	b := ui.ButtonBase().BaseStyle(tabBase).Style(either(on, tabLit, tabDim)).Label(name).Role(ui.RoleTab).Checked(on)
	b.OnClick(pick).Children(func() {
		say(name, 0.8, bold, kept)
		ui.Box().BaseStyle(s.Height(2)).Style(tabLine, s.When(on, s.Background(s.Palette.Accent)))
	})
}
