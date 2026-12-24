package learn

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func toolPairs() []Pair {
	return []Pair{{ID: "rib", Left: "Rib", Right: "Smooths walls"}, {ID: "wire", Left: "Wire", Right: "Cuts it free"},
		{ID: "sponge", Left: "Sponge", Right: "Lifts water"}}
}

var toolOrder = []string{"sponge", "rib", "wire"}

func TestMatchPairsLinks(t *testing.T) {
	matched := list[string]()
	var n *int
	tt := open(t, func() { n = edits(MatchPairs(toolPairs(), toolOrder, matched, MatchPairsOptions{})) }, 460, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Rib")
	uitest.Click(t, tt, "Cuts it free")
	uitest.Cues(t, before, sound.Tap, sound.Error)
	if len(matched.Peek()) != 0 || *n != 0 {
		t.Fatalf("a wrong pair matched: %v, %d changes", matched.Peek(), *n)
	}
	before = uitest.Baseline()
	uitest.Click(t, tt, "Smooths walls")
	uitest.Click(t, tt, "Rib")
	uitest.Cues(t, before, sound.Tap, sound.Success)
	uitest.Rests(t, tt, "a match")
	if !slices.Equal(matched.Peek(), []string{"rib"}) {
		t.Errorf("right side first: %v", matched.Peek())
	}
	changed(t, n, 1)
	shows(t, tt, "1 of 3 matched")
	for _, name := range []string{"Wire", "Cuts it free", "Sponge", "Lifts water"} {
		uitest.Click(t, tt, name)
	}
	uitest.Rests(t, tt, "all matches")
	shows(t, tt, "All matched")
	changed(t, n, 3)
	matched.Set([]string{"wire"})
	uitest.Rests(t, tt, "an outside change")
	shows(t, tt, "1 of 3 matched")
	changed(t, n, 3)
	panics(t, `learn: MatchPairs "Match the pairs" order [sponge sponge rib] is not a permutation`, func() {
		MatchPairs(toolPairs(), []string{"sponge", "sponge", "rib"}, list[string](), MatchPairsOptions{})
	})
	bad := `learn: MatchPairs "Match the pairs" needs 2 to 8 pairs, an order and a matched flag each`
	panics(t, bad, func() { MatchPairs(toolPairs(), toolOrder, nil, MatchPairsOptions{}) })
	panics(t, bad, func() { MatchPairs(toolPairs(), toolOrder, list("clay"), MatchPairsOptions{}) })
	panics(t, bad, func() { MatchPairs(toolPairs(), toolOrder, list[string](), MatchPairsOptions{Picks: ui.NewSignal(-1)}) })
}

func TestMatchPairsMissFades(t *testing.T) {
	missShows := func(tt *ui.Tester) []byte { return pixels(tt, uitest.Find(t, tt, "Rib")) }
	tt := open(t, func() { MatchPairs(toolPairs(), toolOrder, list[string](), MatchPairsOptions{}) }, 460, 400)
	rest := missShows(tt)
	uitest.Click(t, tt, "Rib")
	uitest.Click(t, tt, "Cuts it free")
	tt.Advance(300 * time.Millisecond)
	if slices.Equal(rest, missShows(tt)) || tt.Timers() != 1 {
		t.Errorf("a miss leaves no mark, %d timers", tt.Timers())
	}
	uitest.Rests(t, tt, "a miss")
	if !slices.Equal(rest, missShows(tt)) || tt.Timers() != 0 {
		t.Errorf("a miss stays marked, %d timers", tt.Timers())
	}
}

func TestMatchPairsHeldPick(t *testing.T) {
	pairs, matched, picks := list(toolPairs()...), list[string](), ui.NewSignal(0)
	var n *int
	tt := open(t, func() { n = edits(MatchPairs(pairs, toolOrder, matched, MatchPairsOptions{Picks: picks})) }, 460, 400)
	uitest.Click(t, tt, "Rib")
	changed(t, n, 1)
	was := pairs.Peek()
	pairs.Set([]Pair{was[1], was[0], was[2]})
	tt.Frame()
	before := uitest.Baseline()
	uitest.Click(t, tt, "Smooths walls")
	uitest.Cues(t, before, sound.Success)
	if !slices.Equal(matched.Peek(), []string{"rib"}) || picks.Peek() != 2 {
		t.Errorf("a reorder lost the held pick: matched %v picks %d", matched.Peek(), picks.Peek())
	}
	changed(t, n, 2)
}

func TestMatchPairsLineDrawsAfterReorder(t *testing.T) {
	pairs := list(toolPairs()...)
	tt := open(t, func() { MatchPairs(pairs, toolOrder, list[string](), MatchPairsOptions{}) }, 460, 400)
	uitest.Click(t, tt, "Rib")
	uitest.Click(t, tt, "Smooths walls")
	uitest.Rests(t, tt, "the first line")
	was := pairs.Peek()
	pairs.Set([]Pair{was[1], was[0], was[2]})
	tt.Frame()
	uitest.Rests(t, tt, "a reorder")
	l, r := uitest.Find(t, tt, "Wire"), uitest.Find(t, tt, "Cuts it free")
	// green counts the link pixels between the two columns.
	green := func() int {
		img, n := tt.Image(), 0
		for y := int(l.Y - 60); y < int(l.Y+120); y++ {
			for x := int(l.X+l.W) + 2; x < int(r.X)-2; x++ {
				if p := img.RGBAAt(x, y); int(p.G)-int(p.R) > 40 {
					n++
				}
			}
		}
		return n
	}
	one := green()
	uitest.Click(t, tt, "Wire")
	uitest.Click(t, tt, "Cuts it free")
	tt.Advance(60 * time.Millisecond)
	early := green()
	uitest.Rests(t, tt, "the second line")
	if full := green(); one == 0 || full <= one || early-one >= (full-one)*3/4 {
		t.Errorf("one line %d; the new line was %d of %d pixels drawn at 60 ms", one, early-one, full-one)
	}
}

func TestReportsAndIdentity(t *testing.T) {
	text, checked := ui.NewSignal(""), ui.NewSignal(false)
	var n *int
	tt := open(t, func() {
		n = edits(FillBlank("Bisque hardens the pot so", "can go on.", "glaze", text, checked, FillBlankOptions{}))
	}, 420, 300)
	uitest.Click(t, tt, "Missing word")
	tt.Type("g")
	tt.Frame()
	tt.Type("l")
	tt.Frame()
	changed(t, n, 2)

	q := ui.NewSignalFunc(clayQuestion(), nil)
	picked := ui.NewSignal("")
	tt = open(t, func() { Quiz(q.Get, picked, ui.NewSignal(false), QuizOptions{}) }, 420, 500)
	swapUnderPress(t, tt, "Stoneware", func() {
		v := clayQuestion()
		v.Choices[0], v.Choices[1] = v.Choices[1], v.Choices[0]
		q.Set(v)
	})
	if picked.Peek() != "" {
		t.Errorf("a held click picked %q, which slid under it", picked.Peek())
	}

	followed, k := ui.NewSignal(false), ui.NewSignal(Teacher{Name: "Priya Nair", Rating: 4.9})
	tt = open(t, func() { Instructor(k.Get, followed, InstructorOptions{}) }, 400, 500)
	uitest.Click(t, tt, "Follow")
	holds(t, "followed", followed, true)
	k.Set(Teacher{Name: "Priya Nair", Rating: 4.9, Bio: "Priya teaches beginners."})
	tt.Frame()
	shows(t, tt, "Priya teaches beginners.")
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if followed.Peek() {
		t.Error("Follow lost focus when the bio appeared")
	}
}

func TestTrueFalseOnce(t *testing.T) {
	said := ui.NewSignal(Unsaid)
	var n *int
	tt := open(t, func() {
		n = edits(TrueFalse("Porcelain fires hotter than earthenware.", fixed(true), said, TrueFalseOptions{Explain: fixed("Cone 10 against cone 06.")}))
	}, 420, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "False")
	_ = tt.Click("True")
	tt.Frame()
	uitest.Cues(t, before, sound.Error)
	holds(t, "said", said, SaidFalse)
	shows(t, tt, "Not quite", "Cone 10 against cone 06.")
	changed(t, n, 1)
	said.Set(Unsaid)
	tt.Frame()
	lacks(t, tt, "Not quite")
	said.Set(SaidTrue)
	tt.Frame()
	shows(t, tt, "Correct")
	changed(t, n, 1)
	bad := `learn: TrueFalse "x" needs a statement and an answer state`
	panics(t, bad, func() { TrueFalse("x", fixed(true), ui.NewSignal(Said(7)), TrueFalseOptions{}) })
	panics(t, bad, func() { TrueFalse("x", nil, said, TrueFalseOptions{}) })
	panics(t, bad, func() { TrueFalse("x", fixed(true), nil, TrueFalseOptions{}) })
	said.Set(Unsaid)
	tt.Frame()
	before = uitest.Baseline()
	uitest.Click(t, tt, "True")
	uitest.Cues(t, before, sound.Success)
}

func clayStep(names ...string) (all []Step) {
	for _, n := range names {
		all = append(all, Step{ID: "step " + n, Text: n})
	}
	return all
}

func TestOrderStepsDrop(t *testing.T) {
	correct := clayStep("Wedge", "Center", "Open", "Pull")
	steps := list(clayStep("Center", "Wedge", "Open", "Pull")...)
	var n *int
	tt := open(t, func() { n = edits(OrderSteps(steps, correct, OrderStepsOptions{})) }, 420, 500)
	shows(t, tt, "2 of 4 in place")
	before := uitest.Baseline()
	tt.Drag(uitest.Find(t, tt, "Wedge").Center(), uitest.Find(t, tt, "Center").Center())
	tt.Frame()
	uitest.Cues(t, before, sound.Drop)
	uitest.Rests(t, tt, "a drop")
	if !slices.Equal(steps.Peek(), correct) {
		t.Errorf("steps %v", steps.Peek())
	}
	changed(t, n, 1)
	shows(t, tt, "In order")
	steps.Set(clayStep("Pull", "Wedge", "Center", "Open"))
	uitest.Rests(t, tt, "an outside order")
	shows(t, tt, "0 of 4 in place")
	changed(t, n, 1)
	panics(t, `learn: OrderSteps "Put the steps in order" steps are not the answer's steps`, func() {
		OrderSteps(list(clayStep("Wedge", "Glaze", "Open", "Pull")...), correct, OrderStepsOptions{})
	})
	bad := `learn: OrderSteps "Put the steps in order" needs at least 2 steps, as many as the answer`
	panics(t, bad, func() { OrderSteps(nil, correct, OrderStepsOptions{}) })
	refuses(t, tt, bad, func() { steps.Set(correct[:3]) })
}

func TestOrderStepsKeepsToItsOwnList(t *testing.T) {
	correct := clayStep("Wedge", "Center")
	a, b := list(clayStep("Center", "Wedge")...), list(clayStep("Center", "Wedge")...)
	tt := open(t, func() {
		OrderSteps(a, correct, OrderStepsOptions{Title: "First"})
		OrderSteps(b, correct, OrderStepsOptions{Title: "Second"})
	}, 420, 500)
	from := uitest.Find(t, tt, "Wedge").Center()
	drop := uitest.Find(t, tt, "Second")
	tt.Drag(from, ui.Point{X: from.X, Y: drop.Y + 70})
	tt.Frame()
	if a.Peek()[0].Text != "Center" || b.Peek()[0].Text != "Center" {
		t.Errorf("a step moved between lists: %v %v", a.Peek(), b.Peek())
	}
}

func TestHintRevealOpens(t *testing.T) {
	shown := ui.NewSignal(false)
	var n *int
	tt := open(t, func() { n = edits(HintReveal("Brace your elbows.", shown, HintRevealOptions{})) }, 400, 400)
	lacks(t, tt, "Brace your elbows.")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Show hint")
	uitest.Cues(t, before, sound.Open)
	holds(t, "shown", shown, true)
	tt.Frame()
	shows(t, tt, "Brace your elbows.")
	changed(t, n, 1)
	shown.Set(false)
	tt.Frame()
	shows(t, tt, "Show hint")
	lacks(t, tt, "Brace your elbows.")
	changed(t, n, 1)
	panics(t, `learn: HintReveal " " needs a hint and a state`, func() { HintReveal(" ", shown, HintRevealOptions{}) })
	panics(t, `learn: HintReveal "Look" needs a hint and a state`, func() { HintReveal("Look", nil, HintRevealOptions{}) })
}

func TestCertificateDate(t *testing.T) {
	a := Award{Name: "Maya Chen", Course: "Wheel Throwing", Issuer: "Clay School", Date: time.Date(2026, 10, 18, 0, 0, 0, 0, time.UTC)}
	tt := open(t, func() { Certificate(a, CertificateOptions{}) }, 460, 600)
	shows(t, tt, "October 18, 2026", "Maya Chen")
	panics(t, `learn: Certificate "b" needs a name, course, issuer and date`, func() {
		Certificate(Award{Name: "a", Course: "b", Issuer: "c"}, CertificateOptions{})
	})
}

func TestGradeBands(t *testing.T) {
	score := ui.NewSignal(0.0)
	followed := open(t, func() { Grade(score, GradeOptions{}) }, 300, 200)
	ran := 0
	for _, c := range []struct {
		score         float64
		letter, shown string
	}{{89.99, "B", "89.9%"}, {90, "A", "90%"}, {59.5, "F", "59.5%"}, {100, "A", "100%"}} {
		ran++
		shows(t, open(t, func() { Grade(c.score, GradeOptions{}) }, 300, 200), c.letter, c.shown)
		score.Set(c.score)
		uitest.Rests(t, followed, "a new score")
		shows(t, followed, c.letter, c.shown)
	}
	if ran == 0 {
		t.Error("ran no case")
	}
	panics(t, `learn: Grade "" needs a score of 0 to 100, got NaN`, func() { Grade(math.NaN(), GradeOptions{}) })
	panics(t, `learn: Grade "Quiz" needs a score of 0 to 100, got 100.5`, func() { Grade(100.5, GradeOptions{Label: "Quiz"}) })
	refuses(t, followed, `learn: Grade "" needs a score of 0 to 100, got -1`, func() { score.Set(-1) })
}

func TestStudyTimerSessions(t *testing.T) {
	sessions, runs, skips := ui.NewSignal(0), 0, 0
	var n *int
	o := StudyTimerOptions{Focus: time.Minute, Rest: 30 * time.Second, OnRun: func() { runs++ }, OnSkip: func() { skips++ }}
	tt := open(t, func() { n = edits(StudyTimer(sessions, o)) }, 400, 500)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Start")
	tt.Advance(61 * time.Second)
	uitest.Cues(t, before, sound.Tap, sound.Notify)
	holds(t, "sessions", sessions, 1)
	changed(t, n, 1)
	shows(t, tt, "Break")
	if runs != 1 {
		t.Errorf("%d runs after a focus", runs)
	}
	tt.Advance(31 * time.Second)
	shows(t, tt, "Focus", "1:00", "Start")
	uitest.Click(t, tt, "Start")
	tt.Advance(20 * time.Second)
	uitest.Click(t, tt, "Pause")
	tt.Advance(time.Minute)
	shows(t, tt, "0:40")
	if tt.Timers() != 0 {
		t.Errorf("%d timers while paused", tt.Timers())
	}
	before = uitest.Baseline()
	uitest.Click(t, tt, "Skip")
	uitest.Cues(t, before, sound.Tick)
	holds(t, "sessions after a skip", sessions, 1)
	tt.Frame()
	shows(t, tt, "Break", "1 of 4 sessions")
	if skips != 1 {
		t.Errorf("%d skips", skips)
	}
	sessions.Set(3)
	tt.Frame()
	shows(t, tt, "3 of 4 sessions")
	changed(t, n, 1)
	bad := "learn: StudyTimer needs sessions of at least 0, phases of 1 s to 24 h and a goal of 1 to 12"
	panics(t, bad, func() { StudyTimer(ui.NewSignal(0), StudyTimerOptions{Focus: 25 * time.Hour}) })
	panics(t, bad, func() { StudyTimer(nil, StudyTimerOptions{}) })
	refuses(t, tt, bad, func() { sessions.Set(-1) })
}

func TestStudyTimerStopsWithItsView(t *testing.T) {
	shown := ui.NewSignal(true)
	tt := open(t, func() { ui.Show(shown, func() { StudyTimer(ui.NewSignal(0), StudyTimerOptions{}) }) }, 400, 500)
	uitest.Click(t, tt, "Start")
	tt.Advance(1500 * time.Millisecond)
	shows(t, tt, "24:59")
	shown.Set(false)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Errorf("%d timers outlive the timer", tt.Timers())
	}
}

