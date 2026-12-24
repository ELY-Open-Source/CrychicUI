package devtools

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Header is one HTTP header.
type Header struct {
	Name, Value string
}

// RequestInfo is one request's detail; Body is optional.
type RequestInfo struct {
	Method, URL string
	Status      int
	Time        time.Duration
	Headers     []Header
	Body        string
}

// RequestDetailOptions word the tabs; Headers takes the count.
type RequestDetailOptions struct{ Headers, Body, NoBody string }

// RequestDetail shows headers and body tabs; cue Select.
func RequestDetail(req func() RequestInfo, tab *ui.Signal[int], o RequestDetailOptions) ui.Element {
	read := orZero(req)
	now := checked(func() RequestInfo {
		v := read()
		if v.Method == "" || v.URL == "" || v.Status < 100 || v.Status > 599 || v.Time < 0 || tab == nil || tab.Get() < 0 || tab.Get() > 1 {
			panic(fmt.Sprintf("devtools: RequestDetail %q needs a method, URL, status 100-599 and tab 0 or 1", v.URL))
		}
		return v
	})
	def(&o.Headers, "Headers %d")
	def(&o.Body, "Body")
	def(&o.NoBody, "No body")
	root := card(ui.RoleGroup)
	return root.Children(func() {
		requestHead(now.Get)
		ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Padding(0, 12)).Style(underRule).Role(ui.RoleTabList).Children(func() {
			for i, name := range []func() string{
				func() string { return fmt.Sprintf(o.Headers, len(now.Get().Headers)) },
				func() string { return o.Body },
			} {
				detailTab(name, func() bool { return tab.Get() == i }, func() {
					if tab.Peek() == i {
						return
					}
					tab.Set(i)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("RequestDetail", "tab", "index", i)
				})
			}
		})
		ui.DynamicOn(tab.Get, func(at int) {
			body := ui.Column().BaseStyle(s.Padding(8, 16, 16, 16)).Style(filled)
			kit.Arrive(body, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
				if at == 0 {
					detailHeaders(func() []Header { return now.Get().Headers })
				} else {
					detailBody(func() string { return now.Get().Body }, o)
				}
			})
		})
	})
}

// requestHead is a request's method, URL, status and time.
func requestHead(now func() RequestInfo) {
	ui.Box().BaseStyle(across, s.Gap(8), s.Padding(12, 16)).Style(filled).Children(func() {
		ui.Text(func() string { return now().Method }).
			Style(mono, rem(0.75), bold, kept, s.TextColor(func() s.Color { return methodInk(now().Method) }))
		ui.Text(func() string { return now().URL }).Style(mono, rem(0.78), restLine)
		kit.Chip(func() string { return strconv.Itoa(now().Status) }, func() s.Color { return statusInk(now().Status) })
		kit.Muted(func() string { return took(now().Time) }).Style(mono, rem(0.72), kept)
	})
}

// detailTab is a tab, underlined while on.
func detailTab(name func() string, on func() bool, pick func()) {
	b := kit.Press(ui.ButtonBase().BaseStyle(s.Direction(s.Vertical), s.Gap(6), s.Padding(8, 12, 0, 12)).
		Style(kept, snappy, muted, s.Hover(s.TextColor(s.Palette.Text)), s.Checked(s.TextColor(s.Palette.Text))))
	b.Label(name).Role(ui.RoleTab).Checked(on).OnClick(pick).Children(func() {
		ui.Text(name).Style(rem(0.8), bold, kept)
		ui.Box().BaseStyle(s.Height(2)).Style(filled, round, snappy, s.Background(s.Palette.Accent.Alpha(0)),
			s.When(on, s.Background(s.Palette.Accent)))
	})
}

// detailHeaders lists header names and values.
func detailHeaders(all func() []Header) {
	places(func() int { return len(all()) }, func(i int) {
		ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(12), s.Padding(4, 0)).Style(filled).Children(func() {
			kit.Muted(func() string { return nth(all(), i).Name }).BaseStyle(s.Width(144)).Style(mono, rem(0.72), kept)
			ui.Text(func() string { return nth(all(), i).Value }).Style(mono, rem(0.75), flexible)
		})
	})
}

// detailBody is the scrolling body, or a note without one.
func detailBody(body func() string, o RequestDetailOptions) {
	ui.Show(func() bool { return body() == "" }, func() {
		empty("file-x", o.NoBody)
	}, func() {
		ui.ScrollView().BaseStyle(s.MaxHeight(240), s.Padding(10)).Style(filled, s.Overflow(s.Scroll), s.Radius(kit.Radius(1)),
			s.Background(s.Palette.Surface)).Label(o.Body).Focusable().Children(func() {
			ui.Text(body).Style(mono, rem(0.75), filled)
		})
	})
}
