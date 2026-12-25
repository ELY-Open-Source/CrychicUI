package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// a11yOpener opens one popup by keyboard.
type a11yOpener struct {
	// on is the Tab stop's name; "" tries each stop.
	on   string
	mods ui.Modifiers
	key  ui.Key
	// typed is typed in place of a key.
	typed string
	// marker is popup-only text, for when no role tells.
	marker string
	// hint takes no focus: a tooltip or hover card.
	hint bool
}

// a11yOpeners open what Enter and Down do not.
var a11yOpeners = map[string]a11yOpener{
	"overlay/ContextMenu":    {on: "report.pdf", mods: ui.Shift, key: ui.KeyF10},
	"overlay/HoverCard":      {on: "Ada", marker: "Wrote the first program.", hint: true},
	"overlay/RichTooltip":    {on: "Share", marker: "Send a link to this page.", hint: true},
	"overlay/CalloutPopover": {on: "Before you publish", key: ui.KeyEnter, marker: "Two links point to drafts."},
	"overlay/MentionMenu":    {on: "Message", typed: "@", marker: "Grace Hopper"},
	"overlay/SlashMenu":      {on: "Note", typed: "/", marker: "Quote"},
	"shop/SizeGuide":         {on: "Size guide", key: ui.KeyEnter, marker: "Chest"},
}

// a11yPopupCount counts the elements of the roles popups take.
func a11yPopupCount(p *a11yPage) int {
	n := 0
	for _, a := range p.tt.AccessAll() {
		switch a.Role {
		case ui.RoleDialog, ui.RoleAlertDialog, ui.RoleMenu, ui.RolePopup, ui.RoleList:
			n++
		}
	}
	return n
}

// a11yPopup is one keyboard way into a popup.
type a11yPopup struct {
	stop a11yStop
	how  a11yOpener
	// before counts popup roles with the popup shut.
	before int
	opener string
}

func (o a11yPopup) isOpen(p *a11yPage) bool {
	if o.how.marker != "" {
		return p.tt.HasText(o.how.marker)
	}
	return a11yPopupCount(p) > o.before
}

// open replays the way; nil when nothing shows.
func (o a11yPopup) open(t testing.TB, e Entry) *a11yPage {
	t.Helper()
	p := a11yAt(t, e, o.stop)
	switch {
	case o.how.typed != "":
		p.tt.Type(o.how.typed)
		p.key(0, 0)
	case o.how.key != 0:
		p.key(o.how.mods, o.how.key)
	}
	p.tt.Advance(a11ySettle)
	if !o.isOpen(p) {
		return nil
	}
	return p
}

// a11yPopupsOf finds every popup the keyboard opens in e's demo.
func a11yPopupsOf(t testing.TB, e Entry) []a11yPopup {
	t.Helper()
	listed, fixed := a11yOpeners[e.Category+"/"+e.Name]
	var out []a11yPopup
	for _, st := range a11yStops(t, e) {
		ways := []a11yOpener{{key: ui.KeyEnter}, {key: ui.KeyDown}}
		if st.on.Role == ui.RoleTextField {
			ways = []a11yOpener{{typed: "a"}, {key: ui.KeyDown}}
		}
		if fixed {
			if st.on.Name != listed.on {
				continue
			}
			ways = []a11yOpener{listed}
		}
		for _, how := range ways {
			p := a11yAt(t, e, st)
			o := a11yPopup{stop: st, how: how, before: a11yPopupCount(p), opener: p.focusKey()}
			p.tt.Close()
			if opened := o.open(t, e); opened != nil {
				opened.tt.Close()
				out = append(out, o)
				break
			}
		}
		if len(out) == 12 {
			break
		}
	}
	return out
}
