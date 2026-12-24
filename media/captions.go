package media

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Caption is text shown from From until To.
type Caption struct {
	ID       string
	From, To time.Duration
	Text     string
}

// CaptionsOptions tune a Captions.
type CaptionsOptions struct{}

// Captions shows the caption at pos, fading between lines.
func Captions[V ui.ListValue[Caption]](label string, lines V, pos func() time.Duration, o CaptionsOptions) ui.Element {
	bad := fmt.Sprintf("media: Captions %q needs a label, lines and a pos not negative", label)
	read := kit.List[Caption](lines)
	if label == "" || read == nil || len(ui.Untrack(read)) == 0 || pos == nil {
		panic(bad)
	}
	all := listed("Captions", label, read, func(l Caption) string { return l.ID }, func(now []Caption) {
		var end time.Duration
		for _, l := range now {
			if l.Text == "" || l.From < end || l.To <= l.From {
				panic(fmt.Sprintf("media: Captions %q lines need text and must run in order without overlap", label))
			}
			end = l.To
		}
	})
	at := checked(pos, func(d time.Duration) bool { return d >= 0 }, bad)
	shown := func() Caption {
		for _, l := range all() {
			if at.Get() >= l.From && at.Get() < l.To {
				return l
			}
		}
		return Caption{}
	}
	return group(ui.Box(), label).BaseStyle(s.Columns(s.Tracks(s.Fr(1))), s.MinHeight(40)).Style(wide).Children(func() {
		ui.DynamicOn(shown, func(l Caption) {
			if l == (Caption{}) {
				return
			}
			row := ui.Row().Style(cell, wide, s.Justify(s.Center), s.AlignSelf(s.End), leaving)
			kit.Arrive(row, kit.From{Fade: 1, Y: 4}, 0).Children(func() {
				ui.Text(l.Text).BaseStyle(s.Padding(4, 10)).Style(s.TextAlign(s.Center), s.Radius(kit.Radius(1)),
					s.Background(kit.Shade(0.72)), s.TextColor(ink()))
			})
		})
	})
}

// leaving fades an arrived element out.
var leaving = s.Of(ui.Animate(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: 200 * time.Millisecond}}), s.Exit(s.Opacity(0)))
