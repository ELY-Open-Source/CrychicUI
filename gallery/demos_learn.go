package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/learn"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var learnEntries = []Entry{
	{ID: 1331, Name: "Flashcard", Category: "learn", Summary: "Card flips to the answer; cue Swipe.", Demo: demoLearnFlashcard},
	{ID: 1332, Name: "Quiz", Category: "learn", Summary: "Question with choices and check; cue Success, Error.", Demo: demoLearnQuiz},
	{ID: 1333, Name: "QuizResult", Category: "learn", Summary: "Score ring and review.", Demo: demoLearnQuizResult},
	{ID: 1334, Name: "LessonPath", Category: "learn", Summary: "Lessons on a winding path.", Demo: demoLearnLessonPath},
	{ID: 1335, Name: "CourseCard", Category: "learn", Summary: "Course with progress.", Demo: demoLearnCourseCard},
	{ID: 1336, Name: "StudyStreak", Category: "learn", Summary: "Week of study days.", Demo: demoLearnStudyStreak},
	{ID: 1337, Name: "Vocabulary", Category: "learn", Summary: "Words with meanings and audio tone; cue Tap.", Demo: demoLearnVocabulary},
	{ID: 1338, Name: "FillBlank", Category: "learn", Summary: "Sentence with an input gap; cue Success, Error.", Demo: demoLearnFillBlank},
	{ID: 1339, Name: "MatchPairs", Category: "learn", Summary: "Match left and right; lines draw; cue Success.", Demo: demoLearnMatchPairs},
	{ID: 1340, Name: "TrueFalse", Category: "learn", Summary: "Two choices with feedback; cue Success, Error.", Demo: demoLearnTrueFalse},
	{ID: 1341, Name: "OrderSteps", Category: "learn", Summary: "Drag steps into order; cue Drop.", Demo: demoLearnOrderSteps},
	{ID: 1342, Name: "HintReveal", Category: "learn", Summary: "Hint hidden until asked; cue Open.", Demo: demoLearnHintReveal},
	{ID: 1343, Name: "Certificate", Category: "learn", Summary: "Certificate card.", Demo: demoLearnCertificate},
	{ID: 1344, Name: "Grade", Category: "learn", Summary: "Letter grade badge.", Demo: demoLearnGrade},
	{ID: 1345, Name: "StudyTimer", Category: "learn", Summary: "Focus timer with sessions; cue Notify.", Demo: demoLearnStudyTimer},
	{ID: 1346, Name: "Notes", Category: "learn", Summary: "Highlights with notes.", Demo: demoLearnNotes},
	{ID: 1347, Name: "Syllabus", Category: "learn", Summary: "Weeks and topics.", Demo: demoLearnSyllabus},
	{ID: 1348, Name: "Instructor", Category: "learn", Summary: "Teacher card.", Demo: demoLearnInstructor},
	{ID: 1349, Name: "Recall", Category: "learn", Summary: "Again, hard, good, easy; cue Select.", Demo: demoLearnRecall},
	{ID: 1350, Name: "Progress", Category: "learn", Summary: "Course progress by module.", Demo: demoLearnProgress},
}

func init() { register(learnEntries...) }

func demoLearnQuestions() []learn.Question {
	return []learn.Question{
		{ID: "body", Text: "Which clay body matures at the lowest temperature?", Answer: "earthenware",
			Choices: []learn.Choice{{ID: "earthenware", Text: "Earthenware"}, {ID: "stoneware", Text: "Stoneware"}, {ID: "porcelain", Text: "Porcelain"}},
			Explain: "Earthenware matures around cone 06, far below stoneware and porcelain."},
		{ID: "wedging", Text: "What does wedging remove from clay?", Answer: "air",
			Choices: []learn.Choice{{ID: "water", Text: "Water"}, {ID: "air", Text: "Air pockets"}, {ID: "grog", Text: "Grog"}}},
		{ID: "firing", Text: "Which firing comes first?", Answer: "bisque",
			Choices: []learn.Choice{{ID: "glaze", Text: "Glaze firing"}, {ID: "bisque", Text: "Bisque firing"}}},
		{ID: "tool", Text: "What tool cuts a pot from the wheel head?", Answer: "wire",
			Choices: []learn.Choice{{ID: "rib", Text: "Rib"}, {ID: "sponge", Text: "Sponge"}, {ID: "wire", Text: "Wire"}}},
		{ID: "cone", Text: "Which cone is hottest?", Answer: "10",
			Choices: []learn.Choice{{ID: "06", Text: "Cone 06"}, {ID: "6", Text: "Cone 6"}, {ID: "10", Text: "Cone 10"}}},
	}
}