func TestNotesCounts(t *testing.T) {
	notes := list[Highlight]()
	tt := open(t, func() { Notes(notes, NotesOptions{}) }, 420, 300)
	shows(t, tt, "No highlights yet")
	notes.Set([]Highlight{{ID: "a", Quote: "Patience applied evenly."}})
	uitest.Rests(t, tt, "a first highlight")
	shows(t, tt, "1 highlight", "Patience applied evenly.")
	lacks(t, tt, "No highlights yet")
	panics(t, `learn: Notes "Highlights" highlight 0 needs a quote and a tint of 0 to 3`, func() {
		Notes([]Highlight{{Quote: "a", Tint: 4}}, NotesOptions{})
	})
	panics(t, `learn: Notes "Highlights" duplicate key x (keys must be unique)`, func() {
		Notes([]Highlight{{ID: "x", Quote: "a"}, {ID: "x", Quote: "b"}}, NotesOptions{})
	})
}

func TestSyllabusFolds(t *testing.T) {
	weeks := []Week{{ID: "1", Title: "Wedging", Topics: []string{"Clay bodies"}, Done: true},
		{ID: "2", Title: "Centering", Topics: []string{"Speed", "Coning"}}, {ID: "3", Title: "Cylinders", Topics: []string{"Opening"}}}
	opened := ui.NewSignal("")
	var n *int
	tt := open(t, func() { n = edits(Syllabus(weeks, opened, SyllabusOptions{})) }, 420, 500)
	shows(t, tt, "This week", "1 topic", "2 topics")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Centering")
	uitest.Rests(t, tt, "an open week")
	uitest.Click(t, tt, "Centering")
	uitest.Cues(t, before, sound.Open, sound.Close)
	holds(t, "open", opened, "")
	changed(t, n, 2)
	uitest.Rests(t, tt, "a closed week")
	uitest.Click(t, tt, "Centering")
	uitest.Rests(t, tt, "an open week again")
	shows(t, tt, "Coning")
	opened.Set("3")
	uitest.Rests(t, tt, "an outside pick")
	shows(t, tt, "Opening")
	lacks(t, tt, "Coning")
	changed(t, n, 3)
	panics(t, `learn: Syllabus week "b" is done after an open one`, func() {
		Syllabus([]Week{{ID: "a", Title: "a", Topics: []string{"x"}}, {ID: "b", Title: "b", Topics: []string{"y"}, Done: true}},
			ui.NewSignal(""), SyllabusOptions{})
	})
	refuses(t, tt, `learn: Syllabus "Syllabus" needs weeks and an open week in range`, func() { opened.Set("9") })
}

