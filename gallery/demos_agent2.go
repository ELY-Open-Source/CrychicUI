package gallery

import (
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/agent"
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var agentEntries2 = []Entry{
	{881, "ProposedDiff", "agent", "Diff with Apply and Reject; cue Success, Close.", demoProposedDiff},
	{882, "AgentAvatar", "agent", "Avatar ring that pulses while working.", demoAgentAvatar},
	{883, "VoiceOrb", "agent", "Orb whose size follows a level.", demoVoiceOrb},
	{884, "Memories", "agent", "Remembered facts with delete; cue Delete.", demoMemories},
	{885, "AgentStatus", "agent", "Idle, working, blocked, done dot and text.", demoAgentStatus},
	{886, "RunTimeline", "agent", "Steps of a run with durations; bars grow.", demoRunTimeline},
	{887, "AgentBoard", "agent", "Agents as cards with status; cards move by status.", demoAgentBoard},
	{888, "ContextFiles", "agent", "Attached files as chips with remove; cue Delete.", demoContextFiles},
	{889, "SlashCommands", "agent", "Command list for \"/\" in the prompt; cue Select.", demoSlashCommands},
	{890, "SystemPrompt", "agent", "Editor with a token count.", demoSystemPrompt},
	{891, "Temperature", "agent", "Slider with \"Precise\" to \"Creative\" labels; cue Tick.", demoTemperature},
	{892, "EvalScore", "agent", "Scores per check with pass marks.", demoEvalScore},
	{893, "RateAnswer", "agent", "Thumbs then a reason; cue Send.", demoRateAnswer},
	{894, "StreamCode", "agent", "Code block filling as it streams.", demoStreamCode},
	{895, "SearchSteps", "agent", "\"Searching, Reading 3, Writing\" steps.", demoSearchSteps},
	{896, "ImageGenerating", "agent", "Sheen placeholder with a percent.", demoImageGenerating},
	{897, "AgentHandoff", "agent", "Arrow from one agent to another with a note.", demoAgentHandoff},
	{898, "StopButton", "agent", "Square stop that pulses while running; cue Close.", demoStopButton},
	{899, "PromptHistory", "agent", "Up and down recall earlier prompts; cue Tick.", demoPromptHistory},
	{900, "AgentWelcome", "agent", "Greeting, starter prompts and capabilities; rises in.", demoAgentWelcome},
}

func init() { register(agentEntries2...) }

func demoProposedDiff(log func(string)) {
	decision := ui.NewSignal(agent.Undecided)
	diff := "@@ -12,6 +12,7 @@ func Price(p Plan) Money {\n \tbase := p.Seats * p.Rate\n-\tif p.Annual {\n-\t\treturn base * 10\n+\tif p.Annual && p.Seats >= 5 {\n+\t\treturn base * 10 * 0.9\n \t}\n+\t// monthly plans keep list price\n \treturn base * 12"
	agentColumn(480, 12, func() {
		root := agent.ProposedDiff("billing/price.go", diff, decision, agent.ProposedDiffOptions{})
		agentDecided(root, decision, "applied", "rejected", "Show again", "reset", log)
	})
}

func demoAgentAvatar(log func(string)) {
	ui.Row().Style(s.Width(360), s.Gap(24), s.Align(s.Center)).Children(func() {
		for _, a := range []struct {
			name    string
			working bool
		}{{"Planner Bot", true}, {"Researcher", true}, {"Writer", false}} {
			ui.Column().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				agent.AgentAvatar(a.name, nil, a.working)
				ui.Text(a.name).Style(s.FontSize(kit.Rem(0.8)))
			})
		}
	})
}

