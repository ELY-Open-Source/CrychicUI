package game

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChessClockOptions word the clock; Press takes a side name.
type ChessClockOptions struct {
	Names              [2]string
	Press, Pause, Flag string
}

// chessTime counts one side's time down; turn -1 pauses.
type chessTime struct {
	c     *ui.Context
	left  *ui.Signal[[2]time.Duration]
	turn  *ui.Signal[int]
	shown *ui.Signal[[2]time.Duration]
	later func(d time.Duration, fn func())
	// since is when running, a side or -1, began.
	since   time.Time
	running int
}

// now is both sides' time left at this instant.
func (k *chessTime) now() [2]time.Duration {
	v := k.left.Peek()
	if k.running >= 0 {
		v[k.running] = max(0, v[k.running]-k.c.Now().Sub(k.since))
	}
	return v
}

// flagged says the running side is out of time.
func (k *chessTime) flagged() bool { return k.running >= 0 && k.now()[k.running] == 0 }

// hand books used time and gives turn the clock.
func (k *chessTime) hand(turn int) {
	used := k.now()
	k.since, k.running = k.c.Now(), turn
	k.left.Set(used)
	k.turn.Set(turn)
}

// tick shows the time and wakes as it next changes.
func (k *chessTime) tick() {
	v := k.now()
	k.shown.Set(v)
	if k.running < 0 || v[k.running] == 0 {
		return
	}
	run := v[k.running]
	next := run % time.Second
	if run < 10*time.Second {
		next = run % (100 * time.Millisecond)
	}
	if next == 0 {
		next = min(run, 100*time.Millisecond)
	}
	k.later(next+time.Millisecond, k.tick)
}

// ChessClock runs one side's clock; turn -1 pauses; cue Tick.
func ChessClock(left *ui.Signal[[2]time.Duration], turn *ui.Signal[int], o ChessClockOptions) ui.Element {
	const bad = "game: ChessClock needs non-negative times and a turn of -1, 0 or 1"
	if left == nil || turn == nil {
		panic(bad)
	}
	type state struct {
		left [2]time.Duration
		turn int
	}
	now := ui.NewMemo(func() state {
		v := state{left.Get(), turn.Get()}
		if v.turn < -1 || v.turn > 1 || v.left[0] < 0 || v.left[1] < 0 {
			panic(bad)
		}
		return v
	})
	if o.Names == [2]string{} {
		o.Names = [2]string{"White", "Black"}
	}
	def(&o.Press, "End %s's move")
	def(&o.Pause, "Pause")
	def(&o.Flag, "Time")
	c := ui.Current()
	k := &chessTime{c: c, left: left, turn: turn, shown: ui.NewSignal([2]time.Duration{}), later: timer(), since: c.Now(), running: -1}
	first := true
	ui.Watch(now.Get, func(v, _ state) {
		switch {
		case first:
			first, k.running = false, v.turn
		case v.turn != k.running:
			// A caller's turn change keeps the last side's used time.
			k.hand(v.turn)
		}
		k.tick()
	})
	flagged := func() bool { return now.Get().turn >= 0 && k.shown.Get()[now.Get().turn] == 0 }
	root := card(s.Gap(12), s.Padding(12)).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			for i, name := range o.Names {
				chessSide(name, o.Flag, func() bool { return now.Get().turn == i }, func() time.Duration { return k.shown.Get()[i] }).
					Label(fmt.Sprintf(o.Press, name)).Disabled(func() bool { return flagged() || now.Get().turn == 1-i }).
					OnClick(func() {
						if k.flagged() || k.running == 1-i {
							return
						}
						k.hand(1 - i)
						root.SetChanged()
						sound.Play(sound.Tick)
						kit.Log("ChessClock", "pressed", "side", i)
					})
			}
		})
		p := kit.Press(ui.ButtonBase().BaseStyle(across, s.Justify(s.Center), s.Gap(6), s.Padding(6, 16)).Style(quietLook)).
			Label(o.Pause).Disabled(func() bool { return now.Get().turn < 0 || flagged() })
		p.OnClick(func() {
			if k.running < 0 || k.flagged() {
				return
			}
			k.hand(-1)
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("ChessClock", "paused")
		})
		p.Children(func() {
			glyph("pause", 14)
			ui.Text(o.Pause).Style(rem(0.8), bold, kept)
		})
	})
}

// chessSide is a side's big button, lit on its turn.
func chessSide(name, flag string, on func() bool, left func() time.Duration) ui.Element {
	ground := func() s.Color {
		switch {
		case !on():
			return s.Palette.SurfaceHover
		case left() == 0:
			return s.Palette.Danger
		case left() < 10*time.Second:
			return s.Palette.Warning
		}
		return s.Palette.Accent
	}
	b := kit.Press(ui.ButtonBase().BaseStyle(centered, s.Gap(4), s.Height(120)).Style(flexible, s.Basis(0),
		s.Radius(kit.Radius(1.5)), s.Background(ground), s.TextColor(either(on, s.Palette.AccentText, s.Palette.Text))))
	return b.Children(func() {
		ui.Text(name).BaseStyle(s.MaxWidth(120)).Style(rem(0.8), bold, s.SingleLine(true))
		kit.Numeric(func() string {
			if on() && left() == 0 {
				return flag
			}
			return tenths(left())
		}).Style(mono, rem(1.9), bold, kept)
	})
}

// tenths formats m:ss, with tenths under ten seconds.
func tenths(d time.Duration) string {
	if d < 10*time.Second {
		return fmt.Sprintf("0:%02d.%d", d/time.Second, d%time.Second/(100*time.Millisecond))
	}
	secs := int64(d / time.Second)
	if d%time.Second != 0 {
		secs++
	}
	return clock(secs)
}
