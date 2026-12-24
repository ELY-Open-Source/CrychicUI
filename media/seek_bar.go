package media

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SeekBarOptions tune a SeekBar.
type SeekBarOptions struct {
	// Step is a key's seek; zero gives 5 s.
	Step time.Duration
}

// SeekBar seeks pos, showing buffered and played parts.
func SeekBar(label string, pos *ui.Signal[time.Duration], buffered func() time.Duration, total time.Duration, o SeekBarOptions) ui.Element {
	bad := fmt.Sprintf("media: SeekBar %q needs a total above 0 with pos and buffered within it", label)
	if label == "" || pos == nil || buffered == nil || total <= 0 || o.Step < 0 {
		panic(bad)
	}
	within := func(d time.Duration) bool { return d >= 0 && d <= total }
	needs(func() bool { return within(pos.Get()) }, bad)
	loaded := checked(buffered, within, bad)
	if o.Step == 0 {
		o.Step = 5 * time.Second
	}
	root := ui.Column().BaseStyle(s.Gap(2)).Style(wide)
	return root.Children(func() {
		part := ui.AnimateTo(func() float32 { return float32(loaded.Get().Seconds() / total.Seconds()) }, ui.Snappy)
		rail(root, "SeekBar", label, pos, total, o.Step, func() {
			ui.Box().BaseStyle(s.Height(4)).Style(railTrack, s.Top(kit.Space(2)), s.Width(percent(part.Get)), s.Background(s.Palette.TextMuted.Alpha(0.35)))
		})
		between(func() string { return clock(pos.Get()) }, fixed(clock(total)))
	})
}
