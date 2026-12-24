package gallery

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/agent"
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var agentEntries = []Entry{
	{861, "PromptBox", "agent", "Large prompt input with model and attach; cue Send.", demoPromptBox},
	{862, "StreamText", "agent", "Text appearing token by token with a caret.", demoStreamText},
	{863, "Thinking", "agent", "Shimmering \"Thinking\" label with elapsed time.", demoThinking},
	{864, "Reasoning", "agent", "Collapsible reasoning panel; height springs; cue Toggle.", demoReasoning},
	{865, "ToolCall", "agent", "Tool name, arguments and status; status icon spins then checks.", demoToolCall},
	{866, "ToolResult", "agent", "Collapsible result body; cue Toggle.", demoToolResult},
	{867, "Plan", "agent", "Steps with pending, running, done marks; marks animate.", demoPlan},
	{868, "TaskProgress", "agent", "Current step and bar; bar fills.", demoTaskProgress},
	{869, "Citation", "agent", "Numbered chip opening a source; cue Open.", demoCitation},
	{870, "SourceCard", "agent", "Title, host and snippet; lifts on hover; cue Tap.", demoSourceCard},
	{871, "ModelPicker", "agent", "Models with speed and cost tags; cue Select.", demoModelPicker},
	{872, "TokenCount", "agent", "Tokens used of limit; digits roll.", demoTokenCount},
	{873, "ContextMeter", "agent", "Ring of context used; turns warning near full.", demoContextMeter},
	{874, "CostMeter", "agent", "Spend so far; digits roll.", demoCostMeter},
	{875, "Suggestions", "agent", "Prompt chips; tap fills the box; cue Tap.", demoSuggestions},
	{876, "PromptLibrary", "agent", "Saved prompts with search; cue Select.", demoPromptLibrary},
	{877, "Branches", "agent", "\"2 / 3\" switcher between answers; cue Tick.", demoBranches},
	{878, "AnswerActions", "agent", "Copy, retry, like, dislike; cue Pop.", demoAnswerActions},
	{879, "Artifact", "agent", "Card of a generated file with open; cue Open.", demoArtifact},
	{880, "Approval", "agent", "\"Allow this action?\" with Allow and Deny; cue Success, Close.", demoApproval},
}

func init() { register(agentEntries...) }

// agentSources are pages a research answer cites.
func agentSources() []agent.Source {
	return []agent.Source{
		{Title: "Layout: rows, columns and grids", Host: "mygo.egoist.dev", URL: "https://mygo.egoist.dev/docs/ui", Snippet: "Every element lays out its children in a row, a column or a grid."},
		{Title: "Go 1.27 release notes", Host: "go.dev", URL: "https://go.dev/doc/go1.27", Snippet: "Iterators over maps now keep insertion order in the runtime."},
		{Title: "Designing calm interfaces", Host: "uxdesign.cc", URL: "https://uxdesign.cc/calm", Snippet: "Quiet defaults, loud exceptions: motion only where it explains."},
	}
}

// agentColumn is a demo's column, width wide with gap between.
func agentColumn(width, gap float32, content func()) {
	ui.Column().Style(s.Width(width), s.Gap(gap)).Children(content)
}

// agentPrompt is a prompt box that logs its events.
func agentPrompt(draft *ui.Signal[string], model string, log func(string), o agent.PromptBoxOptions) {
	o.OnAttach = func() { log("attach") }
	agent.PromptBox(draft, model, func(text string) {
		log(fmt.Sprintf("sent %d runes", utf8.RuneCountInString(text)))
	}, o).OnChange(func() { log(fmt.Sprintf("draft %d runes", utf8.RuneCountInString(draft.Peek()))) })
}

func demoPromptBox(log func(string)) {
	draft := ui.NewSignal("")
	agentColumn(480, 0, func() {
		agentPrompt(draft, "Claude Opus 5.5", log, agent.PromptBoxOptions{Placeholder: "Ask about the launch plan"})
	})
}

