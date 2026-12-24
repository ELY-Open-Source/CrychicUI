package overlay

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// pager is the state of a component turning through steps.
type pager struct {
	ids  []string
	at   *ui.Signal[string]
	turn func(id string)
}

// index is the place of the step shown.
func (p pager) index() int { return slices.Index(p.ids, p.at.Get()) }

func (p pager) last() int { return len(p.ids) - 1 }

// turning makes the turn of a pager: set, tell, cue.
func turning(component string, ids []string, at *ui.Signal[string], cue sound.Cue, changed func()) pager {
	return pager{ids: ids, at: at, turn: func(id string) {
		at.Set(id)
		call(changed)
		sound.Play(cue)
		kit.Log(component, "step", "index", slices.Index(ids, id))
	}}
}

// buttons are Back and Next; done replaces Next last.
func (p pager) buttons(back, next string, done func()) {
	var forth ui.Element
	quiet(back, func() {
		i := p.index()
		if i == 1 {
			// Back turns off under the focus.
			forth.Focus()
		}
		p.turn(p.ids[i-1])
	}).Disabled(func() bool { return p.index() == 0 })
	ui.Show(func() bool { return p.index() < p.last() }, func() {
		forth = primary(next, accent, func() { p.turn(p.ids[p.index()+1]) })
	}, done)
}

// lit fills up to the accent while on holds.
func lit(on func() bool) s.Attr {
	return s.Of(s.Background(s.Palette.Border), s.When(on, s.Background(s.Palette.Accent)))
}
