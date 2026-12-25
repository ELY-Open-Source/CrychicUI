# AGENTS.md

CrychicUI: 1502 components for MyGo native UI, in MyGo's own look, with motion and sound cues. Go module
`github.com/ELY-Open-Source/CrychicUI`.
Progress truth: `TASKS.md`. Requirements: `PRD.md` and `docs/prd/catalog-*.md` (all local, not committed).

## Stack

| Item | Value |
| --- | --- |
| Go | 1.27.3 (MyGo's minimum) |
| MyGo | `github.com/egoist/mygo v1.0.0-beta.15`, pinned; CLI pinned as `go tool mygo` |
| Sound | `github.com/egoist/mygo/audio`, cues, notes and drums synthesized in `sound`; nothing else opens audio |
| Icons | Lucide (ISC), `icon/svg` |
| Diagrams | `github.com/Broderick-Westrope/pele-go v0.2.0` (MIT), pinned: Pele 1.10.0 in Go, Mermaid source to SVG, 33 types; only `diagram` imports it |
| Web | `cmd/gallery` built for `js/wasm`, shipped in 20 MiB parts (Workers cap files at 25 MiB); MyGo's browser backend draws it with WebGL 2 |
| Hosting | Cloudflare Workers static assets from `web/dist`; code on GitHub `github.com/ELY-Open-Source/CrychicUI` |

Read MyGo source before using an API: `$(go env GOMODCACHE)/github.com/egoist/mygo@v1.0.0-beta.15` (`ui/*.go`,
`style/*.go`, `docs/ui/*.md`, `docs/ui/migration.md` for 0.8 names, `audio/*.go`). Never guess. Code here imports
`style` as `s`.

## Layout

```text
sound/              synthesized cues, Play, mute, Recent
icon/               Lucide SVGs, parsed on first use
kit/                helpers shared by three or more components
internal/uitest/    test helpers; imports sound only, imported from _test.go files only
<category>/         one component per file, package = folder name
gallery/            registry, demos (demos_<category>*.go), shared demo helpers (shared.go), app view, tests
cmd/gallery/        one main for desktop and browser; hook_js.go for tests
web/                shell, build.mjs, deploy.mjs, wrangler.jsonc, _headers, Playwright tests
internal/archtest/  import, file, component and handler rules
```

## Tiers

Imports point down only. Same-tier imports are forbidden. `internal/archtest` enforces it.

0 sound, icon · 1 kit · 2 layout, typography, button, display · 3 input, choice, feedback, motion, fx ·
4 form, datetime, color, navigation, overlay, data, chart, media, diagram ·
5 chat, agent, code, files, shop, finance, dashboard, schedule, project, mail, social, account, devtools, game, learn,
health, home, marketing, content, desktop, geo · 6 gallery · 7 cmd/gallery

## Look

- Colors are `s.Palette` symbols, tinted with `Alpha`. No hex in components. A color with no such form is an
  `s.LightDark` pair made once per package. Never `Mix` a palette symbol: it mixes as black. Code that reads channels
  (contrast, ramps, `diagram`'s series) takes colors from `Theme.Resolve`.
- `t.Space(n)` is the constant `n*4` in `BaseStyle`, which scales with the theme's `Spacing`. Sizes that stay fixed go in
  `Style`: `BaseStyle` scales padding, margins, gaps, and every size above 1 DIP. `BaseStyle` replaces a
  widget's own look, so on a finished widget use `Style`. It also replaces the row direction, centering and `NoShrink`
  of `ui.Row` and MyGo's bases: state them in it, or keep the gap in `Style`.
- Insets, a space that depends on state, a finished widget's padding, rems, the theme's radius and font sizes are bound:
  `kit.Space(n)`, `kit.Rem(n)`, `kit.Radius(n)`, n times the radius. Never
  `ui.Untrack` the theme in a component; only `kit.Stagger` does, to read its start distance once as a row is made.
  Distances in `kit.From` and `s.Enter` are fixed DIPs. A method that takes a plain number (`Split.Gap`) is called in a
  `ui.Effect` that reads the helper.
- Pills use radius 999. Hairlines are 1 DIP of `Border`. Lucide icons in the text color, 16 DIP in controls.
- One soft shadow at most on cards; larger only on popups. No glow. Focus ring and disabled dimming are MyGo's: never
  redraw them.

## Components

- `func Name(required...) ui.Element`; optional knobs in a final `NameOptions` (never variadic). Zero options give the
  default look. Containers take content as a final `func()`, after any options. No `*ui.Context` parameter:
  `c := ui.Current()` inside, only when a window service is needed.
- A component runs once. What changes is read in a binding (a func, signal or memo given to a property); structure
  changes through `ui.Show`, `ui.For`, `ui.DynamicOn` or `ui.List`.
- Edited state is a `*ui.Signal[T]` the caller owns, made with `ui.NewSignalFunc` for slices and maps. An edit sets it,
  then calls `root.SetChanged()` once, not when the value is unchanged. A click that ends a mixed state is an edit even
  if the signal already held the result. Callers use `OnChange`, which does not bubble: around a MyGo input, forward with
  `inner.OnChange(func() { root.SetChanged() })`. A root that is itself a MyGo base or input reports its own edits: no
  `SetChanged` for those. An edit the component adds to that root (typing, clearing) calls it.
- The component owns `OnClick`, `OnHover`, `OnPress`, `OnPointerMove`, `ObserveInput`, `Draw` and `DrawOver` on every element it
  returns: each holds one func, and a second
  call drops the first. Nobody chains them on a library element. The action is a required func parameter when it is the
  component's purpose (`button.Solid("Save", save)`), else `OnX func(...)` in the options.
- Return the root only. Another element is returned, after the root, only when the caller needs it for layout or
  focus, and is never made inside `Show`, `For` or `Dynamic`, which remake it. No polled results. A component whose
  root is a dialog or a `ui.ToastViewportBase` returns nothing: it reports through `OnAction func(id string)` and
  `OnClose func()`, for toasts `func(id string)`. `OnClose` hears only a close by the user.
- What follows a change, and how:
  - State in options (`Loading`, `Busy`, `Open`, `Error`, `ReadOnly`) is `func() T`; nil is the zero value. `Disabled`
    for the whole root is left out: callers chain `.Disabled(v)`. A component that returns
    nothing keeps it. A component never calls `.Disabled` on the root it
    returns: `Loading` and `Busy` guard the handler and set `.Busy(v)`, which the caller leaves alone. They go into no
    `.Disabled` of an inner part either: a part that turns off drops the focus for good.
  - A parameter whose change v0.8.3 showed (it animated it, or a demo, test or other component changes it) is
    `ui.StringValue`, `ui.FloatValue`, another constraint of `ui/reactive.go`, or `ui.ListValue[T]`; `func() T` if none
    fits.
  - Names, variants, sizes, icons and fixed choices are plain, read once, unless the line above holds for them.
    Unsure: let it follow.
- A port adds no option, key, sound or state that v0.8.3 lacks, and drops none. Parameter order and panic texts stay.
- An item type of the library carries an `ID` and takes no key func; a generic `T` takes one.
- Lists take items and a key. No index-only APIs, fixed lists included. A key is an ID that lasts
  as long as its item, never a label or text. Twin keys, and a key that Go cannot compare or that differs from itself,
  panic in the binding. An item
  with a func field never equals itself: `For` goes over its key and signals. State made in a `For` row dies when its
  item changes, and in a `List` row when it scrolls away: keep it outside the row.
- Forms that submit take the submit func; the send button stays disabled until the value is valid.
  Where there is `Loading`, the caller sets it inside that func: a held Enter submits again on each repeat.
  If the value is no longer valid after that func and Send still holds the focus, the focus goes to the field, as Send
  turns off under it.
- Every component moves: state attributes or bound styles under `ui.Animate`, enter and exit, content transition,
  keyframes, loop or animated drawing. One `ui.Animate` per element: `kit.Press` and
  `kit.Lift` bring theirs, which eases colors too, so set none beside them.
  Reduce Motion is MyGo's job; fades set `NonMotion`.
- Arrivals on first build use `kit.Arrive`; `s.Enter` only runs inside a parent already shown. In a `ui.List`
  new rows take `s.Enter`, as `kit.Arrive` replays on rows scrolled in; an edited row plays it too, so only
  new keys get it. New means: not in the list that the last frame showed; where rows are only added at the end, what follows its old end.
  `ui.LivePose` and
  `ui.LiveOpacity` go once on an element, so one that sets them is not wrapped in `kit.Arrive`.
- Every interactive component plays one cue on its action, from the handler: `kit.OnClick(e, cue, fn)`,
  `kit.OnChange(e, cue)` or `sound.Play`. `kit.OnClick` plays before `fn` runs: a handler that may refuse (`Loading`,
  `Busy`) calls `sound.Play` after its guard.
- An element that draws its own focus needs no `Effect`; a part that draws another element's focus does.
- `Draw` reads signals with `Peek`; a `ui.Effect` reads the same signals and calls `Repaint`.
  None is needed where MyGo's own layout repaints on that change, as `ui.Split` does with its size. Geometry in
  `Draw` comes from `r` and `LayoutBounds`, never from `c.Direction()` or a spacing computed again. Decisions from laid-out
  sizes bind to `el.Size()` (zero until the first layout) or a `ScrollState`'s `MaxX` and `MaxY`.
- `c.After` is cancelled in `ui.OnCleanup`. Time comes from `c.Now` or `p.Now`, never `time.Now`. Randomness is seeded.
  Demos too: they are captured frame by frame.
- Every field, button and plot has an accessible name. Split panes, tables, trees and menus use `ui.Split`, `ui.Table`,
  `ui.TreeBase` and `ui.MenuBase`.
- Copy shown by a component comes from the caller; built-in defaults are English and overridable.
- Fail fast: panic on programmer errors with component and caller label (`fmt.Sprintf("pkg: Name %q needs ...", label)`).
  Checked first in the body: a nil signal, a nil required func or pointer, an invalid required element, an empty
  required slice, a fixed value outside its domain. Checked in the binding (where a MyGo widget takes the signal itself, in a
  `ui.Effect`): a followed value, and a caller func's result
  that feeds an index or a range. A helper that would hang or draw wrong in silence checks too. Never a panic: an option
  whose nil or zero has a meaning, and runtime data. Never swallow an error.
- Composites log state changes with `kit.Log`. Never log typed text or secrets: log counts.
- No goroutine touches elements or signals: take `c := ui.Current()` before it starts and use `c.Post`.
- A one-column grid stacking layers in a set height takes `s.Rows(s.Tracks(s.Fr(1)))`: an auto row grows to its tallest
  child, and `s.Fill` children fill the row, not the grid.
- An input inside a field's own frame is `TextInputBase` or `TextAreaBase`: the others bring their own border and fill.
- `s.SingleLine(true)` text shrinks and ends in an ellipsis; `s.NoWrap(true)` text keeps its whole width and overflows.
- `s.Overflow(s.Clip)` clips children only: `Draw` or `DrawOver` paint that can pass the box goes through `kit.Inside`.
  `Painter.Line` draws only horizontal and vertical lines; use `StrokePath` for others.
- `diagram` walks pele-go's SVG into paths and text once (`parse`), with theme colors for Pele's tokens. An
  element, attribute, transform or Pele token (`--_*`, `--pele-*`) the walker does not know is an error, never a
  guess, fallback or not: add it when pele-go moves. `testdata/corpus.json` holds Mermaid's documentation examples
  for all 33 types.
- Pele passes a diagram's own `style` values through, and the walker reads them as a CSS user agent of this subset:
  colors as hex, names, `rgb()`, `hsl()` in degrees, `color-mix(in srgb)` and `var()`; opacity as a number or a
  percentage; lengths in px, pt, pc, in, cm, mm, q, em and rem; font-size keywords and percentages. A style beats
  an attribute, a later declaration an earlier one, em reads the element's final font size, and `var()` resolves
  in one place (`plain`, and `color` for colors). A value outside the subset (`calc()`, `inherit`, other units and
  color spaces) drops as CSS drops an invalid one and leaves the earlier value.
- `diagram.Mermaid` keeps its scene in a memo that renders again only when the source, the palette, the font or the
  font size changes. A source Pele rejects shows `feedback.Alert` with Pele's message; nothing panics on a
  diagram's text. Its log holds byte counts, sizes and Pele's code, line and column, never the source.
- Files under 500 lines (lock files exempt). Comments one line, ten words at most, only when needed. No dead
  code, no `TODO(mygo 1.0)`, no old and new form side by side, no versioned APIs.
- A category file holds one exported component, in snake case (`KPIGrid` in `kpi_grid.go`), or private helpers only.
- Quality bar is the layout–chat categories (`chat.ConversationList`): real structure (icon, avatar via
  `display.Avatar`, status badge, meta line), hover and selected colors animated, rows arriving with `kit.Stagger`,
  empty state where a list can empty, every catalog clause implemented. A bordered box of plain text fails.

## Gallery entry

Each component adds one `Entry` in `gallery/demos_<category>*.go`: ID, Name, Category, Summary, Demo. Each file
registers its list in `init` with `register(...)`. The demo is a top-level `func(log func(string))` and reports every event through
`log`. The code panel shows the demo function's own source, cut from the embedded `demos*.go`. Demos sit in a fixed width
(320–520) and use realistic sample data: full names, real titles, 3–6 rows for lists, photos from `photos()`.
Filler such as "A", "Item", "Notes" fails review.

## Tests

- Gate for a unit: `go test ./<pkg>` with `-run` or `-timeout 60m`, `go tool mygo vet ./<pkg>` (it runs `go vet` first), the `silent` linter, the
  check that gallery and docs set an owned func only on a chain from a constructor it names, before and
  after pictures looked at. The `gallery` suite takes over ten minutes: inside a unit, always `-run`.
- Before a release: `go tool mygo vet . && go test -timeout 60m ./...` and `GOOS=js GOARCH=wasm go vet ./...`.
- Behavior tests drive `ui.NewTester` and assert values; interactive tests assert the cue in `sound.Recent()`. Test
  binaries start muted. Advance the tester's clock, never sleep; it starts in 1970 unless `TesterOptions.Now` is set.
- Output with `[no tests to run]` is a failure, though Go exits 0: run one package a call. A table test with `t.Run`
  counts the cases that ran and fails at zero.
- Every value-bound component has a test that edits as a user and asserts the caller's `OnChange`, and one that sets
  the signal from outside, calls `tt.Frame()` and asserts the new look.
- `tt.Untracked()`, `OwnedWrites()`, `StaticEffects()` and `StoreWrites()` are empty in every test. At rest means
  `!tt.Animating() && !tt.FrameRequested()`; timers count apart, in `tt.Timers()`.
- One test runs at another theme `Spacing`. One counts the `LightDark` pairs of a full gallery and fails near MyGo's
  limit of 224; a case name does not narrow it.
- `tt.Click(label)` returns an error when every match is covered or out of the window: click a covered target by
  position (`tt.Find`, `tt.ClickAt`); assert the error for a hidden one, the value for a disabled one.
- `gallery` `TestCatalogComplete` holds the catalog at 1502 entries, IDs 1–1502, one entry per exported component;
  `TestEveryEntry` opens every entry in light and dark and checks it settles.
- Until V35 a category not ported waits behind the tag `demos_<category>`. Test one with
  `go test -tags demos_<category> -run 'TestEveryEntry/^<category>$' ./gallery`; without the tag that run fails.
- `go test ./internal/archtest -run 'TestRepo/^<package>$'` checks one package, and works while it does not compile.
- Web: `npm install && npm test` in `web/` builds `web/dist` and runs Playwright on a local server. It needs Node 22+
  (Wrangler), `python3` on PATH (the test server) and `npx playwright install chromium` once;
  `BASE_URL=<url> npx playwright test` checks a deployed site. Tests read `window.__crychic`: `page()`, `shown()`
  (the page seen in the last frame; empty when not found, when it rendered nothing, and during a search), `demo()` (the demo card's bounds), `recent()`, `stats()`.
- `web/tests/gallery.spec.js` clicks one point per category inside a demo card. The points were found with
  `ui.NewTester` at 1280×820 and hold ±6 DIP; when a listed demo's layout changes, pick its point again.

## Deploy

- Each reviewed item is committed and pushed before the next starts, codemod output and hand work apart. 1.0 work is on
  `mygo-1.0`, which never deploys; it merges to `main` when green, and `main` is deployed.
- `npm run deploy` in `web/` (clean tree only): live page beside new files first, then the new page tested on its
  preview URL, promoted, and tested live at https://crychicui.zhangyanghaha0407.workers.dev. The Worker's first
  deploy is `npm run deploy -- --first`.
- Rollback: `npx wrangler rollback <version-id>` in `web/`.

## Review

The Herdr pane `mygo-reviewer` (Codex, read-only) reviews each TASKS.md item, at most three rounds. It reports defects
against PRD and this file, ends with `VERDICT: PASS` or `VERDICT: FAIL`, and does not reject work for missing
enhancements. After a third FAIL the item is marked `[!]` with what is unsolved, committed and pushed, and the next
one starts.

## Secrets

Tokens (GitHub, Cloudflare) live only in the environment. Never write one to a file, a remote URL, a commit or a
log.