func demoLearnFlashcard(log func(string)) {
	flipped := ui.NewSignal(false)
	ui.Column().Style(s.Width(360)).Children(func() {
		learn.Flashcard("What temperature does cone 6 reach?", "About 1,222 °C (2,232 °F)", flipped, learn.FlashcardOptions{}).
			OnChange(func() { log(fmt.Sprintf("answer shown %v", flipped.Peek())) })
	})
}

func demoLearnQuiz(log func(string)) {
	picked, checked := ui.NewSignal(""), ui.NewSignal(false)
	question := demoLearnQuestions()[0]
	ui.Column().Style(s.Width(420)).Children(func() {
		learn.Quiz(func() learn.Question { return question }, picked, checked, learn.QuizOptions{}).OnChange(func() {
			i := slices.IndexFunc(question.Choices, func(c learn.Choice) bool { return c.ID == picked.Peek() })
			log(fmt.Sprintf("choice %d, checked %v", i, checked.Peek()))
		})
	})
}

func demoLearnQuizResult(log func(string)) {
	picks := []string{"earthenware", "air", "glaze", "wire", "6"}
	ui.Column().Style(s.Width(440)).Children(func() {
		learn.QuizResult(demoLearnQuestions(), picks, learn.QuizResultOptions{Title: "Clay basics quiz"})
	})
}

func demoLearnLessonPath(log func(string)) {
	picked := ui.NewSignal("walls")
	lessons := []learn.Lesson{
		{ID: "wedging", Title: "Wedging clay", Icon: "hand", Minutes: 12, Done: true},
		{ID: "centering", Title: "Centering", Icon: "circle-dot", Minutes: 18, Done: true},
		{ID: "opening", Title: "Opening the form", Icon: "circle-dashed", Minutes: 15, Done: true},
		{ID: "walls", Title: "Pulling walls", Icon: "move-vertical", Minutes: 22},
		{ID: "foot", Title: "Trimming the foot", Icon: "scissors", Minutes: 16},
		{ID: "glazing", Title: "Glazing", Icon: "paintbrush", Minutes: 25},
	}
	ui.Column().Style(s.Width(420)).Children(func() {
		learn.LessonPath(lessons, picked, learn.LessonPathOptions{}).OnChange(func() {
			log(fmt.Sprintf("lesson %d", slices.IndexFunc(lessons, func(l learn.Lesson) bool { return l.ID == picked.Peek() })+1))
		})
	})
}

func demoLearnCourseCard(log func(string)) {
	courses := []learn.Course{
		{Title: "Wheel throwing basics", Author: "Priya Nair", Level: "Beginner", Lessons: 12, Done: 5, Minutes: 200, Cover: productShots()[1]},
		{Title: "Glaze chemistry", Author: "Daniel Okafor", Level: "Advanced", Lessons: 8, Done: 8, Minutes: 45, Cover: productShots()[5]},
	}
	ui.Row().Style(s.Width(520), s.Gap(16), s.Align(s.Stretch)).Children(func() {
		for _, k := range courses {
			ui.Column().Style(s.Grow(1), s.Basis(0)).Children(func() {
				learn.CourseCard(func() learn.Course { return k }, learn.CourseCardOptions{})
			})
		}
	})
}

func demoLearnStudyStreak(log func(string)) {
	days := []learn.StudyDay{{ID: "2026-10-19", Label: "Mon", Minutes: 25}, {ID: "2026-10-20", Label: "Tue", Minutes: 40},
		{ID: "2026-10-21", Label: "Wed"}, {ID: "2026-10-22", Label: "Thu", Minutes: 30}, {ID: "2026-10-23", Label: "Fri", Minutes: 22},
		{ID: "2026-10-24", Label: "Sat", Minutes: 12, Today: true}, {ID: "2026-10-25", Label: "Sun"}}
	ui.Column().Style(s.Width(420)).Children(func() { learn.StudyStreak(days, 3, learn.StudyStreakOptions{}) })
}

