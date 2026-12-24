package learn

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func clayQuestion() Question {
	return Question{ID: "clay", Text: "Which clay body matures lowest?", Answer: "e", Explain: "Earthenware matures near cone 06.",
		Choices: []Choice{{"e", "Earthenware"}, {"s", "Stoneware"}, {"p", "Porcelain"}}}
}

func TestFlashcardFlips(t *testing.T) {
	up := ui.NewSignal(false)
	var n *int
	tt := uitest.Open(t, uitest.Padded(func() { n = edits(Flashcard("Cone 6 reaches?", "About 1,222 °C", up, FlashcardOptions{})) }), 400, 400)
	uitest.Rests(t, tt, "a new card")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Cone 6 reaches?")
	uitest.Cues(t, before, sound.Swipe)
	tt.Advance(100 * time.Millisecond)
	if tt.HasExactText("Answer") {
		t.Error("the answer shows before the card is edge-on")
	}
	uitest.Settles(t, tt, "a flip")
	holds(t, "flipped", up, true)
	changed(t, n, 1)
	shows(t, tt, "About 1,222 °C", "Answer")
	uitest.Click(t, tt, "About 1,222 °C")
	tt.Advance(100 * time.Millisecond)
	uitest.Click(t, tt, "Cone 6 reaches?")
	for range 6 {
		if tt.HasExactText("Question") {
			t.Fatal("a flip turned back before edge-on showed the question")
		}
		tt.Advance(60 * time.Millisecond)
	}
	tt.SetReduceMotion(true)
	uitest.Rests(t, tt, "less motion")
	uitest.Click(t, tt, "About 1,222 °C")
	tt.Frame()
	if !tt.HasExactText("Question") {
		t.Error("with Reduce Motion the question waits")
	}
	n0 := *n
	tt.Advance(time.Second)
	up.Set(true)
	tt.Frame()
	shows(t, tt, "Answer")
	changed(t, n, n0)
	panics(t, `learn: Flashcard " " needs a front, a back and a side`, func() { Flashcard(" ", "b", up, FlashcardOptions{}) })
	panics(t, `learn: Flashcard "a" needs a front, a back and a side`, func() { Flashcard("a", "b", nil, FlashcardOptions{}) })
}

