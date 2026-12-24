// Package social holds social networking components.
package social

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// User is one social profile.
type User struct {
	ID, Name, Handle, Bio string
	Avatar, Cover         ui.ImageSource
}

// PostData is a post; Likes excludes the viewer.
type PostData struct {
	ID, Text, Time          string
	Author                  User
	Media                   ui.ImageSource
	Likes, Comments, Shares int
}

// PostState is one post's interaction state.
type PostState struct {
	Liked, Saved bool
	Action       string
}

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

func always[T any](v T) func() T { return func() T { return v } }

func pick(on func() bool, yes, no string) func() string {
	return func() string {
		if on() {
			return yes
		}
		return no
	}
}

func validUser(component string, u User) {
	if u.ID == "" || u.Name == "" {
		panic(fmt.Sprintf("social: %s user %q (%q) needs id and name", component, u.Name, u.ID))
	}
}

func validPost(component string, p PostData) {
	validUser(component, p.Author)
	if p.ID == "" || p.Text == "" || p.Likes < 0 || p.Comments < 0 || p.Shares < 0 {
		panic(fmt.Sprintf("social: %s post %q needs id, text and counts", component, p.ID))
	}
}

// needed panics on a nil v.
func needed(v any, component, what string) {
	if kit.IsNil(v) {
		panic("social: " + component + " requires non-nil " + what)
	}
}

// datum checks followed data now and on each change.
func datum[T any](read func() T, check func(T)) *ui.Memo[T] {
	m := ui.NewMemoFunc(func() (v T) {
		if read != nil {
			v = read()
		}
		check(v)
		return v
	}, nil)
	m.Peek()
	return m
}

// size is a font size of n root sizes.
func size(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// either follows on with one of two looks.
func either(on func() bool, yes, no s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr {
		if on() {
			return yes
		}
		return no
	})
}

// repaint paints e again as any read changes.
func repaint(e ui.Element, reads ...func() float32) {
	ui.Effect(func() {
		for _, read := range reads {
			read()
		}
		e.Repaint()
	})
}

// cover fills its parent with a picture.
func cover(src func() ui.ImageSource) { ui.Image(src).Fit(ui.Cover).Style(s.Size(s.Fill)) }

// avatar is a photo or colored initials, n spaces wide.
func avatar(who func() User, n float32) ui.Element {
	space := kit.Space(n * 0.36)
	return ui.Box().BaseStyle(s.Size(n*4)).Style(kept, s.AlignSelf(s.Center)).Children(func() {
		ui.Show(func() bool { return who().Avatar != nil }, func() {
			box := ui.Box().Style(s.Size(s.Fill), round, clipped, s.Background(s.Palette.SurfaceHover))
			kit.Arrive(box, kit.From{Fade: 1}, 0).Children(func() { cover(func() ui.ImageSource { return who().Avatar }) })
		}, func() {
			display.Avatar(func() string { return who().Name }, nil).Style(s.Size(s.Fill), s.FontSize(space))
		})
	})
}

// faces gives names, which may repeat, an ID by place.
func faces(names []string) []display.AvatarGroupItem {
	out := make([]display.AvatarGroupItem, len(names))
	for i, name := range names {
		out[i] = display.AvatarGroupItem{ID: fmt.Sprint(i), Name: name}
	}
	return out
}

// card is the shared arriving card surface.
func card(base ...s.Attr) ui.Element {
	return kit.Arrive(ui.Column().BaseStyle(base...).Style(cardLook, s.Radius(kit.Radius(1))), kit.From{Y: spaces(2), Fade: 1}, 0)
}

// glyph is a Lucide icon size DIP square.
func glyph[V ui.StringValue](name V, size float32) ui.Element {
	var el ui.Element
	switch v := any(name).(type) {
	case string:
		el = ui.Icon(icon.Must(v))
	case func() string:
		el = ui.Icon(func() *ui.SVG { return icon.Must(v()) })
	default:
		panic("social: glyph takes a string or a func")
	}
	return el.Style(s.Size(size), kept)
}