func demoLearnVocabulary(log func(string)) {
	open, played := ui.NewSignal("kintsugi"), ui.NewSignal(0)
	words := []learn.Word{
		{ID: "kintsugi", Term: "Kintsugi", Reading: "kin-tsu-gi", Meaning: "Mending breaks with gold-dusted lacquer.", Example: "The cracked tea bowl came back from kintsugi with a seam of gold.", Tone: 392},
		{ID: "raku", Term: "Raku", Reading: "ra-ku", Meaning: "Low-fired ware pulled glowing from the kiln.", Example: "We dropped the raku pots into sawdust to smoke the crackle.", Tone: 440},
		{ID: "tenmoku", Term: "Tenmoku", Reading: "ten-mo-ku", Meaning: "An iron glaze that breaks from rust to black.", Example: "Tenmoku pools dark in the throwing rings.", Tone: 494},
		{ID: "wabi-sabi", Term: "Wabi-sabi", Reading: "wa-bi sa-bi", Meaning: "Beauty in the worn and the imperfect.", Tone: 330},
	}
	ui.Column().Style(s.Width(420)).Children(func() {
		learn.Vocabulary(words, open, learn.VocabularyOptions{Title: "Pottery terms", Played: played}).OnChange(func() {
			i := slices.IndexFunc(words, func(w learn.Word) bool { return w.ID == open.Peek() })
			log(fmt.Sprintf("open %d, tones %d", i, played.Peek()))
		})
	})
}

func demoLearnFillBlank(log func(string)) {
	text, checked := ui.NewSignal(""), ui.NewSignal(false)
	ui.Column().Style(s.Width(420)).Children(func() {
		learn.FillBlank("Bisque firing hardens the pot so", "can go on without the clay slumping.", "glaze", text, checked,
			learn.FillBlankOptions{}).OnChange(func() {
			log(fmt.Sprintf("checked %v, %d runes", checked.Peek(), len([]rune(text.Peek()))))
		})
	})
}

func demoLearnMatchPairs(log func(string)) {
	pairs := []learn.Pair{{ID: "rib", Left: "Rib", Right: "Smooths the walls"}, {ID: "wire", Left: "Wire", Right: "Cuts the pot free"},
		{ID: "needle", Left: "Needle tool", Right: "Levels the rim"}, {ID: "sponge", Left: "Sponge", Right: "Lifts extra water"}}
	matched, picks := ui.NewSignalFunc([]string{}, slices.Equal), ui.NewSignal(0)
	ui.Column().Style(s.Width(460)).Children(func() {
		learn.MatchPairs(pairs, []string{"needle", "rib", "sponge", "wire"}, matched,
			learn.MatchPairsOptions{Title: "Match each tool", Picks: picks}).OnChange(func() {
			log(fmt.Sprintf("picks %d, matched %d", picks.Peek(), len(matched.Peek())))
		})
	})
}

func demoLearnTrueFalse(log func(string)) {
	said := ui.NewSignal(learn.Unsaid)
	ui.Column().Style(s.Width(400)).Children(func() {
		learn.TrueFalse("Porcelain is fired hotter than earthenware.", func() bool { return true }, said, learn.TrueFalseOptions{
			Explain: func() string { return "Porcelain matures near cone 10; earthenware near cone 06." },
		}).OnChange(func() { log(fmt.Sprintf("said %d", said.Peek())) })
	})
}

func demoLearnOrderSteps(log func(string)) {
	wedge, center := learn.Step{ID: "wedge", Text: "Wedge the clay"}, learn.Step{ID: "center", Text: "Center it on the wheel"}
	open, pull := learn.Step{ID: "open", Text: "Open the form"}, learn.Step{ID: "pull", Text: "Pull up the walls"}
	trim := learn.Step{ID: "trim", Text: "Trim the foot"}
	correct := []learn.Step{wedge, center, open, pull, trim}
	steps := ui.NewSignalFunc([]learn.Step{open, wedge, pull, center, trim}, slices.Equal)
	ui.Column().Style(s.Width(420)).Children(func() {
		learn.OrderSteps(steps, correct, learn.OrderStepsOptions{}).OnChange(func() {
			n := 0
			for i, step := range steps.Peek() {
				if step == correct[i] {
					n++
				}
			}
			log(fmt.Sprintf("moved, %d in place", n))
		})
	})
}

func demoLearnHintReveal(log func(string)) {
	shown := ui.NewSignal(false)
	ui.Column().Style(s.Width(380)).Children(func() {
		learn.HintReveal("Brace your elbows on your thighs and let the wheel's speed, not your arms, do the centering.", shown,
			learn.HintRevealOptions{}).OnChange(func() { log(fmt.Sprintf("hint shown %v", shown.Peek())) })
	})
}

func demoLearnCertificate(log func(string)) {
	ui.Column().Style(s.Width(440)).Children(func() {
		learn.Certificate(learn.Award{Name: "Maya Chen", Course: "Wheel Throwing Basics", Issuer: "Kiln & Co. Clay School",
			Signer: "Priya Nair", ID: "KC-2026-0418", Date: time.Date(2026, 10, 18, 0, 0, 0, 0, time.UTC)}, learn.CertificateOptions{})
	})
}