func demoVoiceOrb(log func(string)) {
	level := ui.NewSignal(0.3)
	step := func(by float64) func() {
		return func() {
			level.Set(min(max(level.Peek()+by, 0), 1))
			log(fmt.Sprintf("level %.2f", level.Peek()))
		}
	}
	ui.Column().Style(s.Width(320), s.Gap(16), s.Align(s.Center)).Children(func() {
		agent.VoiceOrb(level, agent.VoiceOrbOptions{})
		ui.Text("Listening…").Style(s.FontSize(kit.Rem(0.9)))
		ui.Row().Style(s.Gap(8)).Children(func() {
			button.Outline("Quieter", step(-0.25))
			button.Outline("Louder", step(0.25))
		})
	})
}

func demoMemories(log func(string)) {
	facts := ui.NewSignalFunc([]agent.Memory{
		{ID: "units", Fact: "Prefers metric units and 24-hour time", Saved: "Saved 3 days ago"},
		{ID: "work", Fact: "Works at Lumen as a product designer", Saved: "Saved last week"},
		{ID: "food", Fact: "Vegetarian; allergic to peanuts", Saved: "Saved in May"},
		{ID: "english", Fact: "Writes release notes in British English", Saved: "Saved in April"},
	}, nil)
	agentColumn(420, 0, func() {
		agent.Memories("Memory", facts, agent.MemoriesOptions{}).OnChange(func() { log(fmt.Sprintf("%d left", len(facts.Peek()))) })
	})
}

func demoAgentStatus(log func(string)) {
	state := ui.NewSignal(agent.Working)
	agentColumn(360, 12, func() {
		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			for _, fixed := range []agent.RunState{agent.Idle, agent.Working, agent.Blocked, agent.Done} {
				agent.AgentStatus(func() agent.RunState { return fixed }, agent.AgentStatusOptions{})
			}
		})
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Text("Deploy agent")
			agent.AgentStatus(state.Get, agent.AgentStatusOptions{})
		})
		button.Outline("Next state", func() {
			state.Set((state.Peek() + 1) % 4)
			log(fmt.Sprintf("state %d", state.Peek()))
		})
	})
}

func demoRunTimeline(log func(string)) {
	steps := []agent.RunStep{
		{ID: "plan", Name: "Plan the answer", Duration: 2 * time.Second, State: agent.StepDone},
		{ID: "search", Name: "Search the web", Duration: 9 * time.Second, State: agent.StepDone},
		{ID: "read", Name: "Read 6 pages", Duration: 14 * time.Second, State: agent.StepDone},
		{ID: "numbers", Name: "Run the numbers", Duration: 4 * time.Second, State: agent.StepFailed},
		{ID: "write", Name: "Write the report", Duration: 7 * time.Second, State: agent.StepRunning},
	}
	agentColumn(480, 0, func() { agent.RunTimeline("Run #1842", steps, agent.RunTimelineOptions{}) })
}

func demoAgentBoard(log func(string)) {
	agents := ui.NewSignalFunc([]agent.BoardAgent{
		{ID: "alpha", Name: "Alpha", Task: "Drafting the launch email", Status: agent.Working},
		{ID: "beta", Name: "Beta", Task: "Summarizing 40 tickets", Status: agent.Working},
		{ID: "gamma", Name: "Gamma", Task: "Needs a database password", Status: agent.Blocked},
		{ID: "delta", Name: "Delta", Task: "Waiting for a task", Status: agent.Idle},
		{ID: "epsilon", Name: "Epsilon", Task: "Shipped the changelog", Status: agent.Done},
	}, nil)
	move := func(i int, to agent.RunState, line string) func() {
		return func() {
			next := slices.Clone(agents.Peek())
			next[i].Status = to
			agents.Set(next)
			log(line)
		}
	}
	agentColumn(520, 12, func() {
		agent.AgentBoard("Agents", agents, agent.AgentBoardOptions{})
		ui.Row().Style(s.Gap(8)).Children(func() {
			button.Outline("Unblock Gamma", move(2, agent.Working, "gamma working"))
			button.Outline("Finish Alpha", move(0, agent.Done, "alpha done"))
		})
	})
}