// turn arrives like kit.Arrive, from a rotation too.
func turn(e ui.Element, degrees, scale, fade float32) ui.Element {
	ease := func(from, to float32, o ui.KeyframeOptions) *ui.Animated {
		return ui.Keyframes([]ui.Keyframe{{Value: from}, {At: 200 * time.Millisecond, Value: to, Ease: ui.EaseOut}}, o)
	}
	e.Style(ui.LivePose(ui.AnimatedPose{Rotate: ease(degrees, 0, ui.KeyframeOptions{}), Scale: ease(scale, 1, ui.KeyframeOptions{})}))
	if fade > 0 {
		e.Style(ui.LiveOpacity(ease(1-fade, 1, ui.KeyframeOptions{NonMotion: true})))
	}
	return e
}

// ring is a circle starting at the top, clockwise.
func ring(cx, cy, r float32) *ui.Path {
	const k = 0.5522847498
	var p ui.Path
	p.MoveTo(cx, cy-r)
	p.CubeTo(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy)
	p.CubeTo(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r)
	p.CubeTo(cx-r*k, cy+r, cx-r, cy+r*k, cx-r, cy)
	p.CubeTo(cx-r, cy-r*k, cx-r*k, cy-r, cx, cy-r)
	return p.Close()
}

// numbers groups integers for the current locale.
func numbers() func(n any) string {
	c := ui.Current()
	return func(n any) string {
		return i18n.FormatNumber(c.Region().Get().FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
	}
}

// follow is a filled pill, outlined and checked once on.
func follow(label, text func() string, mark string, on func() bool) ui.Element {
	b := ui.ButtonBase().BaseStyle(buttonRow, s.Gap(4), s.Padding(4, 12)).Label(label).Checked(on)
	return kit.Press(b.Style(round, s.BorderWidth(1), either(on, followed, unfollowed))).Children(func() {
		ui.Show(on, func() { kit.Arrive(glyph("check", 14), kit.From{Scale: 0.4, Fade: 1}, 0) }, func() { glyph(mark, 14) })
		ui.Text(text).Style(size(0.8), bold, kept)
	})
}

// byline is an author's avatar, name, handle and time.
func byline(who func() User, when func() string) {
	ui.Box().BaseStyle(across, s.Gap(10)).Style(filled).Children(func() {
		avatar(who, 10)
		ui.Column().BaseStyle(s.Gap(1)).Style(flexible).Children(func() {
			ui.Text(func() string { return who().Name }).Style(size(0.88), bold, fullLine)
			ui.Box().BaseStyle(across, s.Gap(6)).Style(filled, muted).Children(func() {
				ui.Text(func() string { return who().Handle }).Style(size(0.75), s.MinWidth(0), s.SingleLine(true))
				ui.Show(func() bool { return when() != "" }, func() {
					dot()
					ui.Text(when).Style(size(0.75), kept)
				})
			})
		})
	})
}

// dot separates two muted texts.
func dot() { ui.Box().BaseStyle(s.Size(3)).Style(kept, round, s.Background(s.Palette.TextMuted)) }

// star is a five-pointed star path inside r.
func star(r ui.Rect) *ui.Path {
	var p ui.Path
	cx, cy, outer := r.X+r.W/2, r.Y+r.H*0.53, r.W/2
	for i := range 10 {
		rad := outer
		if i%2 == 1 {
			rad = outer * 0.45
		}
		a := float64(i)*math.Pi/5 - math.Pi/2
		x, y := cx+rad*float32(math.Cos(a)), cy+rad*float32(math.Sin(a))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return p.Close()
}

// stars draws five stars, rating of them filled.
func stars(rating int) {
	ui.Box().BaseStyle(across, s.Gap(2)).Style(kept).Role(ui.RoleMeter).Range(0, 5, rating).Children(func() {
		for i := range 5 {
			ink := s.Palette.Border
			if i < rating {
				ink = s.Palette.Warning
			}
			box := ui.Box().BaseStyle(s.Size(16)).Style(kept).Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) { p.FillPath(star(r), ink) }))
			kit.Arrive(box, kit.From{Scale: 0.4, Fade: 1}, time.Duration(i)*50*time.Millisecond)
		}
	})
}