func demoLearnGrade(log func(string)) {
	ui.Column().Style(s.Width(340), s.Gap(16)).Children(func() {
		learn.Grade(94.5, learn.GradeOptions{Label: "Glaze chemistry quiz"})
		learn.Grade(81, learn.GradeOptions{Label: "Throwing practical"})
		learn.Grade(67, learn.GradeOptions{Label: "Kiln log"})
	})
}

func demoLearnStudyTimer(log func(string)) {
	sessions := ui.NewSignal(1)
	ui.Column().Style(s.Width(360)).Children(func() {
		learn.StudyTimer(sessions, learn.StudyTimerOptions{
			OnRun:  func() { log("timer toggled") },
			OnSkip: func() { log("phase skipped") },
		}).OnChange(func() { log(fmt.Sprintf("sessions %d", sessions.Peek())) })
	})
}

func demoLearnNotes(log func(string)) {
	items := []learn.Highlight{
		{ID: "space", Quote: "A pot is made as much by the space inside as by the clay around it.", Note: "Use this for the opening-the-form lesson.",
			Where: "The Craft of Clay · p. 42", Tint: 0},
		{ID: "patience", Quote: "Centering is not force; it is patience applied evenly.", Note: "Priya says the same thing every class.",
			Where: "The Craft of Clay · p. 57", Tint: 2},
		{ID: "leather", Quote: "Trim when the clay is leather-hard: firm enough to hold, soft enough to carve.", Where: "Studio handbook · p. 9", Tint: 1},
	}
	ui.Column().Style(s.Width(440)).Children(func() { learn.Notes(items, learn.NotesOptions{}) })
}

func demoLearnSyllabus(log func(string)) {
	open := ui.NewSignal("cylinders")
	weeks := []learn.Week{
		{ID: "clay", Title: "Clay and wedging", Topics: []string{"Clay bodies", "Ram's head wedging", "Studio safety"}, Done: true},
		{ID: "centering", Title: "Centering", Topics: []string{"Wheel speed", "Coning up and down"}, Done: true},
		{ID: "cylinders", Title: "Cylinders", Topics: []string{"Opening", "Pulling walls", "Compressing the rim"}},
		{ID: "bowls", Title: "Bowls", Topics: []string{"Wide openings", "Shaping curves"}},
		{ID: "trimming", Title: "Trimming and glazing", Topics: []string{"Leather-hard timing", "Trimming a foot", "Dipping glaze"}},
	}
	ui.Column().Style(s.Width(440)).Children(func() {
		learn.Syllabus(weeks, open, learn.SyllabusOptions{}).OnChange(func() {
			log(fmt.Sprintf("open week %d", slices.IndexFunc(weeks, func(w learn.Week) bool { return w.ID == open.Peek() })+1))
		})
	})
}

func demoLearnInstructor(log func(string)) {
	followed := ui.NewSignal(false)
	priya := learn.Teacher{Name: "Priya Nair", Role: "Ceramicist · Kiln & Co. Clay School", Rating: 4.9, Students: 12480, Courses: 6,
		Bio: "Priya has thrown on the wheel for 18 years and teaches beginners to trust slow, even pressure."}
	ui.Column().Style(s.Width(380)).Children(func() {
		learn.Instructor(func() learn.Teacher { return priya }, followed, learn.InstructorOptions{}).
			OnChange(func() { log(fmt.Sprintf("following %v", followed.Peek())) })
	})
}

func demoLearnRecall(log func(string)) {
	grade := ui.NewSignal(-1)
	ui.Column().Style(s.Width(420)).Children(func() {
		learn.Recall(func() [4]string { return [4]string{"<1m", "6m", "1d", "4d"} }, grade, learn.RecallOptions{}).
			OnChange(func() { log(fmt.Sprintf("grade %d", grade.Peek())) })
	})
}

func demoLearnProgress(log func(string)) {
	modules := []learn.Module{{ID: "basics", Title: "Clay basics", Done: 4, Total: 4}, {ID: "centering", Title: "Centering", Done: 3, Total: 3},
		{ID: "forms", Title: "Cylinders and bowls", Done: 2, Total: 5}, {ID: "trimming", Title: "Trimming", Total: 3}, {ID: "glazing", Title: "Glazing", Total: 4}}
	ui.Column().Style(s.Width(420)).Children(func() { learn.Progress(modules, learn.ProgressOptions{Title: "Wheel throwing basics"}) })
}
