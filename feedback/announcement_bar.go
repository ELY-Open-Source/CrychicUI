package feedback

import (
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AnnouncementBarOptions tune an AnnouncementBar.
type AnnouncementBarOptions struct {
	// Every is how long each message shows; 4 s.
	Every time.Duration
}

var (
	newsBase = s.Height(36)
	newsLook = s.Of(filled, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Overflow(s.ClipY))
	newsText = s.Padding(10, 16)
	newsTurn = s.Of(leaving(ui.Snappy, s.Y(-36), s.Opacity(0)), s.Enter(s.Y(36), s.Opacity(0)))
)

// AnnouncementBar slides messages up in turn; OnChange hears rotations.
func AnnouncementBar(messages []string, o AnnouncementBarOptions) ui.Element {
	if len(messages) == 0 {
		panic("feedback: AnnouncementBar needs messages")
	}
	if slices.Contains(messages, "") {
		panic("feedback: AnnouncementBar messages need text")
	}
	if o.Every == 0 {
		o.Every = 4 * time.Second
	}
	if o.Every < 0 {
		panic("feedback: AnnouncementBar needs a positive Every")
	}
	c, turn := ui.Current(), ui.NewSignal(0)
	start, stop := c.Now(), func() {}
	ui.OnCleanup(func() { stop() })
	message := func(turn int) string { return messages[turn%len(messages)] }
	root := ui.Box().BaseStyle(newsBase).Style(newsLook).Role(ui.RoleStatus).Label(func() string { return message(turn.Get()) })
	var wait func()
	wait = func() {
		next := start.Add(time.Duration(turn.Peek()+1) * o.Every)
		stop = c.After(next.Sub(c.Now()), func() {
			turn.Set(int(c.Now().Sub(start) / o.Every))
			kit.Log("AnnouncementBar", "rotated", "index", turn.Peek()%len(messages))
			root.SetChanged()
			wait()
		})
	}
	if len(messages) > 1 {
		wait()
	}
	return root.Children(func() {
		ui.DynamicOn(turn.Get, func(turn int) {
			ui.Text(message(turn)).BaseStyle(newsText).Style(over, newsTurn, s.TextAlign(s.Center), bold, s.FontSize(kit.Rem(0.9)))
		})
	})
}
