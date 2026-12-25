package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

const a11ySettle = 800 * time.Millisecond

// a11yInPage are overlay demos that open no popup; why.
var a11yInPage = map[string]string{
	"overlay/PreviewPane":   "a pane in the page",
	"overlay/EmojiPicker":   "a grid in the page",
	"overlay/DropOverlay":   "shows only while files are dragged over",
	"overlay/BusyVeil":      "a veil in the page",
	"overlay/LockOverlay":   "a veil in the page",
	"overlay/Paywall":       "a veil in the page",
	"overlay/MiniPlayer":    "a bar in the page",
	"overlay/FloatingPanel": "a panel in the page, moved: see TestA11yPointer",
	"overlay/PiPBox":        "a box in the page",
}

// Focus moves in, one Escape closes, focus returns.
func TestA11yPopups(t *testing.T) {
	for name := range a11yInPage {
		a11yListed(t, name)
	}
	for name := range a11yOpeners {
		a11yListed(t, name)
	}
	a11yEach(t, nil, func(t *testing.T, e Entry) {
		report := a11yReport(t, e)
		name := e.Category + "/" + e.Name
		found := a11yPopupsOf(t, e)
		_, listed := a11yOpeners[name]
		why, inPage := a11yInPage[name]
		switch {
		case inPage && len(found) > 0:
			report("opens a popup, yet is listed as %q", why)
		case len(found) == 0 && (listed || e.Category == "overlay" && !inPage):
			report("no key on a Tab stop opens its popup: %s", a11yWanted(name))
		}
		for _, o := range found {
			a11yCheckPopup(t, e, o, report)
		}
	})
}

func a11yFocusable(p *a11yPage) int {
	n := 0
	for _, a := range p.tt.AccessAll() {
		if a.Focusable {
			n++
		}
	}
	return n
}

func a11yWanted(name string) string {
	how, ok := a11yOpeners[name]
	switch {
	case !ok:
		return "Enter and Down on each stop show none"
	case how.typed != "":
		return "typing " + how.typed + " in " + how.on + " should show it"
	case how.hint:
		return "the focus on " + how.on + " should show it"
	}
	return "a Tab stop named " + how.on + " should open it"
}

func a11yCheckPopup(t *testing.T, e Entry, o a11yPopup, report func(string, ...any)) {
	t.Helper()
	p := o.open(t, e)
	if p == nil {
		report("the popup of %s does not open twice", o.opener)
		return
	}
	defer p.tt.Close()
	// Typed suggestions and hints leave the focus where it is.
	stays := o.how.hint || o.how.typed != "" || o.stop.on.Role == ui.RoleTextField
	if !stays && p.focusKey() == o.opener {
		closed := a11yAt(t, e, o.stop)
		adds := a11yFocusable(p) - a11yFocusable(closed)
		closed.tt.Close()
		report("opening from %s leaves the focus on it, not in the popup (it adds %d focusable elements)", o.opener, max(0, adds))
	}
	// Then "back on the opener" cannot be told.
	if o.opener == "nothing" {
		report("a popup opens from a stop screen readers are not told of")
	}
	p.key(0, ui.KeyEscape)
	p.tt.Advance(a11ySettle)
	if o.isOpen(p) {
		focus := p.focusKey()
		p.key(0, ui.KeyEscape)
		p.tt.Advance(a11ySettle)
		if o.isOpen(p) {
			report("Escape does not close the popup of %s (focus on %s)", o.opener, focus)
			return
		}
		report("the popup of %s needs two Escapes (focus on %s)", o.opener, focus)
	}
	if now := p.focusKey(); now != o.opener {
		report("after Escape the focus is on %s, not back on %s", now, o.opener)
	}
}