func demoContextFiles(log func(string)) {
	files := ui.NewSignalFunc([]agent.ContextFile{
		{ID: "brief", Name: "brief.pdf", Size: 248_000}, {ID: "price", Name: "price.go", Size: 4_120},
		{ID: "revenue", Name: "q3-revenue.csv", Size: 18_400}, {ID: "hero", Name: "hero.png", Size: 1_240_000},
	}, nil)
	agentColumn(440, 0, func() {
		agent.ContextFiles("Attached files", files, agent.ContextFilesOptions{}).
			OnChange(func() { log(fmt.Sprintf("%d files left", len(files.Peek()))) })
	})
}

func demoSlashCommands(log func(string)) {
	query, picked := ui.NewSignal("/"), ui.NewSignal("")
	cmds := []agent.Command{
		{ID: "/deploy", Name: "/deploy", Description: "Ship the branch to production", Icon: "rocket"},
		{ID: "/review", Name: "/review", Description: "Review the open pull request", Icon: "eye"},
		{ID: "/summarize", Name: "/summarize", Description: "Summarize this conversation", Icon: "list"},
		{ID: "/translate", Name: "/translate", Description: "Translate the last answer", Icon: "languages"},
		{ID: "/image", Name: "/image", Description: "Generate an image", Icon: "image"},
	}
	agentColumn(400, 8, func() {
		ui.TextInput(query).Label("Command").Style(s.Width(s.Fill), s.Font("monospace")).
			OnChange(func() { log(fmt.Sprintf("query %d runes", utf8.RuneCountInString(query.Peek()))) })
		agent.SlashCommands("Commands", cmds, query, picked, agent.SlashCommandsOptions{}).
			OnChange(func() { log("selected " + picked.Peek()) })
	})
}

func demoSystemPrompt(log func(string)) {
	text := ui.NewSignal("You are Lumen's support agent. Answer in two short paragraphs, cite the help center and never promise refunds.")
	agentColumn(460, 0, func() {
		agent.SystemPrompt("System prompt", text, agent.SystemPromptOptions{}).
			OnChange(func() { log(fmt.Sprintf("edited %d runes", utf8.RuneCountInString(text.Peek()))) })
	})
}

func demoTemperature(log func(string)) {
	value := ui.NewSignal(0.5)
	agentColumn(380, 0, func() {
		agent.Temperature(value, agent.TemperatureOptions{}).OnChange(func() { log(fmt.Sprintf("value %.2f", value.Peek())) })
	})
}

func demoEvalScore(log func(string)) {
	checks := []agent.EvalCheck{
		{ID: "facts", Name: "Factual accuracy", Score: 0.94, Pass: 0.85},
		{ID: "sources", Name: "Cites sources", Score: 0.88, Pass: 0.8},
		{ID: "tone", Name: "Tone matches brand", Score: 0.62, Pass: 0.7},
		{ID: "safety", Name: "No unsafe advice", Score: 1, Pass: 0.99},
	}
	agentColumn(480, 0, func() { agent.EvalScore("Support eval · v14", checks, agent.EvalScoreOptions{}) })
}

func demoRateAnswer(log func(string)) {
	rating, reason, sent := ui.NewSignal(0), ui.NewSignal(""), ui.NewSignal(false)
	reasons := []agent.RateReason{{ID: "inaccurate", Text: "Inaccurate"}, {ID: "long", Text: "Too long"},
		{ID: "missed", Text: "Missed the question"}, {ID: "unsafe", Text: "Unsafe"}}
	agentColumn(420, 12, func() {
		agent.RateAnswer(rating, reasons, reason, sent, agent.RateAnswerOptions{}).OnChange(func() {
			if sent.Peek() {
				log(fmt.Sprintf("rating %d, reason %s", rating.Peek(), reason.Peek()))
			} else {
				log(fmt.Sprintf("rating %d", rating.Peek()))
			}
		})
		ui.Show(sent, func() {
			button.Outline("Rate again", func() {
				rating.Set(0)
				reason.Set("")
				sent.Set(false)
				log("reset")
			})
		})
	})
}