func demoStreamText(log func(string)) {
	restart := ui.NewSignal(0)
	agentColumn(420, 12, func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			ui.Box().Style(s.Size(32), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999),
				s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)).
				Children(func() { ui.Text("AI").Style(s.FontSize(kit.Rem(0.7)), s.FontWeight(s.Bold)) })
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.DynamicOn(restart.Get, func(int) {
					agent.StreamText("The deck is ready. It covers the launch, the risks and the next three milestones.", false)
				})
			})
		})
		button.Outline("Restart", func() {
			restart.Set(restart.Peek() + 1)
			log("restarted")
		})
	})
}

func demoThinking(log func(string)) {
	agentColumn(360, 12, func() {
		kit.Muted("Plan a three-day trip to Kyoto in April")
		agent.Thinking(ui.Current().Now(), agent.ThinkingOptions{})
	})
}

func demoReasoning(log func(string)) {
	open := ui.NewSignal(false)
	agentColumn(420, 8, func() {
		body := "Ana, Kai and Mei share a free hour at noon on Friday. Kai has a flight at 4 pm, so lunch must end by 1:30. " +
			"The café on Pier 3 seats six and takes bookings, so I'll suggest it."
		agent.Reasoning(body, open, agent.ReasoningOptions{Took: func() time.Duration { return 14 * time.Second }}).
			OnChange(func() { log(fmt.Sprintf("open %v", open.Peek())) })
		ui.Text("Let's meet at noon on Friday at the café on Pier 3.")
	})
}

func demoToolCall(log func(string)) {
	done := ui.NewSignal(false)
	calls := []struct {
		name, args string
		open       *ui.Signal[bool]
	}{
		{"web_search", `{"query": "Kyoto cherry blossom forecast 2027"}`, ui.NewSignal(false)},
		{"read_file", `{"path": "notes/trip.md"}`, ui.NewSignal(false)},
		{"write_file", `{"path": "plans/kyoto.md", "lines": 64}`, ui.NewSignal(true)},
	}
	agentColumn(460, 8, func() {
		for i, k := range calls {
			state := func() agent.StepState {
				if i == 2 && !done.Get() {
					return agent.StepRunning
				}
				return agent.StepDone
			}
			agent.ToolCall(k.name, k.args, state, k.open, agent.ToolCallOptions{}).
				OnChange(func() { log(fmt.Sprintf("%s open %v", k.name, k.open.Peek())) })
		}
		button.Outline(func() string {
			if done.Get() {
				return "Run again"
			}
			return "Finish write"
		}, func() {
			done.Set(!done.Peek())
			log(fmt.Sprintf("done %v", done.Peek()))
		})
	})
}

func demoToolResult(log func(string)) {
	open := ui.NewSignal(true)
	body := "plans/kyoto.md        4.2 KB\nplans/osaka.md        2.9 KB\nnotes/trip.md         1.1 KB\nnotes/budget.csv      0.6 KB\nphotos/fushimi.jpg    2.4 MB\nphotos/arashiyama.jpg 3.1 MB"
	agentColumn(460, 0, func() {
		agent.ToolResult("list_files", body, open, agent.ToolResultOptions{OnCopy: func() { log("copied 6 lines") }}).
			OnChange(func() { log(fmt.Sprintf("open %v", open.Peek())) })
	})
}

func demoPlan(log func(string)) {
	at := ui.NewSignal(1)
	titles := []struct{ title, detail string }{
		{"Read the brief", "Launch on 12 May, three markets"},
		{"Research competitors", "4 sources so far"},
		{"Draft the deck", "12 slides"},
		{"Review with Ana", "Friday 10:00"},
	}
	agentColumn(420, 12, func() {
		agent.Plan("Launch deck", func() []agent.PlanStep {
			steps := make([]agent.PlanStep, len(titles))
			for i, t := range titles {
				steps[i] = agent.PlanStep{ID: t.title, Title: t.title, Detail: t.detail}
				switch {
				case i < at.Get():
					steps[i].State = agent.StepDone
				case i == at.Get():
					steps[i].State = agent.StepRunning
				}
			}
			return steps
		}, agent.PlanOptions{})
		button.Outline("Next step", func() {
			at.Set(min(at.Peek()+1, len(titles)))
			log(fmt.Sprintf("step %d", at.Peek()))
		})
	})
}