func TestQuizChecks(t *testing.T) {
	picked, checked := ui.NewSignal(""), ui.NewSignal(false)
	var n *int
	tt := open(t, func() { n = edits(Quiz(clayQuestion, picked, checked, QuizOptions{})) }, 420, 500)
	_ = tt.Click("Check")
	tt.Frame()
	if checked.Peek() {
		t.Fatal("checked with nothing picked")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Stoneware")
	uitest.Click(t, tt, "Check")
	uitest.Cues(t, before, sound.Select, sound.Error)
	uitest.Rests(t, tt, "a wrong answer")
	holds(t, "checked", checked, true)
	changed(t, n, 2)
	shows(t, tt, "Not quite", "Earthenware matures near cone 06.")
	_ = tt.Click("Porcelain")
	tt.Frame()
	holds(t, "a checked quiz's pick", picked, "s")
	checked.Set(false)
	picked.Set("")
	tt.Frame()
	lacks(t, tt, "Not quite")
	if tt.Checked("Stoneware") {
		t.Error("the cleared pick still shows")
	}
	changed(t, n, 2)
	before = uitest.Baseline()
	uitest.Click(t, tt, "Earthenware")
	uitest.Click(t, tt, "Check")
	uitest.Cues(t, before, sound.Select, sound.Success)
	tt.Frame()
	shows(t, tt, "Correct")
	panics(t, `learn: Quiz "Which clay body matures lowest?" needs 2 to 6 choices and an answer among them`, func() {
		q := clayQuestion()
		q.Answer = "x"
		Quiz(fixed(q), ui.NewSignal(""), ui.NewSignal(false), QuizOptions{})
	})
	bad := `learn: Quiz "Which clay body matures lowest?" needs a pick in range, and one before checking`
	panics(t, bad, func() { Quiz(clayQuestion, ui.NewSignal(""), ui.NewSignal(true), QuizOptions{}) })
	panics(t, bad, func() { Quiz(clayQuestion, nil, ui.NewSignal(false), QuizOptions{}) })
	refuses(t, tt, bad, func() { picked.Set("x") })
}

func TestQuizResultScores(t *testing.T) {
	qs := []Question{clayQuestion(), {ID: "first", Text: "First firing?", Choices: []Choice{{"g", "Glaze"}, {"b", "Bisque"}}, Answer: "b"},
		{ID: "hot", Text: "Hottest cone?", Choices: []Choice{{"06", "06"}, {"6", "6"}, {"10", "10"}}, Answer: "10"}}
	picks := list("e", "g", "")
	tt := open(t, func() { QuizResult(qs, picks, QuizResultOptions{}) }, 420, 600)
	shows(t, tt, "33%", "1 of 3 correct", "Keep practicing", "You chose Glaze", "Answer: Bisque", "Skipped", "Answer: 10")
	picks.Set([]string{"e", "b", "10"})
	uitest.Rests(t, tt, "other picks")
	shows(t, tt, "100%", "Passed")
	lacks(t, tt, "Skipped", "You chose Glaze")
	tt = open(t, func() { QuizResult(qs, []string{"e", "b", "06"}, QuizResultOptions{Pass: 0.6}) }, 420, 600)
	shows(t, tt, "Passed", "67%")
	panics(t, `learn: QuizResult "Quiz results" needs questions, a pick each and a pass share in 0..1`, func() {
		QuizResult(qs, []string{"e", "g", "06"}, QuizResultOptions{Pass: math.NaN()})
	})
	panics(t, `learn: QuizResult "Hottest cone?" pick 3 is out of range`, func() { QuizResult(qs, []string{"e", "g", "3"}, QuizResultOptions{}) })
}

func TestPercentEdges(t *testing.T) {
	for _, c := range [][3]int{{199, 200, 99}, {1, 1000, 1}, {0, 5, 0}, {5, 5, 100}, {2, 3, 67}} {
		if got := percent(c[0], c[1]); got != c[2] {
			t.Errorf("percent(%d, %d) = %d, want %d", c[0], c[1], got, c[2])
		}
	}
}

func clayLessons() []Lesson {
	return []Lesson{{"w", "Wedging", "hand", 12, true}, {"c", "Centering", "circle-dot", 18, true},
		{"p", "Pulling walls", "move-vertical", 22, false}, {"g", "Glazing", "paintbrush", 25, false}}
}

func TestLessonPathPicks(t *testing.T) {
	lessons, picked := list(clayLessons()...), ui.NewSignal("p")
	var n *int
	tt := uitest.Open(t, uitest.Padded(func() {
		ui.Column().Style(s.Width(300)).Children(func() { n = edits(LessonPath(lessons, picked, LessonPathOptions{})) })
	}), 320, 600)
	tt.Advance(2 * time.Second)
	if !tt.Animating() {
		t.Error("the current lesson does not pulse")
	}
	before := uitest.Baseline()
	_ = tt.Click("Glazing, locked")
	tt.Frame()
	uitest.Click(t, tt, "Centering")
	uitest.Cues(t, before, sound.Select)
	holds(t, "picked", picked, "c")
	changed(t, n, 1)
	picked.Set("w")
	tt.Frame()
	if !tt.Checked("Wedging") || tt.Checked("Centering") {
		t.Error("an outside pick does not show")
	}
	changed(t, n, 1)
	for _, name := range []string{"Wedging", "Centering", "Pulling walls", "Glazing", "Lesson 4 · 25 min"} {
		inside(t, name, uitest.Find(t, tt, name), 10, 310)
	}
	all := clayLessons()
	for i := range all {
		all[i].Done = true
	}
	lessons.Set(all)
	uitest.Rests(t, tt, "a finished path")
	uitest.Click(t, tt, "Glazing")
	holds(t, "picked once unlocked", picked, "g")
	panics(t, `learn: LessonPath lesson "Glazing" is done after an open one`, func() {
		l := clayLessons()
		l[3].Done = true
		LessonPath(l, ui.NewSignal(""), LessonPathOptions{})
	})
	panics(t, `learn: LessonPath item "Wedging" is blank or repeated`, func() {
		l := clayLessons()
		l[1].Title = "Wedging"
		LessonPath(l, ui.NewSignal(""), LessonPathOptions{})
	})
	refuses(t, tt, "learn: LessonPath needs lessons and a pick in range", func() { picked.Set("x") })
}

func TestCourseCardText(t *testing.T) {
	k := ui.NewSignal(Course{Title: "Wheel throwing basics", Author: "Priya Nair", Lessons: 12, Done: 5, Minutes: 200})
	tt := open(t, func() { CourseCard(k.Get, CourseCardOptions{}) }, 360, 500)
	shows(t, tt, "42% complete", "12 lessons", "3h 20m")
	k.Set(Course{Title: "Glaze tests", Author: "Daniel Okafor", Lessons: 1, Done: 1, Minutes: 45})
	uitest.Settles(t, tt, "another course")
	shows(t, tt, "Completed", "1 lesson", "45 min", "Glaze tests")
	shows(t, open(t, func() { CourseCard(k.Get, CourseCardOptions{}) }, 360, 500), "Completed", "1 lesson", "45 min")
	bad := `learn: CourseCard "x" needs an author, lessons and 0 <= done <= lessons`
	panics(t, bad, func() { CourseCard(fixed(Course{Title: "x", Author: "y", Lessons: 2, Done: 3}), CourseCardOptions{}) })
	refuses(t, tt, bad, func() { k.Set(Course{Title: "x", Author: "y", Lessons: 2, Done: 3}) })
}

func TestStudyStreakWeek(t *testing.T) {
	days := list(StudyDay{"1", "Mon", 25, false}, StudyDay{"2", "Tue", 40, false}, StudyDay{"3", "Wed", 0, false}, StudyDay{"4", "Thu", 30, false},
		StudyDay{"5", "Fri", 22, false}, StudyDay{"6", "Sat", 12, true}, StudyDay{"7", "Sun", 0, false})
	streak := ui.NewSignal(3.0)
	tt := open(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() { StudyStreak(days, streak, StudyStreakOptions{}) })
	}, 320, 400)
	shows(t, tt, "129 min this week", "3-day streak")
	for _, name := range []string{"Mon", "Sun", "40 min"} {
		inside(t, name, uitest.Find(t, tt, name), 10, 310)
	}
	ringed := plot(t, tt, ui.RoleMeter, "Sun")
	redraws(t, tt, "a day at its goal", ringed, func() {
		all := append([]StudyDay(nil), days.Peek()...)
		all[6].Minutes = 20
		days.Set(all)
		streak.Set(4)
	})
	shows(t, tt, "149 min this week", "4-day streak")
	panics(t, `learn: StudyStreak "Study streak" has 2 days marked today`, func() {
		StudyStreak([]StudyDay{{ID: "1", Label: "Mon", Today: true}, {ID: "2", Label: "Tue", Today: true}}, 0, StudyStreakOptions{})
	})
	panics(t, `learn: StudyStreak day "Tue" has 1 minutes`, func() {
		StudyStreak([]StudyDay{{ID: "1", Label: "Mon", Minutes: math.MaxInt}, {ID: "2", Label: "Tue", Minutes: 1}}, 0, StudyStreakOptions{})
	})
	refuses(t, tt, `learn: StudyStreak "Study streak" needs 1 to 7 days, a streak and a goal of at least 0`, func() { streak.Set(-1) })
}