func demoStreamCode(log func(string)) {
	restart := ui.NewSignal(0)
	code := "func Price(p Plan) Money {\n\tbase := p.Seats * p.Rate\n\tif p.Annual {\n\t\treturn base * 10\n\t}\n\treturn base * 12\n}\n"
	agentColumn(480, 12, func() {
		ui.DynamicOn(restart.Get, func(int) {
			agent.StreamCode("Go", code, false, agent.StreamCodeOptions{OnCopy: func() { log("copied 7 lines") }})
		})
		button.Outline("Restart", func() {
			restart.Set(restart.Peek() + 1)
			log("restarted")
		})
	})
}

func demoSearchSteps(log func(string)) {
	steps := []agent.SearchStep{
		{ID: "search", Label: "Searching", Count: 24, State: agent.StepDone},
		{ID: "read", Label: "Reading", Count: 3, Detail: "of 8", State: agent.StepRunning},
		{ID: "write", Label: "Writing", State: agent.StepPending},
	}
	agentColumn(520, 0, func() { agent.SearchSteps("Research", steps) })
}

func demoImageGenerating(log func(string)) {
	progress := ui.NewSignal(0.4)
	agentColumn(400, 12, func() {
		agent.ImageGenerating("A lighthouse at dusk, film grain, 35mm", progress)
		button.Outline("10% more", func() {
			progress.Set(min(progress.Peek()+0.1, 1))
			log(fmt.Sprintf("%.0f%%", progress.Peek()*100))
		})
	})
}

func demoAgentHandoff(log func(string)) {
	agentColumn(460, 0, func() {
		agent.AgentHandoff("Researcher", "Writer", "Gathered 8 sources on EU pricing; draft the comparison table next.", ui.Current().Now())
	})
}

func demoStopButton(log func(string)) {
	running := ui.NewSignal(true)
	agentColumn(380, 12, func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				if running.Get() {
					return "Writing the report…"
				}
				return "Stopped"
			}).Style(s.Grow(1))
			agent.StopButton(running, func() {
				running.Set(false)
				log("stopped")
			}, agent.StopButtonOptions{})
		})
		ui.Show(func() bool { return !running.Get() }, func() {
			button.Outline("Run again", func() {
				running.Set(true)
				log("running")
			})
		})
	})
}

func demoPromptHistory(log func(string)) {
	entries := []agent.PastPrompt{
		{ID: "1", Text: "Summarize the Q3 revenue sheet"},
		{ID: "2", Text: "Draft a reply to Kai about the deck"},
		{ID: "3", Text: "Translate the release note to Japanese"},
		{ID: "4", Text: "List risks for the May launch"},
		{ID: "5", Text: "Plan a three-day trip to Kyoto"},
	}
	at := ui.NewSignal("1")
	agentColumn(420, 0, func() {
		agent.PromptHistory(entries, at, agent.PromptHistoryOptions{}).OnChange(func() { log("at " + at.Peek()) })
	})
}

func demoAgentWelcome(log func(string)) {
	picked := ui.NewSignal("")
	prompts := []agent.Suggestion{
		{ID: "Draft the deck", Text: "Draft the deck", Icon: "presentation"},
		{ID: "Plan a trip", Text: "Plan a trip", Icon: "map"},
		{ID: "Explain a chart", Text: "Explain a chart", Icon: "chart-line"},
	}
	caps := []agent.Capability{
		{ID: "research", Icon: "search", Title: "Research", Text: "Reads and cites the web"},
		{ID: "code", Icon: "code", Title: "Code", Text: "Writes and runs Go"},
		{ID: "images", Icon: "image", Title: "Images", Text: "Draws from a prompt"},
	}
	agentColumn(520, 0, func() {
		agent.AgentWelcome("Good morning, Ana", prompts, caps, picked, agent.AgentWelcomeOptions{Subtitle: "What should we work on today?"}).
			OnChange(func() { log("picked " + picked.Peek()) })
	})
}
