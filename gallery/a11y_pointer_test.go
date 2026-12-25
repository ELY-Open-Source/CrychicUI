package gallery

import (
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// a11yAct is a pointer deed keys must match.
type a11yAct struct {
	// want matches the demo's log; "" reads the texts shown.
	want string
	// on is dragged by dx, dy; "" sweeps.
	on     string
	dx, dy float32
	// back starts left of the text, at a thumb.
	back float32
}

// a11yActs are those a count of silent keys would miss.
var a11yActs = map[string]a11yAct{
	"layout/SplitPane":       {want: `^width: `, on: "Divider", dx: 60},
	"layout/SplitStack":      {want: `^height: `, on: "Divider", dy: 40},
	"button/SlideConfirm":    {want: `^confirmed`, on: "Slide to confirm", dx: 600, back: 20},
	"motion/SwipeActions":    {want: `^action `},
	"motion/CardStack":       {want: `^top `},
	"motion/PullRefresh":     {want: `^refreshing`, on: "Morning run", dy: 250},
	"fx/ClickBurst":          {want: `^burst`},
	"fx/WaterRipple":         {want: `^ripple`},
	"overlay/FloatingPanel":  {want: `^moved to `},
	"schedule/EventBlock":    {want: `^moved `},
	"schedule/DragCreate":    {want: `^created `},
	"project/Timeline":       {want: `^ends `},
	"data/ReorderList":       {want: `^\w+, \w+`},
	"data/ColumnPicker":      {want: `first (Role|Age|Team|Started)`},
	"data/Inventory":         {},
	"media/AvatarUpload":     {want: `pan .*[1-9]`},
	"input/MultiCombo":       {want: `^items: 0`},
	"mail/MailRow":           {want: `^archived true`},
	"chat/HoldToRecord":      {want: `^recording true`},
	"motion/Marquee":         {want: `^paused`}, // by hover
	"motion/VerticalMarquee": {want: `^paused`},
}

// a11ySwipes swipe one text, then click another.
var a11ySwipes = map[string][2]string{"motion/SwipeActions": {"Swipe this row left", "Archive"}}

// a11ySweep does what a pointer can all over the demo.
func a11ySweep(t testing.TB, e Entry, hoverOnly bool) []string {
	t.Helper()
	p := a11yOpen(t, e)
	r := p.box.Bounds()
	p.tt.Close()
	var out []string
	p = a11yOpen(t, e)
	for y := r.Y + 6; y < r.Y+min(r.H, 840); y += 22 {
		for x := r.X + 10; x < r.X+r.W; x += 40 {
			if hoverOnly {
				p.tt.MoveTo(ui.Point{X: x, Y: y})
			} else {
				p.tt.ClickAt(ui.Point{X: x, Y: y})
			}
			p.tt.Advance(100 * time.Millisecond)
		}
	}
	if hoverOnly {
		// Leaving is hover too.
		p.tt.MoveTo(ui.Point{X: 895, Y: 895})
		p.tt.Advance(100 * time.Millisecond)
	}
	out = append(out, p.logs...)
	p.tt.Close()
	if hoverOnly {
		return out
	}
	for _, d := range []ui.Point{{X: 300}, {X: -300}, {Y: 200}, {Y: -200}} {
		p = a11yOpen(t, e)
		for y := r.Y + 14; y < r.Y+min(r.H, 840); y += max(30, r.H/8) {
			for _, fx := range []float32{0.1, 0.5, 0.9} {
				a := ui.Point{X: r.X + r.W*fx, Y: y}
				p.tt.Drag(a, ui.Point{X: a.X + d.X, Y: a.Y + d.Y})
				p.tt.Advance(300 * time.Millisecond)
			}
		}
		out = append(out, p.logs...)
		p.tt.Close()
	}
	return out
}

type a11yPress struct {
	mods ui.Modifiers
	key  ui.Key
}

// a11ySequences are the ways a key equivalent might be spelled.
func a11ySequences() [][]a11yPress {
	var out [][]a11yPress
	k := func(keys ...ui.Key) []a11yPress {
		var s []a11yPress
		for _, key := range keys {
			s = append(s, a11yPress{key: key})
		}
		return s
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace, ui.KeyRight, ui.KeyLeft, ui.KeyDown, ui.KeyUp,
		ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown, ui.KeyDelete, ui.KeyBackspace} {
		out = append(out, k(key))
	}
	for _, m := range []ui.Modifiers{ui.Shift, ui.Alt, ui.Ctrl} {
		for _, key := range []ui.Key{ui.KeyRight, ui.KeyLeft, ui.KeyDown, ui.KeyUp} {
			out = append(out, []a11yPress{{m, key}})
		}
	}
	for _, pick := range []ui.Key{ui.KeySpace, ui.KeyEnter} {
		for _, way := range []ui.Key{ui.KeyRight, ui.KeyDown, ui.KeyLeft, ui.KeyUp} {
			out = append(out, k(pick, way, pick))
		}
	}
	// A list moves only its chosen row.
	for _, way := range []ui.Key{ui.KeyDown, ui.KeyUp} {
		out = append(out, []a11yPress{{key: ui.KeyDown}, {ui.Alt, way}},
			[]a11yPress{{key: ui.KeySpace}, {ui.Alt, way}})
	}
	return append(out, k(ui.KeyDown, ui.KeyEnter), k(ui.KeyRight, ui.KeyEnter), k(ui.KeyEnter, ui.KeyDown, ui.KeyEnter),
		[]a11yPress{{ui.Shift, ui.KeyF10}, {key: ui.KeyEnter}}, k(ui.KeyContextMenu, ui.KeyEnter),
		k(ui.KeyEnter, ui.KeyDown, ui.KeyEnter, ui.KeyBackspace))
}

// a11yKeyed reports whether some keys on some stop do it.
func a11yKeyed(t testing.TB, e Entry, did func(before string, p *a11yPage) bool) bool {
	t.Helper()
	for _, st := range a11yStops(t, e) {
		for _, seq := range a11ySequences() {
			p := a11yAt(t, e, st)
			before := strings.Join(p.tt.Texts(), "\n")
			for _, press := range seq {
				p.key(press.mods, press.key)
			}
			ok := did(before, p)
			p.tt.Close()
			if ok {
				return true
			}
		}
		// A key held down, as for hold to record.
		p := a11yAt(t, e, st)
		before := strings.Join(p.tt.Texts(), "\n")
		p.tt.KeyPress(0, ui.KeySpace)
		p.tt.Advance(time.Second)
		ok := did(before, p)
		p.tt.KeyRelease(0, ui.KeySpace)
		p.tt.Close()
		if ok {
			return true
		}
	}
	return false
}

// a11yDrag does the act's own gesture and reads the logs.
func a11yDrag(t testing.TB, e Entry, a a11yAct, report func(string, ...any)) (logs []string, before, after string) {
	t.Helper()
	p := a11yOpen(t, e)
	defer p.tt.Close()
	before = strings.Join(p.tt.Texts(), "\n")
	swipe, swiped := a11ySwipes[e.Category+"/"+e.Name]
	if swiped {
		a.on, a.dx = swipe[0], -150
	}
	r, ok := p.tt.Find(a.on)
	if !ok {
		report("the pointer check finds no %q to drag", a.on)
		return nil, "", ""
	}
	from := r.Center()
	if a.back != 0 {
		from.X = r.X - a.back
	}
	p.tt.Drag(from, ui.Point{X: from.X + a.dx, Y: from.Y + a.dy})
	p.tt.Advance(time.Second)
	if swiped {
		if err := p.tt.Click(swipe[1]); err != nil {
			report("the pointer check cannot click %q: %v", swipe[1], err)
		}
		p.tt.Advance(time.Second)
	}
	return p.logs, before, strings.Join(p.tt.Texts(), "\n")
}

func a11yCheckAct(t *testing.T, e Entry, a a11yAct, report func(string, ...any)) {
	t.Helper()
	want := regexp.MustCompile(a.want)
	logged := func(logs []string) bool { return slices.ContainsFunc(logs, want.MatchString) }
	did := func(_ string, p *a11yPage) bool { return logged(p.logs) }
	switch {
	case e.Name == "Inventory":
		// Its demo logs nothing: the order of the texts tells.
		did = func(before string, p *a11yPage) bool {
			return a11yStock(strings.Split(before, "\n")) != a11yStock(p.tt.Texts())
		}
	case e.Name == "MultiCombo":
		// Removing needs adding first, so only keys prove it.
		did = a11yRemoves
	case a.on != "" || a11ySwipes[e.Category+"/"+e.Name][0] != "":
		if logs, _, _ := a11yDrag(t, e, a, report); !logged(logs) {
			report("the pointer check no longer logs %q (logs %q)", a.want, logs)
		}
	default:
		if logs := a11ySweep(t, e, false); !logged(logs) {
			report("the pointer check no longer logs %q", a.want)
		}
	}
	if !a11yKeyed(t, e, did) {
		what := "what the pointer does there (log " + a.want + ")"
		switch e.Name {
		case "Marquee", "VerticalMarquee":
			what = "pausing it, which only hovering does"
		case "Inventory":
			what = "rearranging the stock by drag"
		case "MultiCombo":
			what = "adding a chip and taking it away again"
		}
		report("mouse only: no Tab stop and key does %s", what)
	}
}

// a11yStock is the order the stock's names show in.
func a11yStock(texts []string) string {
	var names []string
	for _, x := range texts {
		if x == "Bolts" || x == "Nuts" || x == "Washers" {
			names = append(names, x)
		}
	}
	return strings.Join(names, " ")
}

// a11yRemoves removes the added chip from any later stop.
func a11yRemoves(_ string, p *a11yPage) bool {
	if !slices.Contains(p.logs, "items: 1") {
		return false
	}
	gone := func() bool { return slices.Contains(p.logs, "items: 0") }
	p.key(0, ui.KeyEscape)
	for _, back := range []ui.Modifiers{ui.Shift, 0} {
		for range 4 {
			for _, k := range []ui.Key{ui.KeyBackspace, ui.KeyDelete} {
				if p.key(0, k); gone() {
					return true
				}
			}
			if a, ok := p.focus(); ok && a.Role == ui.RoleButton {
				if p.key(0, ui.KeyEnter); gone() {
					return true
				}
			}
			p.key(back, ui.KeyTab)
		}
	}
	return gone()
}

// a11ySilent reports a demo only the pointer drives.
func a11ySilent(t *testing.T, e Entry, report func(string, ...any)) {
	t.Helper()
	p := a11yOpen(t, e)
	p.tt.Advance(20 * time.Second)
	idle := slices.Clone(p.logs)
	p.tt.Close()
	pointed := a11ySweep(t, e, false)
	if len(pointed) == 0 {
		return
	}
	idle = append(idle, a11ySweep(t, e, true)...)
	digits := regexp.MustCompile(`[0-9]+`)
	plain := func(l string) string { return digits.ReplaceAllString(l, "#") }
	ambient := map[string]bool{}
	for _, l := range idle {
		ambient[plain(l)] = true
	}
	var lost []string
	for _, l := range pointed {
		if !ambient[plain(l)] && !slices.Contains(lost, plain(l)) {
			lost = append(lost, plain(l))
		}
	}
	if len(lost) == 0 || a11yKeyed(t, e, func(_ string, p *a11yPage) bool { return len(p.logs) > 0 }) {
		return
	}
	sort.Strings(lost)
	report("mouse only: clicks and drags log %q, and no Tab stop answers a key", lost[:min(3, len(lost))])
}

// What the pointer does, the keyboard does too.
func TestA11yPointer(t *testing.T) {
	for name := range a11yActs {
		a11yListed(t, name)
	}
	a11yEach(t, nil, func(t *testing.T, e Entry) {
		report := a11yReport(t, e)
		if act, ok := a11yActs[e.Category+"/"+e.Name]; ok {
			a11yCheckAct(t, e, act, report)
			return
		}
		a11ySilent(t, e, report)
	})
}