func clayWords() []Word {
	return []Word{{ID: "raku", Term: "Raku", Reading: "ra-ku", Meaning: "Low-fired ware.", Example: "Pulled glowing from the kiln.", Tone: 440},
		{ID: "tenmoku", Term: "Tenmoku", Meaning: "An iron glaze.", Example: "Breaks rust to black.", Tone: 494},
		{ID: "wabi", Term: "Wabi-sabi", Meaning: "Worn beauty."}}
}

func TestVocabularyOpensAndPlays(t *testing.T) {
	words, opened, played := list(clayWords()...), ui.NewSignal(""), ui.NewSignal(0)
	var n *int
	tt := open(t, func() { n = edits(Vocabulary(words, opened, VocabularyOptions{Played: played})) }, 420, 500)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Tenmoku")
	uitest.Rests(t, tt, "an open word")
	holds(t, "open", opened, "tenmoku")
	shows(t, tt, "Breaks rust to black.")
	lacks(t, tt, "Pulled glowing from the kiln.")
	uitest.Click(t, tt, "Listen to Raku")
	uitest.Cues(t, before, sound.Tap, sound.Note)
	holds(t, "played", played, 1)
	changed(t, n, 2)
	if tt.Timers() != 1 {
		t.Errorf("%d timers after a tone", tt.Timers())
	}
	uitest.Rests(t, tt, "a tone")
	if _, ok := tt.Find("Listen to Wabi-sabi"); ok {
		t.Error("a word without a tone has a listen button")
	}
	swapUnderPress(t, tt, "Raku", func() {
		all := clayWords()
		words.Set([]Word{all[1], all[0], all[2]})
	})
	holds(t, "open after a reorder under the press", opened, "tenmoku")
	opened.Set("raku")
	uitest.Rests(t, tt, "an outside pick")
	shows(t, tt, "Pulled glowing from the kiln.")
	lacks(t, tt, "Breaks rust to black.")
	changed(t, n, 2)
	panics(t, `learn: Vocabulary "a" needs a meaning and a tone of 0 or 20–20000 Hz`, func() {
		Vocabulary([]Word{{ID: "a", Term: "a", Meaning: "b", Tone: 10}}, ui.NewSignal(""), VocabularyOptions{})
	})
	panics(t, `learn: Vocabulary item "a" is blank or repeated`, func() {
		Vocabulary([]Word{{ID: "1", Term: "a", Meaning: "b"}, {ID: "2", Term: "a", Meaning: "c"}}, ui.NewSignal(""), VocabularyOptions{})
	})
	refuses(t, tt, `learn: Vocabulary "Vocabulary" needs words and an open row in range`, func() { opened.Set("x") })
}

