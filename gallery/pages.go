package gallery

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func (a *App) pages() {
	a.router.View(func(r *ui.Route) {
		k, e, ok := find(r.Path())
		var body, demo ui.Element
		switch {
		case !ok:
			notFound()
		case e != nil:
			r.Title(e.Name)
			body, demo = a.entryPage(*e)
		case k != nil:
			r.Title(k.Name)
			body = a.categoryPage(*k)
		default:
			r.Title("CrychicUI")
			body = a.home()
		}
		a.track(r, body, demo)
	})
}

// track has Snapshot tell r's page while body is seen.
func (a *App) track(r *ui.Route, body, demo ui.Element) {
	p := shownPage{path: r.Path(), seen: body.InView(ui.InViewOptions{}), demo: demo}
	ui.Watch(r.Active, func(on, _ bool) {
		if on {
			a.shown = p
		}
	})
}

// page returns the column fn fills: no height when empty.
func page(fn func()) (body ui.Element) {
	ui.ScrollView().Style(s.Grow(1)).Children(func() {
		ui.Column().BaseStyle(s.Padding(32)).Style(s.Width(s.Fill), s.MaxWidth(kit.Rem(64))).Children(func() {
			body = ui.Column().BaseStyle(s.Gap(16)).Style(s.Width(s.Fill)).Children(fn)
		})
	})
	return body
}

func title(text string, rem float32) {
	ui.Text(text).Style(bold, s.FontSize(kit.Rem(rem)))
}

func notFound() {
	page(func() {
		title("Not found", 1.5)
		kit.Muted("No component lives at this address.")
	})
}

func (a *App) home() ui.Element {
	return page(func() {
		title("CrychicUI", 2)
		kit.Muted("Components for MyGo native UI, in MyGo's own look, with motion and sound.")
		ui.Row().BaseStyle(bar, s.Gap(16)).Children(func() {
			stat("Components", len(entries))
			stat("Categories", len(Categories))
			stat("Sound cues", len(sound.Cues()))
		})
		ui.Row().BaseStyle(bar, s.Wrap(true)).Style(s.Width(s.Fill)).Children(func() {
			for _, k := range Categories {
				a.categoryCard(k)
			}
		})
	})
}

func stat(label string, n int) {
	kit.Card().BaseStyle(s.Gap(4), s.Padding(12, 16)).Children(func() {
		kit.Muted(label)
		title(fmt.Sprint(n), 1.5)
	})
}

func (a *App) categoryCard(k Category) {
	kit.Press(kit.Lift(kit.Card())).BaseStyle(s.Gap(4), s.Padding(12)).Style(s.Width(kit.Rem(13))).
		Role(ui.RoleButton).Focusable().Label(k.Name).OnClick(func() { a.Go("/c/" + k.Key) }).Children(func() {
		// An Icon centers itself in a column.
		ui.Icon(icon.Must(k.Icon)).Style(fixed16, s.AlignSelf(s.Start))
		ui.Text(k.Name).Style(bold)
		kit.Muted(fmt.Sprintf("%d components", len(inCategory(k.Key))))
	})
}

func (a *App) categoryPage(k Category) ui.Element {
	return page(func() {
		title(k.Name, 1.5)
		list := inCategory(k.Key)
		kit.Muted(fmt.Sprintf("%d components", len(list)))
		for _, e := range list {
			a.entryRow(e)
		}
	})
}

func (a *App) entryPage(e Entry) (body, demo ui.Element) {
	body = page(func() {
		kit.Muted(fmt.Sprintf("%04d · %s", e.ID, e.Category))
		title(e.Name, 1.5)
		kit.Muted(e.Summary)
		demo = kit.Card().BaseStyle(s.Padding(24)).Style(s.Width(s.Fill)).Children(func() { e.Demo(a.logger(e)) })
		ui.Text("Code").Style(bold)
		editor.View(codePanel(e)).Style(s.Width(s.Fill), s.Height(kit.Rem(22)))
	})
	return body, demo
}