func demoTaskProgress(log func(string)) {
	step := ui.NewSignal(2)
	steps := []string{"Gathering notes", "Outlining", "Drafting slides", "Adding charts", "Polishing"}
	agentColumn(400, 12, func() {
		agent.TaskProgress("Launch deck", steps, step.Get, agent.TaskProgressOptions{})
		button.Outline("Advance", func() {
			step.Set(min(step.Peek()+1, len(steps)))
			log(fmt.Sprintf("step %d of %d", step.Peek(), len(steps)))
		})
	})
}

func demoCitation(log func(string)) {
	src := agentSources()
	cite := func(n int) {
		agent.Citation(n, src[n-1], agent.CitationOptions{OnOpen: func() { log(fmt.Sprintf("opened %d", n)) }})
	}
	agentColumn(420, 4, func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(4), s.Align(s.Center)).Children(func() {
			ui.Text("Every element lays out its children in a row, a column or a grid")
			cite(1)
			ui.Text("and Go now keeps map order")
			cite(2)
		})
	})
}

func demoSourceCard(log func(string)) {
	agentColumn(440, 12, func() {
		for i, src := range agentSources() {
			card := agent.SourceCard(i+1, src, agent.SourceCardOptions{OnOpen: func() { log(fmt.Sprintf("opened %d", i+1)) }})
			kit.Arrive(card, kit.From{Y: 8, Fade: 1}, time.Duration(i)*60*time.Millisecond)
		}
	})
}

func demoModelPicker(log func(string)) {
	selected := ui.NewSignal("Opus 5.5")
	models := []agent.Model{
		{ID: "Opus 5.5", Name: "Opus 5.5", Description: "Deep reasoning for long tasks", Speed: "Steady", Cost: "$$$"},
		{ID: "Sonnet 5.5", Name: "Sonnet 5.5", Description: "Balanced for everyday work", Speed: "Fast", Cost: "$$"},
		{ID: "Haiku 5.5", Name: "Haiku 5.5", Description: "Quick answers and drafts", Speed: "Fastest", Cost: "$"},
		{ID: "Local 8B", Name: "Local 8B", Description: "Runs on this machine, offline", Speed: "Slow", Cost: "Free"},
	}
	agentColumn(420, 0, func() {
		agent.ModelPicker("Models", models, selected).OnChange(func() { log("selected " + selected.Peek()) })
	})
}

func demoTokenCount(log func(string)) {
	used := ui.NewSignal(2848)
	agentColumn(320, 12, func() {
		agent.TokenCount(used.Get, 4096, agent.TokenCountOptions{})
		button.Outline("Add 512", func() {
			used.Set(used.Peek() + 512)
			log(fmt.Sprintf("%d tokens", used.Peek()))
		})
	})
}

func demoContextMeter(log func(string)) {
	used := ui.NewSignal(96_000)
	agentColumn(360, 12, func() {
		agent.ContextMeter(used.Get, 200_000, agent.ContextMeterOptions{})
		button.Outline("Add 20k tokens", func() {
			used.Set(min(used.Peek()+20_000, 200_000))
			log(fmt.Sprintf("%d tokens", used.Peek()))
		})
	})
}

func demoCostMeter(log func(string)) {
	amount := ui.NewSignal(31.6)
	agentColumn(320, 12, func() {
		agent.CostMeter(amount, 50, "USD", agent.CostMeterOptions{})
		button.Outline("Run a batch", func() {
			amount.Set(amount.Peek() + 4.8)
			log(fmt.Sprintf("USD %.2f", amount.Peek()))
		})
	})
}

func demoSuggestions(log func(string)) {
	draft := ui.NewSignal("")
	prompts := []agent.Suggestion{
		{ID: "summarize", Text: "Summarize this thread", Icon: "list"},
		{ID: "reply", Text: "Draft a polite reply", Icon: "pen-line"},
		{ID: "next", Text: "List next steps", Icon: "list-checks"},
		{ID: "explain", Text: "Explain the error", Icon: "bug"},
	}
	agentColumn(480, 12, func() {
		agent.Suggestions("Starters", prompts, draft).OnChange(func() { log("fill: " + draft.Peek()) })
		agentPrompt(draft, "Sonnet 5.5", log, agent.PromptBoxOptions{})
	})
}