func TestFillBlankChecks(t *testing.T) {
	text, checked := ui.NewSignal(""), ui.NewSignal(false)
	var n *int
	tt := open(t, func() {
		ui.Column().Style(s.Width(400)).Children(func() {
			n = edits(FillBlank("Bisque firing hardens the pot so", "can go on.", "glaze", text, checked, FillBlankOptions{}))
		})
	}, 420, 400)
	_ = tt.Click("Check")
	tt.Frame()
	if checked.Peek() {
		t.Fatal("checked a blank gap")
	}
	uitest.Click(t, tt, "Missing word")
	tt.Type("wax")
	tt.Frame()
	before := uitest.Baseline()
	uitest.Click(t, tt, "Check")
	uitest.Cues(t, before, sound.Error)
	tt.Frame()
	holds(t, "checked", checked, true)
	shows(t, tt, "The answer is glaze")
	uitest.Click(t, tt, "Missing word")
	tt.Key(0, ui.KeyEnd)
	for range 3 {
		tt.Key(0, ui.KeyBackspace)
	}
	tt.Type(" Glaze ")
	tt.Frame()
	if checked.Peek() {
		t.Error("an edit kept the old verdict")
	}
	before = uitest.Baseline()
	n0 := *n
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	uitest.Cues(t, before, sound.Success)
	holds(t, "checked by Enter", checked, true)
	shows(t, tt, "Correct")
	changed(t, n, n0+1)
	text.Set("wax")
	tt.Frame()
	shows(t, tt, "The answer is glaze")
	checked.Set(false)
	tt.Frame()
	lacks(t, tt, "The answer is glaze")
	changed(t, n, n0+1)
	if err := tt.Focus("Check"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !checked.Peek() || !tt.Focused("Missing word") {
		t.Errorf("checked %v, the gap focused %v", checked.Peek(), tt.Focused("Missing word"))
	}
	bad := `learn: FillBlank "glaze" needs an answer, words around it and a text`
	panics(t, bad, func() { FillBlank("so", "can", "glaze", nil, checked, FillBlankOptions{}) })
	panics(t, bad, func() { FillBlank("", " ", "glaze", text, checked, FillBlankOptions{}) })
}

func TestLooksFollow(t *testing.T) {
	modules := list(Module{"a", "Basics", 1, 4})
	tt := open(t, func() { Progress(modules, ProgressOptions{}) }, 420, 300)
	redraws(t, tt, "a module's bar", plot(t, tt, ui.RoleMeter, "Basics"), func() { modules.Set([]Module{{"a", "Basics", 3, 4}}) })
	redraws(t, tt, "the ring", plot(t, tt, ui.RoleMeter, "Course progress"), func() { modules.Set([]Module{{"a", "Basics", 4, 4}}) })

	k := ui.NewSignal(Teacher{Name: "Priya Nair", Rating: 1})
	tt = open(t, func() { Instructor(k.Get, ui.NewSignal(false), InstructorOptions{}) }, 400, 400)
	redraws(t, tt, "the stars", plot(t, tt, ui.RoleMeter, "Rating"), func() { k.Set(Teacher{Name: "Priya Nair", Rating: 4.5}) })

	lessons := list(clayLessons()...)
	tt = uitest.Open(t, uitest.Padded(func() { LessonPath(lessons, ui.NewSignal(""), LessonPathOptions{}) }), 320, 400)
	tt.SetReduceMotion(true)
	tt.Advance(2 * time.Second)
	a, b := uitest.Find(t, tt, "Pulling walls"), uitest.Find(t, tt, "Glazing, locked")
	gap := ui.Rect{X: b.X + 10, Y: a.Y + a.H + 1, W: a.W + 10, H: b.Y - a.Y - a.H - 2}
	before := string(pixels(tt, gap))
	all := clayLessons()
	all[2].Done = true
	lessons.Set(all)
	tt.Advance(2 * time.Second)
	if before == string(pixels(tt, gap)) {
		t.Error("the path keeps its old color")
	}
}

func TestAnotherSpacing(t *testing.T) {
	var c *ui.Context
	tt := uitest.Open(t, uitest.Padded(func() {
		c = ui.Current()
		ui.Column().Style(s.Width(400)).Children(func() {
			MatchPairs(toolPairs(), toolOrder, list("rib"), MatchPairsOptions{})
			LessonPath(clayLessons(), ui.NewSignal(""), LessonPathOptions{})
			Recall(fixed([4]string{"1m", "6m", "1d", "4d"}), ui.NewSignal(-1), RecallOptions{})
		})
	}), 460, 900)
	tt.Advance(3 * time.Second)
	names := []string{"Rib", "Wedging", "Hard"}
	size := func(name string) (r ui.Rect) { return uitest.Find(t, tt, name) }
	step := func() float32 { return size("Centering").Y - size("Wedging").Y }
	var was []ui.Rect
	for _, n := range names {
		was = append(was, size(n))
	}
	apart := step()
	th := *c.Theme()
	th.Spacing = 6
	c.SetTheme(&th)
	tt.Frame()
	tt.Advance(3 * time.Second)
	if was[0].H != 44 || size("Rib").H != 66 || was[1].H != 48 || size("Wedging").H != 72 || size("Hard").H <= was[2].H {
		t.Errorf("at spacing 4 %v, at 6 %v %v %v", was, size("Rib"), size("Wedging"), size("Hard"))
	}
	if math.Abs(float64(apart-68)) > 0.01 || math.Abs(float64(step()-102)) > 0.01 {
		t.Errorf("stops lie %v apart, then %v", apart, step())
	}
}
