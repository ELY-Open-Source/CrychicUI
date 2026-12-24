package feedback

import (
	"maps"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToasterOptions tune a Toaster.
type ToasterOptions struct {
	// Close names each close button; "Close" when empty.
	Close string
	// OnAction runs with the toast the user acted on.
	OnAction func(id string)
	// OnClose runs with the toast the user closed.
	OnClose func(id string)
}

var (
	toasterBase = s.Of(s.Justify(s.End), s.Align(s.End), s.Gap(8), s.Padding(16))
	toastMotion = leaving(ui.Snappy, s.X(40), s.Opacity(0))
)

// toastTone reads a toast's Type as a tone.
func toastTone(kind string) Tone {
	switch kind {
	case "", "info":
		return ToneInfo
	case "success":
		return ToneSuccess
	case "warning":
		return ToneWarning
	case "error":
		return ToneDanger
	}
	panic("feedback: unknown toast type " + kind)
}

// toastRow is a toast's element, and whether it stays.
type toastRow struct {
	root ui.Element
	in   ui.Reader[bool]
}

// live turns false as its exit begins.
func (r toastRow) live() bool { return r.root.Valid() && r.in.Peek() }

// stack holds, by ID, the toasts that Notify played for.
type stack map[string]toastRow

// arrive runs fresh once root shows a new toast.
func (k stack) arrive(id string, root ui.Element, fresh func(count int)) {
	// Off the window counts too: only an exit ends it.
	row := toastRow{root, root.InView(ui.InViewOptions{Margin: s.Edges{Top: 1e6, Right: 1e6, Bottom: 1e6, Left: 1e6}})}
	old := make([]toastRow, 0, 3)
	for _, r := range k {
		if r.live() {
			old = append(old, r)
		}
	}
	if len(old) < 3 {
		// With room for it, a hidden toast would show.
		maps.DeleteFunc(k, func(_ string, r toastRow) bool { return !r.live() })
	}
	last, known := k[id]
	replaced, landed := known && last.live(), false
	ui.Watch(row.in.Get, func(in, _ bool) {
		if !in || landed {
			return
		}
		landed = true
		count, added := 1, false
		for _, r := range old {
			if r.live() {
				count++
				// New toasts come last, a hidden one returns first.
				added = added || r.root.LayoutBounds().Y < root.LayoutBounds().Y
			}
		}
		k[id] = row
		if !known || !replaced && added {
			fresh(count)
		}
	})
}

// Toaster styles window toasts; Type picks info, success, warning, error.
func Toaster(o ToasterOptions) {
	def(&o.Close, "Close")
	heard := stack{}
	tell := func(fn func(id string), id string) {
		if fn != nil {
			fn(id)
		}
	}
	ui.ToastViewportBase(func(v ui.Element) {
		v.BaseStyle(toasterBase).Style(over).PassThrough(true)
	}, func(t ui.ToastParts) {
		tone := toastTone(t.Type)
		heard.arrive(t.ID, t.Root, func(count int) {
			sound.Play(sound.Notify)
			kit.Log("Toaster", "shown", "count", count)
		})
		// It takes the pointer, which stops the toasts' time.
		face := toastFace(t.Root).Style(toastMotion).OnHover(func(bool) {})
		kit.Arrive(face, kit.From{Y: 16, Fade: 1}, 0).Children(func() {
			toastBody(tone, t.Title, t.Description)
			dismiss := func(event string) {
				kit.Log("Toaster", event)
				delete(heard, t.ID)
				t.Dismiss()
				tell(o.OnClose, t.ID)
			}
			keys := ui.Column().BaseStyle(s.Gap(8)).Style(s.Align(s.End)).OnKey(func(k ui.KeyEvent) bool {
				if k.Key != ui.KeyEscape || k.Mods != 0 {
					return false
				}
				sound.Play(sound.Close)
				dismiss("escaped")
				return true
			})
			keys.Children(func() {
				cross(t.CloseButton().Label(o.Close), func() { dismiss("closed") })
				if t.Action == "" {
					return
				}
				a := kit.Press(t.ActionButton().BaseStyle(buttonBase).Style(plainLook, s.Radius(kit.Radius(1))))
				kit.OnClick(a, sound.Tap, func() {
					kit.Log("Toaster", "action")
					if t.OnAction != nil {
						t.OnAction()
					}
					delete(heard, t.ID)
					t.Dismiss()
					tell(o.OnAction, t.ID)
				}).Children(func() { ui.Text(t.Action).Style(s.SingleLine(true)) })
			})
		})
	})
}
