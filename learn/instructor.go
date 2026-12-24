package learn

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Teacher is an instructor; Rating runs 0 to 5.
type Teacher struct {
	Name, Role, Bio   string
	Rating            float64
	Students, Courses int
	Photo             *ui.Bitmap
}

// InstructorOptions word the card's button and stats.
type InstructorOptions struct{ Follow, Following, Rating, Students, Courses string }

// Instructor shows a teacher, stats and follow; cue Toggle.
func Instructor(teacher func() Teacher, followed *ui.Signal[bool], o InstructorOptions) ui.Element {
	now := ui.NewMemo(func() (k Teacher) {
		if teacher != nil {
			k = teacher()
		}
		if followed == nil || blank(k.Name) || !(k.Rating >= 0 && k.Rating <= 5) || k.Students < 0 || k.Courses < 0 {
			panic(fmt.Sprintf("learn: Instructor %q needs a rating of 0 to 5, counts of at least 0 and a state", k.Name))
		}
		return k
	})
	now.Peek()
	def(&o.Follow, "Follow")
	def(&o.Following, "Following")
	def(&o.Rating, "Rating")
	def(&o.Students, "Students")
	def(&o.Courses, "Courses")
	root := card(stackBase).Role(ui.RoleGroup)
	return root.Children(func() {
		teacherHead(now, o.Rating)
		ui.Show(func() bool { return now.Get().Bio != "" }, func() {
			ui.Text(func() string { return now.Get().Bio }).
				Style(rem(0.8), filled, s.TextColor(blend(s.Palette.Text, s.Palette.TextMuted, 0.3)))
		})
		teacherStats(now, o)
		word := either(followed.Get, o.Following, o.Follow)
		b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Justify(s.Center), s.Gap(6), s.Padding(10, 0)).
			Style(accentLook, filled, s.Checked(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)))).
			Label(word).Checked(followed)
		b.OnClick(func() {
			followed.Set(!followed.Peek())
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("Instructor", "followed", "on", followed.Peek())
		})
		b.Children(func() {
			ui.DynamicOn(either(followed.Get, "user-check", "user-plus"), func(mark string) {
				kit.Arrive(glyph(mark, 16), kit.From{Scale: 0.5, Fade: 1}, 0)
			})
			ui.Text(word).Style(rem(0.85), bold, kept)
		})
	})
}

// teacherHead is the photo, name, role and stars.
func teacherHead(now *ui.Memo[Teacher], stars string) {
	ui.Box().BaseStyle(across, s.Gap(12)).Style(filled).Children(func() {
		name := func() string { return now.Get().Name }
		photo := display.Avatar(name, func() *ui.Bitmap { return now.Get().Photo }).Style(s.Size(kit.Space(15)))
		kit.Arrive(photo, kit.From{Scale: 0.6, Fade: 1}, 0)
		ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
			ui.Text(name).Style(bold, fullLine)
			ui.Show(func() bool { return now.Get().Role != "" }, func() {
				kit.Muted(func() string { return now.Get().Role }).Style(rem(0.76), fullLine)
			})
			rating(stars, func() float64 { return now.Get().Rating })
		})
	})
}

// teacherStats is the row of three figures.
func teacherStats(now *ui.Memo[Teacher], o InstructorOptions) {
	number := grouped()
	stat := func(value func() string, label string) ui.Element {
		return ui.Column().BaseStyle(s.Gap(2), s.Align(s.Center), s.Padding(8)).
			Style(flexible, s.Basis(0), s.Radius(kit.Radius(1)), s.Background(s.Palette.SurfaceHover.Alpha(0.6))).Children(func() {
			kit.Numeric(value).Style(rem(0.95), bold, fullLine, middle)
			kit.Muted(label).Style(rem(0.66), fullLine, middle)
		})
	}
	ui.Row().Style(filled, s.Gap(kit.Space(2))).Children(func() {
		arrive := kit.Stagger()
		arrive(stat(func() string { return fmt.Sprintf("%.1f", now.Get().Rating) }, o.Rating))
		arrive(stat(func() string { return number(now.Get().Students) }, o.Students))
		arrive(stat(func() string { return number(now.Get().Courses) }, o.Courses))
	})
}