func demoPromptLibrary(log func(string)) {
	query, picked := ui.NewSignal(""), ui.NewSignal("")
	prompts := []agent.SavedPrompt{
		{ID: "Release note", Title: "Release note", Body: "Turn these commits into a release note for customers.", Tag: "Writing"},
		{ID: "Code review", Title: "Code review", Body: "Review this pull request for bugs and missing tests.", Tag: "Engineering"},
		{ID: "Sprint plan", Title: "Sprint plan", Body: "Plan a two-week sprint from this backlog.", Tag: "Planning"},
		{ID: "Interview recap", Title: "Interview recap", Body: "Summarize the interview and list risks.", Tag: "Hiring"},
		{ID: "Bug triage", Title: "Bug triage", Body: "Sort these issues by severity and owner.", Tag: "Engineering"},
	}
	agentColumn(440, 0, func() {
		box, field := agent.PromptLibrary("Library", prompts, query, picked, agent.PromptLibraryOptions{})
		field.OnChange(func() { log(fmt.Sprintf("query %d runes", utf8.RuneCountInString(query.Peek()))) })
		box.OnChange(func() { log("selected " + picked.Peek()) })
	})
}

func demoBranches(log func(string)) {
	current := ui.NewSignal(2)
	answers := []string{
		"Book the café on Pier 3 for noon on Friday.",
		"Order in at the office at noon; Kai can leave early.",
		"Move lunch to Thursday when everyone is free for two hours.",
	}
	agentColumn(420, 8, func() {
		kit.Slide(current.Get, func(at int) { ui.Text(answers[at-1]) })
		agent.Branches(current, func() int { return len(answers) }, agent.BranchesOptions{}).
			OnChange(func() { log(fmt.Sprintf("at %d of %d", current.Peek(), len(answers))) })
	})
}

func demoAnswerActions(log func(string)) {
	vote := ui.NewSignal(0)
	answer := "The deck is ready for review. I kept the risks slide and moved pricing to the appendix."
	agentColumn(420, 8, func() {
		ui.Text(answer)
		agent.AnswerActions(answer, vote, agent.AnswerActionsOptions{
			OnCopy:  func() { log(fmt.Sprintf("copied %d runes", utf8.RuneCountInString(answer))) },
			OnRetry: func() { log("retry") },
		}).OnChange(func() { log(fmt.Sprintf("vote %d", vote.Peek())) })
	})
}

func demoArtifact(log func(string)) {
	agentColumn(400, 12, func() {
		for i, a := range []struct {
			name string
			kind agent.ArtifactKind
			meta string
		}{{"launch-deck.html", agent.Web, "Web page · 18 KB"}, {"budget.csv", agent.Sheet, "Sheet · 42 rows"},
			{"kyoto-itinerary.md", agent.Document, "Document · 3 pages"}} {
			card := agent.Artifact(a.name, a.kind, a.meta, func() { log("opened " + a.name) }, agent.ArtifactOptions{})
			kit.Arrive(card, kit.From{Y: 8, Fade: 1}, time.Duration(i)*60*time.Millisecond)
		}
	})
}

// agentDecided logs a decision and offers to ask again.
func agentDecided(root ui.Element, decision *ui.Signal[agent.Decision], yes, no, again, reset string, log func(string)) {
	root.OnChange(func() {
		if decision.Peek() == agent.Allowed {
			log(yes)
		} else {
			log(no)
		}
	})
	ui.Show(func() bool { return decision.Get() != agent.Undecided }, func() {
		button.Outline(again, func() {
			decision.Set(agent.Undecided)
			log(reset)
		})
	})
}

func demoApproval(log func(string)) {
	decision := ui.NewSignal(agent.Undecided)
	agentColumn(440, 12, func() {
		ask := agent.Approval("shell", "git push --force origin main", "Rewrites 3 commits on the shared branch.", decision, agent.ApprovalOptions{})
		agentDecided(ask, decision, "allowed", "denied", "Ask again", "asked again", log)
	})
}