func TestInstructorFollows(t *testing.T) {
	followed := ui.NewSignal(false)
	k := Teacher{Name: "Priya Nair", Role: "Ceramicist", Rating: 4.9, Students: 12480, Courses: 6}
	var n *int
	tt := open(t, func() { n = edits(Instructor(fixed(k), followed, InstructorOptions{})) }, 400, 500)
	shows(t, tt, "12,480", "4.9")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Follow")
	uitest.Cues(t, before, sound.Toggle)
	tt.Frame()
	holds(t, "followed", followed, true)
	shows(t, tt, "Following")
	changed(t, n, 1)
	followed.Set(false)
	tt.Frame()
	shows(t, tt, "Follow")
	changed(t, n, 1)
	panics(t, `learn: Instructor "a" needs a rating of 0 to 5, counts of at least 0 and a state`, func() {
		Instructor(fixed(Teacher{Name: "a", Rating: 5.1}), ui.NewSignal(false), InstructorOptions{})
	})
}

func TestRecallGrades(t *testing.T) {
	grade := ui.NewSignal(-1)
	var n *int
	tt := open(t, func() { n = edits(Recall(fixed([4]string{"<1m", "6m", "1d", "4d"}), grade, RecallOptions{})) }, 420, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Good")
	uitest.Click(t, tt, "Good")
	uitest.Cues(t, before, sound.Select)
	holds(t, "grade", grade, 2)
	changed(t, n, 1)
	grade.Set(0)
	tt.Frame()
	if !tt.Checked("Again") || tt.Checked("Good") {
		t.Error("an outside grade does not show")
	}
	changed(t, n, 1)
	panics(t, `learn: Recall needs a next-review time for each grade, got ["a" "" "c" "d"]`, func() {
		Recall(fixed([4]string{"a", "", "c", "d"}), ui.NewSignal(-1), RecallOptions{})
	})
	panics(t, "learn: Recall needs a grade of -1 to 3", func() { Recall(fixed([4]string{"a", "b", "c", "d"}), nil, RecallOptions{}) })
	refuses(t, tt, "learn: Recall needs a grade of -1 to 3", func() { grade.Set(4) })
}

func TestProgressTotals(t *testing.T) {
	modules := list(Module{"b", "Basics", 4, 4}, Module{"f", "Forms", 2, 5}, Module{"g", "Glazing", 0, 4})
	tt := open(t, func() { Progress(modules, ProgressOptions{}) }, 420, 400)
	shows(t, tt, "46%", "6 of 13 lessons done", "2 of 5")
	modules.Set([]Module{{"b", "Basics", 4, 4}, {"f", "Forms", 5, 5}, {"g", "Glazing", 0, 4}})
	uitest.Settles(t, tt, "a module done")
	shows(t, tt, "69%", "9 of 13 lessons done", "5 of 5")
	panics(t, `learn: Progress module "b" needs 0 <= done <= total and a total that fits`, func() {
		Progress([]Module{{ID: "a", Title: "a", Total: math.MaxInt}, {ID: "b", Title: "b", Total: 1}}, ProgressOptions{})
	})
}
