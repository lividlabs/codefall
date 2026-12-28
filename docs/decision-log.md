# Decision log

The scratchpad for decisions in flight. Settled decisions graduate to an ADR in `docs/adrs/` and are
struck from `Open`; this file never holds the reasoning that belongs in an ADR.

## Locked

Decided at scaffold, 2026-08-16.

- **One surface.** `codefall-cli` is a single Go CLI — no backing service, no UI, no seam. Profile:
  `go`. Inherited: ADR-BASE-01, ADR-BASE-02, ADR-GO-01, ADR-GO-02, ADR-GO-03.
- **Module path** — `github.com/lividlabs/codefall-cli`. No git remote set yet.
- **One app, one package.** Single Go module at the repo root; `cmd/codefall/` is the only binary.
  Codefall has no house opinion on repo layout, and one app doesn't need one.
- **Package-by-component**, chosen over ports-and-adapters even though the capabilities are unnamed —
  see the "For this project" section added to ADR-BASE-02.
- **No components yet, and no example one.** `internal/` is empty by choice: a placeholder component
  was scaffolded, reviewed, and deleted as ceremony that would be replaced wholesale in the next
  release. `main.go` prints the banner directly and wires nothing.
- **No dependencies.** `go.mod` requires nothing. `samber/do` (ADR-GO-01) and `samber/mo`
  (ADR-GO-03) are governing decisions, not yet imports — they arrive with the code that needs them.
- **Boundary enforcement is wired**, ahead of the code it will govern: `internal/` facades
  (compiler) plus `depguard` strict allow-lists in `.golangci.yml` (ADR-GO-02), both proven against
  deliberate violations at scaffold time.
- **Contracts cross facades, not entities.** A facade returns a data shape declared in the
  component's root package, never a `domain` type — recorded as `ADR-001`. Go's `internal/` rule
  does not cover this: it restricts naming a package, not holding a value, so a leaked entity
  compiles for a caller that cannot import it. Neither the compiler nor `depguard` can catch it.
- **`ADR-BASE-03` (extraction readiness) is deliberately not part of this project's set.** Its gate
  is whether a surface could ever be split into a service, and a CLI cannot. Four of its five rules
  have no referent here; the fifth is `ADR-001`. If a backing service ever appears, revisit.
- follows codefall `0.4.0` as of `2026-08-19`
- grafted codefall `0.4.0` on `2026-08-19` — took the `ADR-BASE-02` revision (re-applied in place,
  carrying the `For this project` amendment forward; no supersession, as no code had been written
  against it) and the `AGENTS.md` workflow defaults. Skipped `ADR-BASE-03` as inapplicable.
  `ADR-BASE-01` and `ADR-GO-01/02/03` were already current.
- **ADR-GO-01 amended, 2026-08-19.** Its claim that the composition root "is the only place that
  names concrete implementations" contradicted the layout: `cmd/` cannot import
  `internal/<component>/internal/*`. Concretes are named in each component's registration function;
  `main` calls those functions and resolves facades only. The same fix is owed to the plugin
  templates (go and typescript-react profiles).
- **CLI libraries, 2026-08-27.** Cobra for the command tree, run through Fang; Lip Gloss v2 for
  styled output where it helps; Huh v2 for prompts. Charm's v2 generation only, on the
  `charm.land/…/v2` paths — the two majors do not mix. Recorded as `ADR-002`. Bubble Tea arrives
  transitively with Huh and is the answer if a TUI is ever needed; that is a consequence of ADR-002,
  not a new decision. None of it is imported yet — each library arrives with the code that first
  calls it.
- **First component, 2026-08-27.** `internal/doctor/` is the first capability under `internal/`:
  `codefall doctor` reports whether a directory has `.codefall/settings.json`, Beads, and an
  authenticated `gh` with the scopes codefall needs. It reports and never repairs — it prints the
  remedy for every unmet check and `codefall init` will be the thing that runs them. The composition
  root now exists: `cmd/codefall/main.go` builds the injector, calls `doctor.Register`, mounts
  `doctor.Command`, and hands the tree to `fang.Execute`. The layer rules were re-proven the way
  ADR-GO-02 requires — a facade reach-around from `main` failed `go build`, and a Cobra import from
  `internal/doctor/internal/application/` compiled and failed `golangci-lint run` on the
  `application-layer` rule. Facade shape, settling ADR-002's open question:
  `Register(do.Injector)` plus `Command(do.Injector) *cobra.Command`, with
  `Commands(do.Injector) []*cobra.Command` when a component has several top-level commands. No
  report contract crosses the facade yet, because nothing outside doctor consumes one; add
  `doctor.Report`/`doctor.CheckResult` with the first external consumer, likely `init` (ADR-001).
  Now imported: Cobra, Fang, `samber/do`, `samber/mo`, `charm.land/lipgloss/v2`, and
  `github.com/charmbracelet/colorprofile`. Huh still waits for the first prompt.
  Bubble Tea and Bubbles v2 joined with doctor's spinner, in `presentation/` only — an ADR-002
  consequence rather than a new decision, and not the TUI question a later ADR would settle.
  `schemas/settings.schema.json` is the published definition of `.codefall/settings.json`; the Go
  validator is hand-written in `domain/` so no schema library ships in the binary, and a test holds
  the two equal. One correction to ADR-002: Fang v1.0.0 does import `charm.land/lipgloss/v2`, so its
  note that Fang imports neither Lip Gloss major is out of date. Harmless — it is the v2 major, and
  the v1 generation stays out of the graph.
- **Second component, 2026-08-27.** `internal/initcmd/` is `codefall init`, the thing that creates
  what doctor checks. The package is named `initcmd` rather than `init` because `init` cannot be
  imported unaliased — Go rejects `import ".../internal/init"` because `init` must be a func — and
  `initcmd` keeps the directory named after the command it holds, the maintainer's choice on review
  over the earlier `setup`. The command is `init`, unaffected.
  A run is an ordered list of steps, each reporting Done or Skipped through an `Observer` the
  presentation layer implements twice: a spinner with the running step's title when stdout is a
  terminal, plain lines everywhere else. This change carries one step, `settings`; installing the
  Claude Code plugin and running `bd init` are the next two, appended to the same list. Settings
  that already exist are left alone and the step reports Skipped — `--force` rewrites them — so init
  is safe to run again once it has more steps than this. `--harness` is accepted and validated now,
  with `claude-code` the only value, because the steps after this one are the ones that need it.
  Huh v2 is now imported, the first prompt in the project (ADR-002). The tracker survey lists Jira
  and Linear with "(not yet available)" in the label and refuses them in the field's own validation:
  Huh v2 has no disabled option, and a tracker that is not offered at all reads as a tracker nobody
  thought of. The layer rules were re-proven the way ADR-GO-02 requires — a Cobra import from
  `internal/initcmd/internal/application/` compiled and failed `golangci-lint run` on the
  `application-layer` rule. Still no report contract crosses a facade: init does not consume
  doctor's.
- **Init's plugin step, 2026-08-27.** `codefall init` installs the codefall plugin for Claude Code
  as its second step, by running the harness's own CLI — `claude plugin marketplace add
  lividlabs/codefall-plugin --scope project` and then `claude plugin install codefall@codefall
  --scope project -y`. Both are project scope, so `.claude/settings.json` carries the marketplace
  declaration and the enabled plugin and everyone who clones the repository gets them; a user-scope
  install would work for whoever ran init and for nobody else. What is already done is read out of
  that file rather than asked of `claude plugin list --json`, whose `enabled` field is computed from
  the caller's working directory and stamped onto every row, so it misreports. The CLI merges into
  the file, preserving keys it does not own, which is why init runs the CLI rather than writing the
  file itself. The plugin's identifiers are domain constants because they are facts about codefall;
  the CLI's name and argument shapes are application, because they are how a tool is asked. The step
  switches on the harness with `claude-code` as its only case — presentation has already refused
  every other value, so the default is unreachable and is where the next harness lands. Every run
  now starts with a preflight that checks the tools it will reach for are on PATH, before the first
  step: a tool that turns up missing halfway through leaves the project half set up, which is the
  one state init exists to avoid. It reports every missing tool at once rather than the first, and
  `bd` and git join `claude` there with the Beads step. Every tool init sets up is required on every
  run, including a run where every step would skip, because a run that cannot act is not a run that
  finished. The step's two halves are decided separately: the marketplace is declared whenever the
  project does not already declare it, and the plugin installed whenever it is not already enabled,
  because a plugin enabled with no project-scope marketplace beside it is exactly what a user-scope
  install leaves behind — it works for whoever ran it and for nobody who clones the repository.
- **Init's Beads steps, 2026-08-27.** `codefall init` finishes by initialising Beads and giving
  Claude Code the hook that primes a session with what Beads knows — the third and fourth steps, and
  the last of them. The invocation is `bd init --non-interactive --skip-agents`, which writes
  `.beads/` and appends a Dolt block to `.gitignore` and nothing else. `--skip-agents` is what keeps
  it to that: without it bd appends its own section to `AGENTS.md` and `CLAUDE.md` and writes
  `.claude/settings.json`, `.codex/`, and `.agents/`, and codefall owns the first two. bd has no
  template hook for `CLAUDE.md` at all — `--agents-template` applies only when `AGENTS.md` does not
  exist yet — so there is no invocation that keeps bd's context and codefall's own words in the same
  file. The text bd would have appended is
  [`beads-section-minimal.md`](https://github.com/gastownhall/beads/blob/6c124203e771433a3550c348771a5b5e27fd3c21/internal/templates/agents/defaults/beads-section-minimal.md);
  whoever wants codefall's own `AGENTS.md` to say the same things starts there.
  The session hook is how a Claude Code session gets that context instead: a `SessionStart` entry
  running `bd prime --hook-json`, the hook bd installs for the same purpose, written by init
  rather than by `bd setup claude` — that command cannot be told to leave `CLAUDE.md` alone. `bd
  setup claude --check` accepts what init writes (`✓ Project hooks installed`) and complains only
  about the missing `CLAUDE.md` section, which is the intended difference. The hook step decodes
  `.claude/settings.json` into a plain object so that every key the file has survives being written
  back; key order is the one thing that does not, because `encoding/json` sorts it. It is written
  back through a `json.Encoder` with `SetEscapeHTML(false)`, because `json.Marshal` escapes `<`, `>`
  and `&` and would silently rewrite a permission rule like `Bash(a && b)` in a file codefall does
  not own. It runs after the plugin step because both write that file, and the harness CLI's own
  merge goes first.
  Three guards run in preflight, because bd init decides things for itself that nobody asked.
  It commits what it wrote with `git commit --no-verify` and no pathspec, and before that it stages
  `.gitignore`, `AGENTS.md`, `CLAUDE.md`, `.claude/settings.json`, `.codex`, and `.agents` by name
  when they exist — so both anything already in the index and any uncommitted change to one of those
  paths lands in a commit that says it initialised Beads, under bd's message rather than its
  author's. `--stealth` is the only flag that stops the commit and it also stops tracking `.beads/`,
  which is not the trade. So a run refuses to start while `git diff --cached --quiet` reports a
  staged index, and refuses again when `git status --porcelain` over exactly those six paths reports
  anything — staged, unstaged, or untracked — naming the paths git reported. Both run only when bd
  init is going to run at all, because otherwise what the directory has waiting is nobody's business
  but whoever left it there. And bd init run outside a repository silently runs `git init` first, so
  a run also refuses a directory that `git rev-parse --is-inside-work-tree` does not answer `true`
  in — the word, not the exit code, because inside a bare repository and inside `.git` itself git
  prints `false` and exits 0. The path guard runs in preflight rather than later so that the plugin
  step's own write to `.claude/settings.json` is not what it catches: that write is codefall's to
  make and bd committing it is harmless, and the difference between it and somebody's uncommitted
  edit to the same file is exactly when the question is asked.
  `bd info` is the question that decides whether there is anything to do, the same question doctor
  asks and for the same reason — `BEADS_DIR` relocates `.beads/`, so looking for the directory asks
  something else. Re-running `bd init` where it has already run is an error rather than a no-op, so
  asking first is what keeps init safe to run again.
- **Init's Beads section, 2026-08-27.** codefall ships its own `AGENTS.md` section about Beads and
  `codefall init` writes it, as the fifth step and the last. `--skip-agents` is what makes this
  necessary: bd would append
  [`beads-section-minimal.md`](https://github.com/gastownhall/beads/blob/6c124203e771433a3550c348771a5b5e27fd3c21/internal/templates/agents/defaults/beads-section-minimal.md)
  to `AGENTS.md` and `CLAUDE.md`, and that text describes a setup codefall does not create. There is
  no invocation that keeps bd's context and codefall's own words in the same file — `--agents-template`
  applies only to an `AGENTS.md` that does not exist yet, and bd has no template hook for `CLAUDE.md`
  at all — so codefall writes the section itself. It lives at
  `internal/initcmd/internal/domain/beads_section.md`, embedded with `//go:embed` and exposed as
  `domain.BeadsSection`: the words codefall says are a fact about codefall, and `embed` is the
  standard library, which the domain layer's allow-list already permits. How the section is spliced
  into somebody's file is the application layer's, along with every other encoding.
  The section opens and closes with HTML comment markers, `<!-- BEGIN CODEFALL BEADS -->` and
  `<!-- END CODEFALL BEADS -->`, which is what makes a second run replace it in place rather than
  append a second copy — everything on either side of the pair survives byte for byte, so the
  project's own words are never this step's to rewrite. A file with an opening marker and no closing
  one stops the run: where codefall's words end and the project's resume is not something to guess
  at. A file with no markers keeps what it says and gains the section at the end.
  The step runs after `bd init` rather than before it, because bd stages `AGENTS.md` and `CLAUDE.md`
  when they exist and commits what it staged under its own message. Editing them afterwards leaves
  the change uncommitted, which is where it belongs: the section is the author's to commit.
  `CLAUDE.md` is created only for the `claude-code` harness and only when it is missing, holding one
  line that points at `AGENTS.md`. That is the file convention the codefall plugin's `scaffold` skill
  states — `AGENTS.md` holds the rules, and a harness that reads `CLAUDE.md` is pointed at them —
  and it is what this repository's own `CLAUDE.md` says. A `CLAUDE.md` that already exists is left
  alone whatever it holds, because writing a pointer over somebody's rules throws them away rather
  than pointing at them.

- **Shared modules, 2026-08-27.** `internal/shared/` exists, with the two modules the second
  component turned out to have copied from the first. `internal/shared/ui/` owns the palette, the
  styles, the marks, the colour-profile writer, and the spinner runner; a component maps its own
  vocabulary onto a `ui.Tone` and owns nothing else about how a line looks — doctor maps a check's
  status, initcmd maps a step's outcome and keeps its own dash for a skipped step, because nothing
  is wrong there. `ui.RunWithSpinner` is one entry point covering both paths, so neither command
  re-implements the branch between a terminal and a pipe: it takes the writer, draws finished lines
  under the spinner and writes them again once Bubble Tea has cleared its frames, and writes them as
  they arrive when there is nothing to spin on. `internal/shared/process/` owns running an external
  tool and reaching the file system, including the `0o755`/`0o644` modes. Each component's
  `infrastructure/` is now an adapter over it: the gateway interface and the result type stay the
  consumer's to declare (ADR-GO-01), so the two `CommandRunner` interfaces and the two
  `CommandResult` structs remain, and what the adapter adds is the translation.
  What deliberately stays duplicated is `firstLine` and the settings-format constants in both
  `domain/` packages: the layer rules keep `domain/` and `application/` off shared modules
  altogether, and moving those would mean either widening those allow-lists or moving the constants
  out of the layer that owns them. Both copies are pinned by each component's own schema test
  against `schemas/settings.schema.json`, which is what makes the duplication safe rather than
  merely tolerated. (Reversed the same day by **Pure shared modules** below, which widened the
  allow-lists for modules that do not need widening — the option not seen here.)
  The `shared-modules` rule now matches files and was proven, once per deny entry;
  proving it needs a throwaway `internal/shared/proof/` package, because a real shared module
  importing a component is an import cycle and so a compile error rather than the lint failure
  ADR-GO-02 asks for. `domain/` and `application/` were re-proven against an `internal/shared/ui`
  import the same way.

- **Pure shared modules, 2026-08-27.** `domain/` and `application/` may now import a shared module
  that is itself pure — one under `internal/shared/` importing only the standard library and
  `samber/mo`, the same imports `domain/` already has — which is what lets the settings format and
  the small helpers the two components had copied become one definition. The blanket denial that
  produced those copies was aimed at `ui` and `process`, which import Charm and `os/exec`, and it
  could not tell them apart from a module that adds nothing to the inner rings' dependency surface;
  each pure module is now named four times in `.golangci.yml` — the two allow-lists plus the
  `pure-shared-modules` rule's `files` and `allow` entries, the second of which is what also lets it
  import another pure module — so the property the permission rests on is checked rather than claimed. Recorded as [`ADR-003`](adrs/ADR-003-pure-shared-modules.md), a new ADR rather
  than an amendment to ADR-GO-02, which it refines and does not supersede.
  Two modules moved under it. `internal/shared/settings/` is now the one definition of the
  `.codefall/settings.json` format — the version, the schema id, the tracker names, the repository
  pattern, the field tables, `Validate`, and the field-level `ParseTracker`, `ValidateRepo`, and
  `ValidateProject` that a form calls while somebody is still typing. Doctor's `domain/settings.go`
  is gone; initcmd's keeps the `Settings` value object and `NewSettings`, which is where the
  combinations that make sense for a run are decided, and takes every constant and rule from the
  shared module. `Harness` stayed initcmd's, in its own file: nothing else in the project has an
  opinion about which harnesses can be set up. `internal/shared/text/` holds `FirstLine`, which both
  application layers had written identically. The two facade-level schema tests became one
  `schema_test.go` beside the format it pins, carrying every assertion either of them made — the
  reason it could not live there before was that a `domain` test cannot import `os`, and a pure
  shared module is not an inner layer. Names changed with the move, because the package name now
  carries what the prefixes used to say: `SettingsVersion` and `SettingsSchemaID` are
  `settings.Version` and `settings.SchemaID`, `ValidateSettings` is `settings.Validate`, and
  `RequiredSettingsFields` is `settings.RequiredFields`.
  Both halves of the new configuration were proven the way ADR-GO-02 requires, each compiling and
  failing `golangci-lint run`: `charm.land/lipgloss/v2` imported inside `internal/shared/settings/`
  failed the `pure-shared-modules` rule, and `internal/shared/ui` imported from
  `internal/initcmd/internal/domain/` failed the `domain-layer` rule — while that same package's
  import of `internal/shared/settings`, which is what the whole change rests on, passes.
- **Where init gets the repository, 2026-08-28.** `--issues-repo` is a flag nobody should have to
  type in the repository it names. Init asks two sources for it, in order: `gh repo view --json
  nameWithOwner`, and then `git remote get-url origin`. gh goes first because it answers with the
  repository as GitHub knows it today, which is right after a rename and for a fork whose remote
  still names the upstream; the remote goes second because it needs neither authentication nor
  network, and git is already required on every run while gh is required on none. Before the
  fallback, a machine without gh — or with gh installed and signed out — had to be told what the
  `.git/config` in front of it already said. The answer is used the same way either source produced
  it: it pre-fills the survey field when somebody is answering, and stands in for the flag when
  nobody is. A remote is only an answer when its host is `github.com` and what it points at passes
  the same `ValidateRepo` the flag passes — anything else, including an SSH host alias like
  `github.com-work` that a multi-account setup uses, is None and the flag is how the person says so.
  Only `origin` is consulted: a project whose GitHub repository is under some other remote name is
  one its owner knows better than init does.

- **Unified hooks, 2026-09-11.** `extensions/hooks/` is now the one source of truth for what init
  registers with each harness: `hooks/shared/` holds the script every guard runs
  (`codefall-block-merge-to-main.sh`, `--antigravity` selects the stdout-JSON deny contract that
  harness wants), and `hooks/<harness>/` holds the definition — `claude` and `codex` in the
  shared event shape (`PreToolUse` guard plus `bd prime --hook-json` on `SessionStart`),
  `antigravity` keyed by hook name with the guard only, and `opencode` as the plugin file that
  delegates the guard to the shared script and primes `session.created` sessions through
  `session.prompt` with `noReply: true`. Script paths resolve at the repository root two ways:
  Claude and Codex quote `$(git rev-parse --show-toplevel)`, which both harnesses run through a
  shell, and Antigravity uses the workspace-relative `./.agents/…` its own examples use — its
  command execution is not documented to expand `$(…)`, so nothing there depends on it. Either way
  the definitions carry literal commands and nothing rewrites paths.
  The extension step copies everything except those four definition directories — it is handed the
  same list the hook step reads — so `.claude/` gets `hooks/shared/` and `.agents/` gets the same,
  and a definition file lands only where the harness actually reads it. A copied script is made
  executable where it lands: the embedded tree carries no modes to copy, and a hook command names
  the script by path. The step's table
  (`hookSpecs`) holds each harness's source path, destination, and one of two formats: merge or
  copy. The merge is one recursive fold — objects in, arrays appended, scalars the destination
  already says kept — so Claude's `settings.json` keeps its permissions and Codex's `hooks.json`
  keeps its `description`, an Antigravity hook the project disabled stays disabled, and a key
  holding null says nothing the same as an absent key. Arrays
  dedupe per entry on the matcher together with the command string, the command found recursively
  because the formats keep it at different depths: the same command under another matcher still
  leaves the event unguarded, so it joins rather than counting as present. The harness's entry
  joins the project's under the same event key. OpenCode
  copies its plugin instead and skips when the bytes match; a harness with no table entry is
  skipped rather than errored. `domain.BeadsHookEvent`/`BeadsHookCommand` went away: what init
  installs is a property of the definition files now, and the format each file wants lives nowhere
  but the embedded tree. The `ExtensionFetcher` interface is renamed `ExtensionSource`: one
  gateway role for the embedded payload, fetched whole for the extension step, read one file at a
  time for the hook step.
  What an upgrade deliberately does not do is remove files the tree no longer ships. A project
  installed by the previous version keeps `.claude/hooks/hooks.json` and the un-namespaced
  `.claude/hooks/block-merge-to-main.sh`; the flat `hooks.json` was never a location Claude Code
  reads, so the leftover is inert, and the new registration is the only one that runs. Pruning
  manifest-recorded files the tree has since dropped is a separate change with its own rules —
  a manifest that means "mine to delete" is a stronger claim than one that means "mine to have
  written" — and is not made here.

- **Installing below the repository root, 2026-09-11.** `codefall init` run below the root of a
  git work tree asks, as its first question, whether to install in the working directory or at the
  root; `--location here|root` answers without asking, and a run with neither and no terminal
  fails naming the flag. At the root, and outside a work tree, there is no question. The case this
  serves is a large monorepo where one team wants codefall in its own part of the tree without
  setting it up for everyone else. Before this, a subdirectory run passed preflight, which asks only
  whether the directory is inside a work tree, installed everything under the subdirectory, and
  registered Claude and Codex guards naming the root's `.claude/` and `.agents/`, where nothing had
  landed — so every Bash call raised a hook error and the guard never ran.
  The **Unified hooks** entry's "nothing rewrites paths" no longer holds for those two: the hook
  step asks git for the install directory's path below the root (`rev-parse --show-prefix`) and
  writes it after `$(git rev-parse --show-toplevel)/` in every command that names the root. An
  install at the root has an empty prefix, so it registers exactly the command the definition ships
  and a rerun still recognises it. A prefix holding a character that keeps its meaning inside double
  quotes (`"`, `$`, backtick, backslash) is refused by preflight rather than escaped. Antigravity's
  `./.agents/…` is workspace-relative already and is unchanged; the OpenCode plugin now finds the
  guard from its own directory (`import.meta.dir`) rather than from the worktree root. Which
  directory each harness has to be started in to read a subdirectory install is that harness's own
  configuration discovery, and is not verified here for any of them.
  Beads needs no second database: `bd info` searches upward, so a subdirectory of a repository
  whose root has one reports that root database and the beads step skips, as it does anywhere else
  Beads is already initialised. A subdirectory that is the first install in its repository does get
  a database of its own, and there the run adds `--skip-hooks`. `bd init` otherwise points the
  clone's `core.hooksPath` at its own `.beads/hooks` — one setting for the whole repository, which a
  subdirectory install has no business claiming from everyone working in that clone, and which bd
  1.2.2 fills in with a path under the root even when it wrote the database below it, so the
  directory it names need not exist. Verified both ways against bd 1.2.2: without the flag a
  repository's own `core.hooksPath` is replaced by a path that does not exist, and with it the
  setting is left as it was. At the root the setting is bd's to make and the flag is not passed.

- **What the manifest asserts, 2026-09-11.** `.codefall/manifest.json` now means one thing: a run
  that finished, for the harness it names, at the version it names. It is written after the last
  step rather than in the extension step, and the gate that reports "already up to date" compares
  the harness as well as the version.
  Both halves were wrong in the same way — the gate answered from a record that claimed more than
  it knew. Written in step two, the manifest stamped the current version with the hook and
  AGENTS.md steps still to come: a run that failed at either left a project half set up and a
  record saying it was current, and the next run reported there was nothing to do. Reproduced
  against a project whose `.claude/settings.json` held `"hooks"` as a string: the run failed at the
  hook step, the rerun printed "already up to date", and the guard was never registered. Comparing
  the version alone did the same to a second harness: a project installed for `claude-code` and
  then run with `--harness antigravity` was skipped with no `.agents/` ever written, though the
  manifest had recorded the harness all along.
  The file list the manifest records is now carried out of the extension step as a local of the
  run, not a field of the use case, which every run of the process shares. A failed run leaves no
  manifest at all, so the next run repeats every step, which they are all built to tolerate — and
  the upgrade question is asked only when the version moves, not when the harness differs.
  What this does not do is record more than one harness. A project set up for two keeps the harness
  of the most recent finished run, so installing for the other one always does its work again.
  Recording a harness per install is a larger change to what the file is for, and the from/to
  comparison an upgrade reports does not need it.

- **What the hook merge calls the same entry, 2026-09-11.** The merge knew an entry by its matcher
  together with the literal command strings it ran, and appended anything else. Four things follow
  from that, and all four are fixed together because they are one question: what makes a
  registration codefall's own.
  A shipped command that changes read as an unrelated registration, so an upgrade appended the new
  one and left the old one running beside it — and no code path could ever remove it, since nothing
  recorded which entries were codefall's. The subdirectory install above makes this concrete: a
  project registered before it carries a guard naming the repository root, and the upgrade would add
  the corrected command without taking the broken one away. **An entry naming a codefall script
  now replaces the destination's entry naming that same script under the same matcher.** The
  script's file name is the identity, which is what the `codefall-` prefix is for; the rule is
  stated in `extensions/AGENTS.md`, beside the tree it governs. The alternative was recording every
  registered entry in `.codefall/manifest.json`, which would have made that file mean "mine to
  delete" — a stronger claim than "mine to have written", and one the **Unified hooks** entry had
  already set aside as its own change. It stays set aside.
  A project that primes Beads under a narrower `SessionStart` matcher had codefall's match-all entry
  appended beside it, which primed on every other session source and twice on the one the project
  chose. **A match-all entry is now covered by any entry running its commands under any matcher.**
  This restores what the pre-`623b53d` `hasBeadsHook` did, in terms that hold for any harness rather
  than for one command. A narrower incoming matcher still joins: the guard registered for `Edit`
  leaves `Bash` unguarded, and that is what the test with both matchers pins.
  An entry whose commands were only partly registered was appended whole, running the command the
  destination already had twice. **It now joins with only its unregistered handlers**, and an entry
  that keeps its command on itself rather than in a handler list joins whole or not at all, because
  there is nothing to split.
  **A destination holding an object or an array where the definition has a scalar is now reported**
  rather than quietly kept, which is what the same disagreement in the other direction already did.

- **Adding the execute bit rather than setting the mode, 2026-09-11.** A copied script was chmodded
  to `0755` on every run, which took a decision away from the project: a script tightened to its own
  user came back world-readable and world-executable at the next upgrade, with no line in the report
  to say so. `MakeExecutable` now adds execute wherever the file is already readable — `0600`
  becomes `0700`, `0644` becomes `0755` — and does nothing at all when the mode already allows it,
  so a rerun with nothing to change cannot fail on a directory that refuses `chmod`. The helper also
  stops passing `dirMode` for a file, which was the right bits under the wrong name.
  Which files get the bit does not change: every `.sh` in the tree, not only `hooks/shared/`. The
  hook commands name the guard by path, and `codefall-implement`, `codefall-specify` and
  `codefall-design` each invoke `shared/preflight.sh` by path — a script nobody can run is a skill
  that fails halfway through.
  Two tests were restored to pinning what they claim. The extension step's test now asserts the
  exclude list it hands `Fetch`, so a fetch that stopped excluding the per-harness definitions
  fails rather than silently shipping every harness's definition into every project. The refused
  merge's error table now also asserts the destination is byte-for-byte untouched, because the merge
  builds its document in place before a later key can fail it, and the error alone never said the
  file survived. Both were proven against the mutation each describes.

- **Harnesses are shared vocabulary, 2026-09-16.** `internal/shared/harness/` is now the one
  definition of which coding harnesses codefall can set up and where each one reads skills, as a
  third pure shared module. This reverses the note in **Shared modules, 2026-08-27** that `Harness`
  stayed initcmd's because nothing else in the project had an opinion about which harnesses can be
  set up: doctor is about to have one. Once a project records the harnesses it chose in
  `.codefall/settings.json`, doctor reads that field and reports on the directories it names, and
  then neither component can be the one that decides where those directories are.
  What moved is the five names, the sorted roster, and the destination directory per harness:
  `Harnesses()` and `ParseHarness` are `harness.All` and `harness.Parse`, and `extensionDestDirs` is
  `harness.SkillsDir`, an Option because a name `Parse` has already refused has no directory to
  report (ADR-GO-03). That one map is also the roster, so a harness codefall can set up is a harness
  with somewhere to install and the two cannot disagree. What stayed in initcmd is `hookSpecs` —
  which file in the embedded tree a definition comes from, and whether it is merged or copied, is how
  init registers a hook rather than what a harness is. Claude Code's hook destination is now the
  literal `.claude/settings.json` its three siblings already used, rather than being composed from
  the skills directory that moved.
  Nothing a user can see changes here: `--harness` still defaults to `claude-code`, and a run still
  installs for exactly one harness. This is the first of four changes that together let a project
  choose several, and it lands on its own so the move is reviewable without the behaviour change on
  top of it.
  Both halves of the new module's configuration were proven the way ADR-GO-02 requires. A
  `charm.land/lipgloss/v2` import in `internal/shared/harness/` compiled and failed
  `golangci-lint run` on the `pure-shared-modules` rule, and the same run left a deliberate
  `harness` import from `internal/initcmd/internal/domain/` unreported, which is what proves the
  `domain-layer` allow entry names the module. The `application-layer` entry needs no throwaway
  proof: the extension and hook steps import the module, and lint passes.

- **A run installs for a set of harnesses, 2026-09-16.** `Request.Harness` is `Request.Harnesses`,
  and the extension and hook steps each do their work once per harness the run is for. This
  supersedes the closing note of **What the manifest asserts, 2026-09-11**, which set recording a
  harness per install aside as a larger change to what the file is for. This is that change.
  `.codefall/manifest.json` now holds an entry per harness — the version that installed it and the
  files it wrote — and a run updates the entries for the harnesses it installed for while leaving
  every other entry as it was. A project set up for two keeps both records, where the file naming one
  harness lost the first record as soon as the second install finished, and the next run for that
  first harness repeated work it had already done. The recorded paths are relative to the directory
  init installed in rather than to the harness's own skills directory: four of the five harnesses
  read `.agents/`, so a bare `skills/…` would not say which directory it landed in.
  Every step reads the set through one function that sorts it and drops repeats, so the order a flag
  or a survey happened to collect them in cannot change what a step does or what it reports. The
  extension step copies once per directory rather than once per harness, because four of them share
  one, and every harness that reads a directory records the files in it. The hook step registers with
  each harness in turn and folds the outcomes: Done when any registration changed something, with
  every harness's own sentence in the detail. A run for one harness reports exactly what it reported
  before, which is what keeps this change invisible. The `CLAUDE.md` pointer is written whenever
  Claude Code is among the harnesses rather than when it is the harness. A run for no harness is
  refused by preflight, where nothing has been touched yet, rather than by six steps in turn
  reporting they had nothing to do.
  The no-op gate compares per harness: a rerun is a no-op when every harness it is for is recorded at
  this binary's version, and the upgrade question is asked only when one of them is recorded at a
  different version — a harness with no record at all is work to do rather than an upgrade.
  Nothing a user can see changes yet, because presentation still passes the one harness `--harness`
  names and that flag still defaults to `claude-code`. Choosing several is the next change in the
  stack. A manifest written before this one decodes to an empty record, so the next run repeats every
  step, which they are all built to tolerate; no project has a manifest yet, so nothing is migrated.

- **The project says which harnesses it uses, 2026-09-16.** `.codefall/settings.json` records a
  required `harnesses` array, `init` asks which harnesses to set up, and `--harness` no longer
  defaults to `claude-code`. The default was the whole of the old decision: a pflag carrying one
  cannot be told apart from one the user typed, so every run that did not pass the flag installed for
  Claude Code silently, and the survey had no harness question at all. Which harnesses a project uses
  is not something codefall can work out — four of the five share one directory, and codefall writes
  those directories itself — so it is asked, and the answer is recorded.
  The field lives in the shared settings module beside the tracker, because both components need it:
  init writes it and doctor is about to report on it (ADR-003). The validator refuses an empty array
  rather than reading it as "none", and refuses a name codefall cannot set up; the schema says the
  same two things with `minItems` and an enum, and the schema test holds the two definitions equal.
  This is also `internal/shared/harness/`'s first consumer outside initcmd: `settings` imports it to
  validate the names, which is the pure-module-importing-a-pure-module case ADR-003 allows and the
  fourth `.golangci.yml` entry permits.
  The survey asks for the harnesses first, as a multi-select with nothing selected and at least one
  answer required. Nothing is preselected on purpose: a preselected option is the same decision made
  on someone's behalf that the flag's default was. A scripted run passes `--harness`, repeated or
  comma-separated, and a run with no terminal and no flag fails naming it, which is the rule every
  other prompted value already follows (ADR-002).
  A rerun does not ask again, because the harnesses are in the settings and init reads them back — so
  the flag is needed the first time, or to add one. Settings that record none, which is what a file
  written before the field existed looks like, are refused with the flag named rather than filled in
  with a guess.
  This breaks twice over: a settings file without `harnesses` fails doctor's completeness check until
  init is run again, and a scripted run that relied on the flag's default now fails naming the flag.
  `codefall create` inherits the second, because it adopts init's flags. No project has a settings
  file yet, so nothing is migrated.

- **Doctor reports on the harnesses the settings name, 2026-09-16.** A fourth category, one check:
  codefall's extension is installed for every harness `.codefall/settings.json` records. It fails
  rather than warns, because a harness the project chose and codefall was never run for has no skills
  and no hooks there — every codefall verb is missing in a harness somebody is using — and the remedy
  is `codefall init`.
  What it stats is `hooks/shared/` under each harness's own skills directory, a path the shared
  harness module names and the initcmd facade test pins against the real embedded tree. Nothing but
  codefall writes that directory, where `.claude/` and `.agents/` exist in plenty of projects that
  have never run codefall — and `.agents/` is read by four of the five harnesses, so its presence
  identifies none of them. The check is deliberately not keyed to a skill's name: the skills are
  still being renamed, and a check that broke on a rename would fail on projects that are set up
  correctly.
  It reads the settings itself rather than taking them from the settings group, and runs only when
  that group found the file complete: settings doctor has already complained about say nothing about
  which harnesses were chosen, and a second complaint about the same file would be noise. A skipped
  check is absent from the report, which is what every other prerequisite failure already does. No
  presentation change was needed — `Sections()` groups by first appearance, so a new category reports
  itself.
  What this entry did not do is warn about a harness codefall finds installed that the settings do
  not name. That needs doctor to read `.codefall/manifest.json`, which means promoting the manifest
  format to a shared module, and codefall's stance is that it never removes what it wrote, so the
  remedy is somebody's to carry out by hand. **Doctor reports an install the settings dropped,
  2026-09-16** below is that change.

- **Doctor reports an install the settings dropped, 2026-09-16.** A second check in the Harnesses
  category: the manifest records an install for a harness `.codefall/settings.json` no longer names.
  A project set up for two harnesses that later drops one keeps every file codefall wrote for it,
  because codefall only ever writes what it owns and never deletes — so the skills for a dropped
  harness stay where an agent reading that directory will find them, and the hook codefall registered
  for it still runs.
  `internal/shared/manifest/` is now the one definition of the `.codefall/manifest.json` format, a
  fourth pure shared module, for the reason the settings format is one: initcmd writes that file and
  doctor reads it, and a file initcmd wrote that doctor could not read would be the worst bug in
  either (ADR-003). initcmd's private `manifest` and `harnessInstall` structs and its
  `domain.ManifestName` are gone; `Decode`, `Encode`, `Recorded` and `Versions` belong to the format,
  and `Installation` stays initcmd's because what the upgrade gate compares is initcmd's business. The
  format itself is unchanged, so no project's file needs anything done to it.
  The check warns rather than fails, because nothing stops working. Its remedy points at the manifest
  rather than naming a directory to delete: the manifest is what records which files codefall wrote
  for that harness, and harnesses share directories — four of the five read `.agents/` — so the
  directory a dropped harness read may still be another's. Which of those files are safe to remove is
  the reader's judgement, not doctor's.
  A manifest that is missing, unreadable, or no longer a manifest records no install that could be
  left over, so the check is absent from the report rather than complaining a second time: doctor has
  no check for the manifest's own shape, the install check has already reported whatever is missing on
  disk, and init fails on a file it cannot read the next time it writes one.
  The module's four `.golangci.yml` entries were proven the way ADR-GO-02 requires. A
  `charm.land/lipgloss/v2` import in `internal/shared/manifest/` compiled and failed
  `golangci-lint run` on the `pure-shared-modules` rule, and the same run left a deliberate `manifest`
  import from `internal/initcmd/internal/domain/` unreported. That second proof matters here in a way
  it did not for `harness`: no `domain/` package imports the manifest format, so nothing else would
  have exercised the entry.
- **Local environment: equip and refresh, 2026-09-16.** Pulling `main` before starting work has
  consequences the pull itself does not perform — a migration the local database needs, a
  dependency to install, code to regenerate, a container to rebuild — and a teammate who does not
  read diffs has no way to know which. A skill written for one project can close the gap because
  it knows that project's tools; codefall serves many project shapes and needs a version that
  knows none of them.
  The job splits in two. Bringing the **checkout** current is generic and codefall owns it.
  Bringing the **environment** current is project-specific and the project owns it, as two plain
  scripts declared under a `local` block in `.codefall/settings.json`: `start` brings the services
  up, `update` makes the environment match the checkout. Both are idempotent and cheap when nothing
  changed, so the answer to "bring the project up to date?" is always yes, and both are runnable by
  hand, by CI, and by a harness without the extension. Codefall never generates them at run time;
  a script re-derived by a model on every run varies between runs and cannot be run by anyone else.
  **`codefall-equip`** builds and rebuilds them. Every run does the same thing — read the repo, read
  the scripts if they exist, propose the draft or the revision, confirm, write, record the entry
  points — so there is no one-time operation and the verb is not named like one. It is invoked
  explicitly on adoption, and followed as a reference procedure by `codefall-scaffold` at code
  depth and by `codefall-implement` when a task introduces infrastructure, a dependency, a
  migration, or generated code. Its `SKILL.md` is the only copy of the procedure; the other verbs
  read `../codefall-equip/SKILL.md` the way graft reads scaffold's templates, and no skill invokes
  another through the harness, so `disable-model-invocation: true` holds everywhere.
  **`codefall-refresh`** runs them: start what is down, run `update`, record the stamp, and turn a
  failure into a sentence — "the database is not running, start Docker and I'll retry." When
  nothing is declared it names `equip` and stops, the same shape as preflight naming `bd init`. It
  never drafts: a verb that runs daily and also does one-time inference is the overload this design
  spent the most turns removing.
  **The check is frequent and read-only; the action runs at boundaries.** `shared/preflight.sh`
  fetches and reports commits behind the default branch, a dirty tree, and whether the stamp
  matches `HEAD`, and every verb reports what it found. A pull moves the working tree under
  whatever the session is doing, so no hook ever pulls; a `SessionStart` notice is free because the
  slot already exists for `bd prime`. The **stamp** is the commit at which `update` last exited
  clean, written by `refresh` and not by the script, in a machine-local git-ignored file under
  `.codefall/` — per working directory, so each worktree has its own. A stale stamp always means
  run it; a hand run of the script leaves the stamp behind and costs one idempotent re-run.
  **The scripts stay current at the point of introduction**, the same rule as documentation:
  `design` names the change in the task when a bead's predicted file scope touches a compose file,
  a migrations directory, a lockfile, or a codegen config; `implement` counts it toward done in the
  same PR; `review` carries a lens for work that skipped design. `init` writes the generic rule
  into `AGENTS.md` through the same marker mechanism as the Beads section, so an already-equipped
  project gets it at the next `codefall init`. On an existing project, `init`'s report and `doctor`
  both name `equip` as owed work so the adopter drafts the scripts in the adoption PR and the next
  teammate gets a run, not an interview.
  One thing named and left to the project: implement's workers live in worktrees, but the local
  database is usually shared across every checkout on the machine, so a migration applied from a
  feature branch leaves the primary checkout's environment ahead of its code. `update` brings the
  environment level with the checkout it runs in; per-branch databases are the project's call.
  Alternatives seen and not taken. A shared procedure file under `extensions/shared/`, followed by
  three verbs: in this repo that is the same file as a skill minus the slash command, and the
  adopter needs the slash command. A one-time onboarding verb (`codefall-onboard`) that drafts and
  `refresh` that runs: withdrawn once implement became a caller, because first draft and revision
  are one procedure. Repurposing `codefall-graft`: its mechanics are hash comparison against
  templates the extension ships, the scripts have no template behind them, and its "never chained
  into" rule would have to go. `refresh` drafting on its own first run: the one case where a
  non-technical teammate sees the drafting interview. Names rejected: `sync` (git, `bd dolt push`),
  `update-local` and `update` (collide with `init`'s upgrade and with graft, which also bring
  something current), `catch-up`, `provision`. `equip` because the repository is being equipped
  with the tools it needs to run; `refresh` because nothing else in codefall refreshes anything,
  and it describes the routine whether or not anything changed.
  Lands as a stack of eight PRs, this record first; the order is in [`PLAN.md`](PLAN.md). The contract with projects —
  the `local` block, the two script names, idempotency, the stamp — is a breaking-change surface
  once any project declares it, and is recorded as
  [`ADR-005`](adrs/ADR-005-local-environment-scripts.md).

- **The local block and doctor's fifth category, 2026-09-16.** The first PR of the ADR-005 stack:
  `.codefall/settings.json` gains an optional `local` block with two required string fields,
  `start` and `update`, and `codefall doctor` gains a **Local environment** category with two
  checks. The block is optional at the top level and complete when present, the same rule as the
  review block, so every project set up before it existed is still valid settings. The shared
  settings module carries the field table, `RequiredLocalFields`, and `LocalCommands`, which reads
  the two commands out of a document and answers None for any block `Validate` would reject —
  a half-declared block is not a declaration. `Harnesses` joined it for the same reason: doctor's
  harnesses check was decoding the file into a struct of its own, and a second reader of the same
  file should read it through the format module rather than name the field again.
  Fixing the double report along the way: a block the top level had already called "not an object"
  was then looked inside, which said "must be an object" a second time. The review block had this
  latent since it landed, untested; both are now reported once, and the test pins it for both.
  The first check, `local-declared`, **warns** when the block is absent, because nothing else stops
  working without it — what is missing is refresh, and the remedy names `equip`, the verb that
  fills the block in. The second, `local-runnable`, **fails** when the program a declared command
  runs cannot be found: the project declared it and refresh will run it, so a program that is not
  there is a declaration nothing can act on. The program is the command's first word after any
  leading `VAR=value`; a word carrying a slash is looked for in the project, a bare word on `PATH`.
  Doctor never runs either command. Both fields usually name the same script, so a missing program
  is reported once with every field that names it beside it, rather than once per field. Doctor's
  file-system gateway gained `Exists` for the path case; the shared module already had it.
  The category sits between Harnesses and Beads: the first three are about the project and the
  last two are about tools on the machine.

- **Init writes the Local environment section, 2026-09-16.** The second code PR of the ADR-005
  stack. `codefall init`'s agents step now writes two marked sections into `AGENTS.md` rather
  than one: the Beads section it already wrote, and a **Local environment** section that tells an
  agent to run `refresh` before starting new work and rather than pulling by hand, to change the
  `start` and `update` scripts in the same pull request as the change that makes them stale, and to
  run `equip` when no `local` block is declared. The words live in
  `internal/initcmd/internal/domain/local_section.md`, embedded beside the Beads section for the
  same reason. The section has markers of its own, `<!-- BEGIN CODEFALL LOCAL -->` and
  `<!-- END CODEFALL LOCAL -->`, rather than widening the Beads pair: a project set up before this
  section existed has the Beads markers and nothing else, and a widened pair would never be found
  in that file, so init would append a second copy of the Beads words for ever. With its own pair,
  the next `codefall init` on such a project reports "added the Local environment section to
  AGENTS.md" and leaves the Beads section byte for byte — which is how the rule reaches every
  project without a scaffold, and the whole reason the marker mechanism was chosen for it.
  The step reads the file once and writes it once however many sections change, and a section that
  is not there yet goes at the end, after the project's own words, never beside the section it
  belongs with: the step does not move what somebody else wrote. An unclosed marker for either
  section stops the run before anything is written, so a file with one good section and one broken
  one comes back untouched. The step's title is now "Writing codefall's sections to AGENTS.md" and
  its skip reads "codefall's sections in AGENTS.md are current"; the step ID is unchanged.
  Init's closing line still says "Next: codefall doctor", and doctor is what names `equip` when
  nothing is declared. Init could only say so itself by reading the settings it has just written,
  which is a use-case method for one sentence; the section it writes names `equip` instead, and
  doctor is one command away.

- **Preflight reports the checkout and the stamp, 2026-09-16.** The third code PR of the ADR-005
  stack. `shared/preflight.sh` now opens with a checkout report before the Beads precondition:
  the branch, whether the tree is dirty, a fetch, the default branch, commits behind and ahead of
  it, whether settings declare a `local` block, the refresh stamp, and the stamp against `HEAD`.
  Nothing in it changes the exit code — the three verbs that run preflight read the lines, say what
  they found, and offer `/codefall-refresh`; `refresh=undeclared` names `/codefall-equip` instead.
  The fetch runs with `GIT_TERMINAL_PROMPT=0` and ssh in batch mode, because a skill runs this with
  nobody at the keyboard to answer a credential prompt, and a fetch that fails is reported as
  `fetch=failed` rather than stopping anything. The default branch is what `origin/HEAD` names,
  and `main` or `master` when that ref is missing, as it is in a remote added by hand. Whether the
  `local` block is declared is read with jq when jq is there; without it, a `local` key anywhere in
  the file counts, and doctor is the check that reads the shape properly.
  The **stamp** is `.codefall/refresh.stamp`: one line, the commit `update` last exited clean at,
  written by refresh and read here. `refresh=current` means the stamp matches `HEAD`; anything
  else, while a block is declared, is `stale`. It is a per-machine file, so `codefall init`'s
  ignore step now writes two entries rather than one — the `.ignore` line for review findings it
  already wrote, and `.gitignore` gains the stamp — and doctor's Settings category gains a sixth
  check that warns when `.gitignore` does not name it. Committed, the stamp would tell every other
  clone it was current at a commit it never refreshed at, which is the one way the design can lie.
  The skill additions are three sentences each, in the step that already runs preflight, and
  `codefall-specify` sits at 4,780 tokens against the 5,000 guideline afterwards.

- **The equip skill, 2026-09-16.** The fourth code PR of the ADR-005 stack, and the verb that
  builds and rebuilds the local scripts. `extensions/skills/codefall-equip/` holds the `SKILL.md`,
  a `reference/signals.md` with the entry points a project may already have, the signals that say
  which tools its environment needs, what each maps to in `start` and `update`, and the commands
  that fail the contract; a `templates/local.sh` for a project with no task runner idiom of its
  own; and a `NOTES.md` with the lineage. The skill's `SKILL.md` is the one copy of the procedure:
  a **When another verb follows this skill** section says what scaffold does at code depth and
  what implement does on a task that introduces a tool, and neither invokes it through the
  harness, so `disable-model-invocation: true` holds.
  The template is equip's rather than graft's. `skills/AGENTS.md` routes a template that becomes
  the project's document through graft, with provenance; that rule is about documents graft
  compares against a template the extension still ships. The script has no template behind it once
  drafted — it is filled from the project's signals, and the next change to it is a revision by
  this verb — so graft would be a second owner of a file equip already rebuilds. No lineage row,
  because lineage records renames of scaffold's templates.
  Two things the skill states as rules rather than leaving to judgement. **Never destructive**: a
  reset is not idempotent, and "bring the project up to date?" is only always-yes while it never
  costs data, so a candidate that drops or deletes is reported and never declared. **Proving is
  offered**: `start` brings real services up on the user's machine, the one thing here that
  reaches outside the repository, so it is a yes-or-no, and the proof is `update` twice with the
  second exit `0` and quick.

- **The refresh skill, 2026-09-16.** The fifth code PR of the ADR-005 stack, and the verb a
  teammate runs. `extensions/skills/codefall-refresh/` holds the `SKILL.md`, a
  `reference/failures.md` mapping the failures `start` and `update` produce most often to what
  each means and what to say, and a `NOTES.md` with the lineage.
  The checkout is moved in exactly one case — default branch, clean tree, and `origin/<default>`
  is a fast-forward — with `git pull --ff-only`, which cannot lose anything and cannot conflict.
  Every other state is reported and left alone: a diverged default branch, a dirty tree, a feature
  branch, a detached HEAD, a failed fetch. Rebasing a feature branch was rejected because a
  conflict inside the verb a teammate runs to get going is the opposite of the point, and stashing
  was rejected because a stash is state nobody asked for in a stack other sessions share. The
  environment is brought level with the checkout it finds whatever the row, because that is the
  half a hand pull leaves undone.
  `start` runs always: cheap when everything is up, and `update` assumes it ran. `update` runs
  when the stamp does not match `HEAD` or the user asks; a matching stamp is the skip. The stamp
  is written after a clean `update` and never otherwise, and only by this verb: written before, a
  failed `update` would leave a record claiming an environment that does not exist. Refresh checks
  the stamp is git-ignored with `git check-ignore` and names `codefall init` when it is not; it
  never adds the entry, which would make it a second owner of init's line.
  A failure is three things in one paragraph — what failed, quoted in one line; what it means;
  what to do — and the failures reference sorts each into the environment's (run refresh again
  once fixed), the script's (`codefall-equip`, since refresh never edits a script), or the
  checkout's (a lockfile out of step with its manifest is the branch's problem, not the machine's).
  The README gains a **Local environment** section covering both verbs. The `SessionStart` notice
  the ADR mentions is not in this stack; the slot exists and a notice can join it later.

- **The scripts stay current at the point of introduction, 2026-09-16.** The sixth code PR of the
  ADR-005 stack, and the rule that keeps the contract from rotting. Three verbs carry it, each at
  the moment it can act. `codefall-design` adds a criterion to any task whose predicted files
  include a compose file, a migrations directory, a lockfile, a codegen config, or an
  `.env.example`: the declared `start` and `update` were changed for it. `codefall-implement`
  counts that change toward done, beside tests, and its worker prompt tells the worker to follow
  `codefall-equip`'s *When another verb follows this skill* section — the smallest revision, never
  destructive — in the same branch. `codefall-review` gains an eleventh code lens, `local`, in
  group 3 with the other convention lenses: it looks at the diff's shape rather than its code, and
  its finding is a change of that shape with nothing changed under the declared commands, or a
  change under them that drops or resets. The lens joins the closed enum in `findings.schema.json`,
  since a lens name that does not validate is a lens that never runs.
  Why three places rather than one: design is where a task's file scope is predicted, so it is the
  earliest moment the need is visible; implement is where the work happens and the only place a
  worker reads; review is the backstop for work that came through neither. The same sentence in
  the `AGENTS.md` section init writes covers an ad hoc session that used none of the verbs.

- **Scaffold equips at code depth, 2026-09-16.** The last PR of the ADR-005 stack. Either code
  tier of `codefall-scaffold` now writes the `start` and `update` scripts and proves them with the
  rest of what it emitted, following `codefall-equip`'s *When another verb follows this skill*
  section: nothing exists to search for, so the draft comes from the manifest and lockfile the
  tier wrote and the task runner if the profile added one. `start` exits `0` with nothing to bring
  up, because scaffold decides how a project is built and never what services it uses, and the
  first task that adds a service revises it under the point-of-introduction rule. Each profile's
  depth notes say what `update` does for its language — `go mod download`, the package manager's
  frozen install — and where a `Makefile` exists the scripts are two targets there.
  The declaration goes into `.codefall/settings.json` when the file exists. `codefall create` runs
  init before anything else, so it usually does; when a scaffold runs in a directory init has not
  seen, the scripts are written and the declaration is reported as owed once init has run, rather
  than scaffold writing a settings file that is init's. Docs-only output writes no scripts and
  names `codefall-equip` as owed, beside boundary enforcement.
  The stack is eight PRs counting the record that opened it, not seven; the first entry said
  seven, and is corrected there rather than rewritten around.

- **The install layout, 2026-09-17.** Recorded as ADR-006; the implementation is the next pull
  request of this stack. The problem is that the extension step copies the embedded tree into every
  skills directory a chosen harness reads, and there are two of them — `.claude/` for Claude Code,
  `.agents/` for the other four — so a project on Claude Code plus anything else holds the tree
  twice: 64 files under `skills/` at about 375 KB, plus seven files at about 28 KB that no harness
  looks for by convention.
  Three layouts were seen. **One real copy in `.agents/` with `.claude/` linking into it** is the
  smallest change and bets on one harness following a symlinked skills directory. **One real copy
  in `.codefall/` with every harness directory linking into it** removes every duplicate byte and
  makes that bet against every harness at once, including harnesses codefall does not support yet.
  **`.codefall/` holding what is reached by a path codefall writes, with the skills still copied per
  skills directory** was taken: it depends on no harness following a link, so a harness added later
  cannot break it, and the duplication it leaves is bounded at two copies of the skills because
  every harness but Claude Code shares `.agents/`.
  Found on the way and not deciding: the Claude Code documentation does describe symlinking a skill
  into a skills directory, so option (a) was supported rather than a guess. It was still refused,
  because what the docs say about Claude Code says nothing about Codex, OpenCode, Muse,
  Antigravity, or the next one, and a layout that works only while each of them behaves is a layout
  with a failure mode — no skills found — that reads to a user as codefall not being installed.
  Also found: symlinks were available. `.goreleaser.yml` builds `darwin` and `linux` only, so
  Windows is not a release target and none of the usual reasons to refuse links applied here.
  Two things land with the layout. **The maintainer documents are installed nowhere** — `AGENTS.md`,
  `skills/AGENTS.md`, `README.md`, `docs/ROADMAP.md`, and every `NOTES.md`. They are written for
  someone working on codefall, no skill or script names one, and a project that uses codefall has no
  reader for them. **There is no automatic clean-up.** Init writes the new layout and re-registers
  its hooks; codefall deletes only what it can prove it owns, and the old copy sits in directories
  that hold the project's own files, so the by-hand list goes in the pull request description.
  One thing the implementation has to settle that this record does not: doctor's per-harness install
  check stats `<skills dir>/hooks/shared` today, and under the new layout that directory is not
  written per harness at all. The evidence has to become something still per harness — the files the
  manifest records for that harness, or the skills directory — and the decision-log entry *Doctor
  reports on the harnesses the settings name* is where the constraints on that check were set.

- **Installing the layout, 2026-09-17.** ADR-006 built. The extension step no longer mirrors the
  tree: it copies three named subtrees, `skills/` into each chosen harness's skills directory and
  `hooks/shared/` and `shared/` into `.codefall/`, each file keeping the path it has in the tree.
  Naming what is copied, rather than excluding what is not, is what leaves the per-harness hook
  definitions behind — the exclude list that used to do that job is gone, and a subtree nobody names
  is a subtree nobody installs. The two maintainer documents that sit *inside* `skills/` still need
  excluding: `skills/AGENTS.md` by path, and `NOTES.md` by file name, because there is one beside
  every skill. Both stay in the embedded tree and are left behind at copy time, since the facade test
  reads that tree whole and a tree that stopped carrying them would make the exclusion silently stop
  excluding anything.
  **The once-only files are recorded as their own manifest entry**, `shared`, beside `harnesses` and
  of the same shape: the version that wrote them and the paths, each prefixed with `.codefall/` so it
  still says which directory it landed in. Recording them inside every harness's entry was the
  alternative, and it would have made the record disagree with itself — four harnesses share
  `.agents/` and all five share `.codefall/`, so each entry would claim to have written files the
  others wrote too. A run replaces that entry rather than merging into it, because every run writes
  the directory whole.
  **Doctor's install check now reads the manifest's files for each harness and stats them.**
  `harness.SharedHooksDir` and `SharedHooksPath` are gone: neither described anything once the
  scripts stopped landing per harness, and the module is back to being the names and the two skills
  directories. The recorded files are the per-harness evidence the ADR left to this pull request to
  choose, and reading them is also what keeps the check clear of a skill's name — the names come out
  of the file the last run wrote rather than out of the check, so a rename moves both at once. Two
  consequences were taken deliberately: a half-written install reads as not installed, which is what
  `codefall init` repairs either way, and a manifest that cannot be read reports every chosen harness
  as missing, with the same remedy, because init rewrites the file it could not read. The `shared`
  entry is recorded and nothing reads it yet; what it is for is the by-hand clean-up the layout
  leaves, and a project that wants to know what codefall put in `.codefall/` can now be told.
  The hook definitions all name `.codefall/hooks/shared/codefall-block-merge-to-main.sh`. The forms
  did not change with the destination — Claude Code and Codex still quote
  `$(git rev-parse --show-toplevel)`, Antigravity still uses its workspace-relative `./…`, and the
  subdirectory prefix still goes in after the root expression — and the OpenCode plugin's climb from
  `import.meta.dir` is the same two levels it always was, because `.opencode/plugins/` and the new
  destination are both directly below the install directory. Only the directory name moved.
  The twenty-one `../../shared/…` references became `../../../.codefall/shared/…`, one `../` deeper
  again from a supporting file, and `extensions/scripts/skill-health.sh` resolves anything holding
  `/.codefall/` under `extensions/` instead of relative to the skill. That rewrite is what the
  strict run of that script proves; the facade test proves the other half, walking the real embedded
  tree to check every such reference names a file that is in `shared/` and that no skill still uses
  the old path. What is not proven mechanically is the resolution itself — that
  `../../../.codefall/shared/x` from `.claude/skills/<verb>/` is the file init wrote — because no
  test installs into a directory and reads back out of it. The path is pinned in three places that
  would have to disagree for it to be wrong.
  No clean-up, as ADR-006 says: the pull request description lists what an earlier install wrote
  under `.claude/` and `.agents/` that this one does not.

- **The testing decisions, 2026-09-17.** Recorded as ADR-007; the implementation follows in the next
  five pull requests of this stack — the `test` block and init's tree, the `codefall-test` verb,
  equip's widened scope, the rules in design and implement, and the session-start notice. The gap is
  that codefall says where an expectation is written and never what verifies the wired product, and
  the thing worth writing down is not a procedure but a rule about where an expectation may come
  from, since a test written from the code certifies the code's bugs as readily as its behaviour.
  The design is taken from `demo-flights`, ADR 0011 and its `testing/CLAUDE.md`, written for that
  project's backfill of a shipped flight-booking application. Adopted as it stands: the case file as
  the one home for a case's inputs, prompts, and expectations; the file path as the identifier with
  no registry; sibling pairing checked both ways; two modalities and no `manual` one; the two
  agentic verdict vocabularies and the per-step attempt counts; the anomaly sweep; no mocking at any
  layer; an unforceable state dropped as a criterion and recorded; and the triage classes, including
  agent variance as its own class rather than flake, because the nondeterminism is in the product.
  Left behind, all of it project knowledge rather than contract: the Sabre CERT notes about which
  routes carry which inventory, the stranded-booking ledger, the npm aliases, and the TypeScript
  loader the case files are read through. The shape those take here is a scoped `AGENTS.md` under
  the testing root that the project fills in — S1, **what a program reads is in settings, what an
  agent reads is in `<root>/AGENTS.md`** — and a runner the project declares.
  Three things changed on the way across. **GitHub issues stop being the source of criteria**: the
  model used them because an issue was the only record that predated the code, and codefall has
  specs with numbered criteria, so a project needs no issue tracker to write a case. **The spec's
  criteria became the floor rather than the whole list**, which was the QA-expansion concern:
  pinning a case to the spec alone makes the spec the ceiling too, and boundaries, negative paths,
  and error handling are the work, so a criterion beyond the spec is marked `derived`, cites the
  requirement it elaborates, and says in one line what it adds. A gap that turns up goes back to
  `codefall-specify` rather than being settled in the case, which append-only numbering makes safe.
  **Agentic run reports are committed** under `.codefall/tests/` beside the review findings, which
  was Plan B against a Plan A that ignored everything a run produced; split by kind is what it
  bought — counted variance across runs in prose that is cheap to keep, with the runner output,
  traces, HTML reports, and run-scoped accounts still ignored under `<root>/.artifacts/`.
  Alternatives seen and not taken. **Runner names in `<root>/AGENTS.md` with everything else** —
  amended to settings as S2, because the check scripts and doctor are programs and would be parsing
  prose; the commands stayed prose, so the split by reader survives with one exception it explains.
  **A new verb for test setup** rather than widening `codefall-equip`: the narrowing to the `local`
  block was only ever in equip's own `SKILL.md`, ADR-005 does not restrict it, and a project equips
  once. **Setup inside the task's pull request** that first needs a case: refused, a task's PR that
  also installs a test runner is two changes in one review, and the cost taken instead is that a
  bead can stop with `codefall-equip` named. **`codefall-implement` deciding modality**, which is
  where it sat first: moved to `codefall-design`, because the derived criteria need a sign-off and
  the task plan is where the user already approves one, and the bead's criteria are then the signal
  implement reads to know a case is owed. **A static registry of drivers**: refused, the agent reads
  its own tool list and names what it found, and one live call proves it before the run depends on
  it. And the hook: "backup" was a misreading of what the session-start notice is for — it is an
  early notice and never a conditional gate, so it and every verb's own preflight run both always
  run.
  Two things the implementation settles that the record does not. Whether a committed run report is
  Markdown only, as the model's were, or Markdown beside a JSON record with a schema the way
  `codefall-review` writes its findings — the JSON would make variance counts mechanical. And how
  the `CODEFALL TESTING` section names a configurable directory when the two sections init already
  writes are static embedded text: either the body is filled from settings, or it refers to the
  `test` block without naming the path.

- **The test block and init's testing tree, 2026-09-17.** The first code pull request of the ADR-007
  stack: `.codefall/settings.json` gains an optional `test` block, `codefall init` gains a step that
  declares the testing root and makes the tree under it, and `codefall doctor` gains a **Testing**
  category with three checks. The block is optional at the top level and complete when present, the
  same rule the review and local blocks follow, so every project set up before it existed is still
  valid settings. `dir` is required once the block is there and is held to a pattern the schema and
  the validator share: path segments of ordinary file-name characters, each beginning with one that
  is not a dot, which makes every root relative and leaves no way to write `..` as a segment, so a
  declared root cannot climb out of the project that declared it. `runners` is optional and may be
  empty, because a project declares where its cases go before anything is installed to run them;
  it is validated against the enum `playwright`, `go-test`, with no duplicates. `TestDeclaration`
  reads the block and answers None for anything `Validate` would reject, as `LocalCommands` does.
  **Init asks for the root and never moves one.** The survey asks last, with `testing` as the
  starting value rather than a silent fallback; `--test-dir` answers for a script, and a first run
  with no terminal and no flag fails naming the flag, as `--harness` and `--tracker` already do. A
  rerun reads the root back out of the settings the way the harnesses are read back, and a settled
  project that declares none is not surveyed at all — the use case takes the format's own default,
  which is the only place a root is ever inferred. The no-op gate gained one condition for the same
  reason: an install current in every other way is still work while the root is undeclared, because
  doctor's remedy for that is this command and the command has to do something.
  **The declaration is spliced into the settings text rather than encoded with the document.** Most
  projects will get their block on a rerun, over a file the settings step skips, and decoding that
  file and encoding it again would reorder every key and drop whatever the project or
  `codefall-equip` had added to it. The splice puts the block after the last member of the top-level
  object and leaves every other byte where it was. A block that is already there is left exactly as
  it is, runners included. The alternative — writing it in the settings step alongside the tracker —
  was rejected for leaving a settled project no way to declare a root short of `--force`, which
  rewrites the whole file.
  **The step is sixth, between the agents step and the ignore step.** It sits beside the agents step
  because the two write the same pair of documents under the same rule, an `AGENTS.md` and the
  `CLAUDE.md` that points at it, and it has to precede the ignore step, which keeps the root's run
  output out of the repository and cannot name a root before one is declared. The tree is `<root>/`,
  `<root>/test-cases/`, and skeleton `AGENTS.md` and `README.md` files embedded in the domain beside
  the section markdown; the `CLAUDE.md` pointer is the same line the project root gets and only for
  Claude Code. Each file is written only when it is missing and never rewritten, so the report names
  the files it wrote and the directories are made whatever it finds — `MkdirAll` on a directory that
  is there does nothing, and initcmd's file-system gateway has no cheaper way to ask.
  **The files the step creates are recorded in no manifest.** The `shared` entry is what one run
  wrote into `.codefall/` and may replace; these are the project's documents from the moment they
  exist, and recording them would invite a later clean-up to delete somebody's own `AGENTS.md`. What
  records the tree is the `test` block, and `test-dir-exists` is the check that reads it.
  **The `CODEFALL TESTING` section fills a placeholder from the declared root**, which is the
  question ADR-007 left open. The two sections beside it are static text; this one names a path the
  project chose, so the embedded markdown carries `{{TESTING_ROOT}}` and the domain substitutes it.
  The alternative was a section naming the `test` block instead of the path, and that leaves every
  reader of `AGENTS.md` a lookup to perform before it can act — and the reader is an agent reading
  one file for its rules. Otherwise the section is handled exactly as the other two: its own marker
  pair, replaced between the markers, appended at the end of a file that has no markers, and an
  unclosed marker stops the run before anything is written.
  **The ignore step writes four entries rather than two**, `.codefall/tests/` in `.ignore` beside the
  review findings and `<root>/.artifacts/` in `.gitignore` beside the refresh stamp. It now reads and
  writes each file once however many entries it is missing, which is what keeps a project set up
  before the second entry existed from being told twice about one file. Doctor's two ignore checks
  became a table of three, the third being `tests-ignored`: the two were already the same function
  written twice, and each entry keeps its own check ID, title, and remedy rather than widening
  `reviews-ignored` to mean something its name does not say.
  **Doctor's Testing category sits between Local environment and Beads**, where the split is between
  what the project declares and what is on the machine. `test-declared` warns when there is no block,
  with `codefall init`; `test-equipped` warns when no runner is declared, with `/codefall-equip`;
  `test-dir-exists` fails when the declared directory is not there, because the project declared it
  and every verb that writes or runs a case looks for it. A project with no declaration skips the two
  checks below it, which have nothing to ask about until there is a root.

- **Equip sets the test harness up, 2026-09-17.** The third code pull request of the ADR-007 stack.
  `codefall-equip` now equips two things: the local scripts it already owned, and the spec runner
  `codefall-test` runs cases through. ADR-005 never restricted what equip may own, so the widening is
  a change to its own `SKILL.md` and nothing else.
  **The testing procedure went in as a second track chosen by the argument**, `local` or `test`,
  rather than as more steps on the existing one. The two share the search-first shape and nothing
  else — different evidence, a different question, a different block written, a different proof — and
  in the user's project they are two pull requests, so a single run would have put two confirmation
  gates and two real-service proofs in one turn and made a user who came to revise `update` sit
  through a runner interview. The argument is also what lets `codefall-scaffold` and
  `codefall-implement` name the track they follow, which is the local one in both cases. The
  local-scripts procedure and its contract are unchanged.
  **The detail lives in `reference/testing.md`**, because `SKILL.md` had about 1,800 tokens of
  headroom and the procedure needs a configuration file, two runners' commands, and a table of what
  to search for. The skill carries the eight steps and the gates; the reference carries what each
  step writes.
  **The runner follows the surface**, per ADR-007: Playwright for a browser front end, an Electron
  shell, or an HTTP API; `go test` for a Go surface; React Native, Tauri, and Flutter refused for the
  `spec` modality in this version, with agentic cases still open to them. A runner outside the two
  names the settings enum accepts — Cypress, WebdriverIO — is reported as exactly that rather than
  declared under a name it does not have, because `test.runners` is what the check scripts and doctor
  read. Setting a Playwright configuration up means `testDir` on `<root>/test-cases` so a spec is
  collected where its case already sits, `testMatch` on the `.e2e.ts` suffix so the case's own
  markdown is never collected, `retries: 0` and one worker, and every artefact under the git-ignored
  `<root>/.artifacts/`. `go test` means a package under `<root>/test-cases/<area>/` with the
  `_e2e_test.go` suffix and a `//go:build e2e` tag, so an ordinary unit run never reaches one.
  **The proof is an empty tree.** The runner's list command against no cases shows the configuration
  collects from the declared root, and `check-cases.sh` passes with zero cases while proving the root
  it reads is the root the configuration points at. Writing a case to prove the runner would put
  authoring in the wrong verb. `go test` has nothing to compile until the first spec exists and
  answers `matched no packages`; that is recorded as the expected answer rather than worked around.
  **The runner's own install is an `update` step**, revised by the local track's step 3 — Playwright's
  browsers are in no lockfile — which keeps the contract, since installing browsers already present
  exits `0` quickly.
  **Preflight gained the `test=` line** beside `local=`: `undeclared` when there is no block or one
  `Validate` would reject, `unequipped` when no runner is named, `equipped` when one is. Without jq it
  answers `unknown` where a `test` key is present, since the runners cannot be read, and `undeclared`
  where the key is absent — the one place it does not copy `local`, which answers `unknown` for an
  absent key. Exit codes are untouched; the line was proven against four settings files and against a
  `PATH` with no jq on it.
- **Design decides the case, implement writes it, 2026-09-17.** The fourth code pull request of the
  ADR-007 stack, and the one that puts a case in front of the code that it tests. `codefall-design`
  gains the rule that a task verified through the wired product names its case — `<area>/<slug>` —
  its modalities, and every criterion the case will hold in the bead's acceptance criteria;
  `codefall-implement` gains the detection at preconditions, the rule that the case file is written
  first, and the correction of a customization path it had been spelling wrong.
  **The case rule went in beside the point-of-introduction rule**, at step 6 where the tasks are
  staged, because both answer the same question about a task: what this task delivers beyond its
  code. The form the criteria take — the citation for a spec criterion, the `derived` marking and
  its one line, the example — is in `reference/beads.md`, where what a bead carries already lives.
  `SKILL.md` had 123 tokens of headroom and the rule needed about 150, so three duplications came
  out to pay for it: the research-goes-inline sentence, which the Rules and `reference/document.md`
  both already carried, the `Ready`-is-the-normal-end bullet, which the status table and step 7 both
  state, and a transition bullet repeated verbatim in *Other modes*.
  **The sign-off is the task plan's approval**, per ADR-007, so design shows the criteria of every
  task carrying a case at step 7 and nothing later asks again. A gap the criteria expose goes into
  the run's report for `codefall-specify` rather than into the case, which is what keeps the spec
  the floor rather than a record of what testing decided on its own.
  **Implement's detection reads the `test=` line and holds it** until step 3 has read the beads,
  because preconditions run before the scope is fixed and a bead's criteria are the only signal that
  a case is wanted. `unknown` — preflight with no jq and a `test` key present — sends the skill to
  `.codefall/settings.json` to read the block itself rather than treating an unreadable answer as a
  stop. `codefall-test`'s preflight table gained the same row, which PR 5 wrote before the line
  existed.
  **The worker reads the format by an absolute path.** `{{CASE_FILE_FORMAT}}` and
  `{{TESTING_ROOT}}` join the prompt's placeholders: a worker runs in the project, not in the skills
  directory, so a skill-relative path would not resolve for it, and the root is the only thing that
  knows which skills directory this run came from. The worker's `## Verify` gains
  `check-cases.sh` and the runner's list command — evidence the case is well formed and the spec is
  collected, not a run of the case, which stays `codefall-test`'s.
  **The customization file was spelled `.codefall/skills/implement/CUSTOMIZE.md`** in two places in
  `codefall-implement/SKILL.md` and once in `codefall-specify/trackers/github/PROFILE.md`, against
  the `<verb>` rule in `extensions/shared/customizations.md`, which makes it
  `codefall-implement/`. Corrected in all three; nothing read the old path, so no project is
  affected.
  **Token counts after the change**: `codefall-design` ~4,983 of 5,000, `codefall-implement` ~4,943,
  `codefall-test` ~2,990. The two large skills have under 60 tokens of headroom each, so the next
  addition to either one moves text to a reference file before it adds a line.

- **The session-start notice, 2026-09-17.** The last pull request of the ADR-007 stack, and the slot
  the refresh skill left open. `hooks/shared/codefall-session-notice.sh` reads the shared preflight
  and turns the lines that need attention into one short notice: the checkout behind the default
  branch, an environment that has not been refreshed since `HEAD` moved or has no scripts declared,
  a testing root or a runner nobody declared, a blocked Beads precondition quoted with its remedy.
  Every line names the verb that fixes it. The notice prints nothing when everything is current,
  always exits `0`, never pulls, never runs `update`, and writes no file — ADR-005's rule about what
  a hook may do, and the reason a session that cannot be read still opens.
  **The bound on the fetch is `read -t` rather than `timeout`.** The notice runs preflight and reads
  its report line by line; every line arrives at once except the one the fetch precedes, so a wait of
  five seconds for the next line is a wait on the network and nothing else. A report that never
  reaches its `beads` line is a run the bound cut off, and the notice runs preflight again with
  `--no-fetch` — the flag preflight gains here, which skips the fetch, emits `fetch=skipped`, and
  answers `behind` and `ahead` from the refs the checkout already has. `timeout` and `gtimeout` were
  the obvious bound and were rejected: neither is on a stock macOS, which is where this runs, and
  taking a coreutils dependency for one hook costs more than the five lines of shell. Preflight's
  default is untouched, and no skill passes an argument other than the project directory.
  **The output contract is selected by a flag**, the way the merge guard's `--antigravity` selects
  its deny shape. `--hook-json` emits `{"hookSpecificOutput": {"hookEventName": "SessionStart",
  "additionalContext": …}}`, which is what `bd prime --hook-json` already emits into the same event
  and what Claude Code's and Codex's definitions register the notice beside; plain text is the
  default, which is what the OpenCode plugin puts into `session.prompt`. A machine with no `python3`
  to build the JSON with prints the text instead, because Claude Code adds a `SessionStart` hook's
  plain stdout to the session as well. Antigravity has no session event and registers nothing.
  **The notice is a second `SessionStart` entry, not a second command inside the prime's entry.**
  Folded in beside `bd prime`, an upgrade of a project that already runs the prime would append the
  notice as its own entry — the merge appends only what is new — and the next upgrade would replace
  that entry with the whole definition, registering the prime a second time. As its own entry it is
  codefall's by the script its command names, so an upgrade replaces it and leaves the prime and the
  project's own entries alone. That is the identity rule from **What the hook merge calls the same
  entry**, exercised for the first time on an event the project also registers things on.
  The notice does not gate anything: a verb's own preflight run stays unconditional, and both always
  run.

- **Beads sync, the interaction log, and its default, 2026-09-22.** Three things bd's own
  `AGENTS.md` section says that codefall's did not. First, where the beads live: a local Dolt
  database, with the team's copy under `refs/dolt/data` on the git remote, moved by `bd dolt pull`
  and `bd dolt push` and by nothing else — a git pull leaves it where it was, and
  `.beads/issues.jsonl` is an export, not the sync. bd's section is conservative by design: its
  session-close protocol syncs only when the repository's instructions say to, and codefall's
  section said not to. It now says to: pull before reading the graph, push after every write and
  before the work that follows it, so a claim is visible before the result. `codefall-design`
  pulls before reading the graph and pushes once the graph verifies; `codefall-implement` already
  pushed after every claim and close, and now after discovered work too; `codefall-refresh` runs
  `bd sync` — pull, positive conflict check, repair of the blocked flags merged edges change, push —
  rather than a pull alone, because a pull leaves a crashed session's unpushed closes on one machine
  and `bd ready` stale on edges merged from elsewhere, and its exit codes are explicit enough to
  turn into a sentence each. It is the one push from a verb whose scope is otherwise run-only, and
  it publishes only Dolt commits already made; nothing in git moves. A project with no Dolt remote
  is told so once, and `bd dolt push --yes`, which adopts the git origin, is named as the user's to
  run. Second, `.beads/interactions.jsonl`: bd's optional append-only interaction log, committed
  when it is on, and the file agents kept mistaking for a stray change in a pull request. Init now
  appends `.beads/interactions.jsonl merge=union` to `.gitattributes`, the same append-only-if-
  missing treatment the ignore files get, and doctor warns when the line is absent; the section
  says what the file is and that a conflict in it is never resolved by hand. Third, its default:
  bd 1.3 leaves `audit.enabled` commented out and off, and init now writes `audit: enabled: false`
  into the database's `config.yaml` through `bd config set`, right after `bd init` and only then —
  a database that was already there may have turned the log on, and that is its decision to keep.
  `bd config set` rather than an edit because bd knows where the database is and codefall does not.
  bd warns that the key is unrecognised and writes it anyway; `bd audit --help` names that exact
  command as the way to set it.
- **Init writes the Codefall section, 2026-09-22.** PR #98 described how codefall works in this
  repository's `AGENTS.md` and in `docs/workflow.md`, and neither reaches a project: nothing `init`
  installed said which verbs exist, what order they run in, what each leaves for the next, or who
  is authoritative for documents, the tracker, and Beads. An agent in a project learned the chain
  only from a skill that names the next one. `codefall init` now writes a fourth marked section,
  **Codefall**, between `<!-- BEGIN CODEFALL PROCESS -->` and `<!-- END CODEFALL PROCESS -->`,
  from `internal/initcmd/internal/domain/codefall_section.md`, embedded beside the other three for
  the same reason. It is first in `sectionsFor`, because it is the frame the other three sit
  inside, so a file that has none opens with it; a file that already has the three gains it at the
  end, after them, because the step never moves what somebody else wrote, including sections it
  wrote itself on an earlier run. The section is one paragraph — the chain, the verbs beside it,
  that every verb is invoked deliberately and applies only what the user takes, that a human
  performs every merge, and one line on who is authoritative — and it points at
  `.codefall/shared/workflow.md` for the rest rather than carrying it. The detail file ships from
  `extensions/shared/`, which the extension step already copies into `.codefall/shared/` per
  ADR-006; no conciseness pass on the sections has landed to choose another home. It holds the
  chain table, the four verbs beside the chain, and who is authoritative for what, and not what
  init puts in place, which is the CLI's business. **`docs/workflow.md` is the source and the copy
  is checked, not hand-edited.** `extensions/scripts/workflow-sync.sh` compares the three shared
  sections byte for byte, `--strict` fails CI when they differ, and `--write` copies them in,
  keeping the copy's own opening. A header in each file saying the other is the copy was the
  alternative, and nothing enforces a header; a generator was the other, and it would need a
  header it did not overwrite, which is the same script with `--write` and no check. The copy
  stays byte for byte, so the two ADR links in *Keeping the project current* became absolute
  GitHub URLs, which resolve from a project's `.codefall/shared/` as `adrs/…` does not. The
  `codefall init` rerun bullet stays in the copied section: upgrading is the project's concern
  even though what init installs is not. Doctor gains no check; the section is one more marked
  span the agents step already replaces. Not a breaking change: a new section and a new shared
  file, nothing renamed or removed.
- **The AGENTS.md sections stay self-contained, 2026-09-22.** The Beads section doubled in
  PR #100, and every harness reads the four sections at session start (chars/4 on 2026-09-22:
  Codefall ~234 tokens, Beads ~664, Local ~228, Testing ~209). Seen and not taken: pointers to
  files under `docs/codefall/`, and pointers to files under `.codefall/shared/`. No file is
  added; the sections get shorter in place. Most of each section is a rule the agent has to have
  in context to follow. The rest — the Dolt model, the no-remote case, what the interaction log
  is, what `refresh` runs — is reference that `.codefall/shared/workflow.md` already carries and
  the Codefall section already points at, and `bd prime` prints the command reference where a
  harness has a session event. Antigravity and Muse have none, so the quick-reference block
  stays. `docs/codefall/` would be a second home for shipped files, which ADR-006 rules out, and
  the manifest and doctor know only `.codefall/`; a file under `.codefall/shared/` would hold
  what workflow.md holds. The rewrite removes about 450 tokens from every session start, and a
  linked file would save nothing further. Not a breaking change. **The rewrite, same day.** Beads
  664 → 349 tokens, Local 228 → 149, Testing 209 → 144 (chars/4, markers included). Every rule
  stayed; what left is the Dolt explanation, the hook that runs `bd prime`, the `bd create`
  command line, what `refresh` records, and the numbered close protocol, now one sentence. The
  three sections share one voice: each opens with the fact the rules rest on, tells the agent to
  run a verb as `/codefall-<verb>` and names one as `codefall-<verb>` — the Beads section had
  `/codefall-refresh` where it was naming, not telling — and closes with the same precedence line.
  No Go code, test, or shipped file changed. **Beads then went back over its target, to ~399,**
  after a session in which an agent created a bead, neither pulled nor pushed, and was confused by
  the interaction log. Four things went back in: the enumeration of what counts as a write, since
  a create had not read as one; the pull rule keyed to the start of a session rather than to
  reading the graph, which a create skips; the clause that the log's appearance is expected and
  not a stray change; and one sentence saying this section, not `bd prime`'s git-authority note,
  decides Dolt sync. That last one is the likely cause: in the three harnesses with a session
  event, `bd prime` prints "do not push, pull, or run remote sync" under bd's default
  conservative profile, into the same session as the section, and bd's own text says repository
  instructions override it without the section claiming that. Setting `agent.profile
  team-maintainer` at init would fix the wording and also authorize git pushes at session close,
  which the section forbids, so the sentence is the cheaper fix. Clarity over the target, there.
- **The AGENTS.md sections move to `extensions/agents/`, 2026-09-22.** The four sections and the
  two testing skeletons lived at `cli/internal/initcmd/internal/domain/*.md`, each embedded by a
  sibling Go file, because `//go:embed` cannot reach outside its package and the words were held
  to be a fact about codefall (**Init writes the Beads section**, above). That placement was
  consistent with the layer rules and impossible to find: `extensions/` is described everywhere
  as what `init` installs into a project, and the one kind of installed prose was not under it.
  The files now live at `extensions/agents/sections/{codefall,beads,local,testing}.md` and
  `extensions/agents/testing/{AGENTS,README}.md`, in the tree `extensions/embed.go` already
  embeds, and the agents and testing steps read them through `ExtensionSource.Read` the way the
  hook step reads a harness's definition: content the binary ships and `init` splices or writes
  rather than copies. The extension step copies nothing from under `agents/`, since it names the
  subtrees it copies and `agents/` is not one. The markers stay in the domain, as
  `domain/sections.go`, because the splice depends on them and the words do not; the placeholder
  the Testing section carries stays beside them, and the step fills it in every section rather
  than one so a section that comes to name the root later needs no code change. What the domain
  tests pinned — one pair of markers, first line and last, newline at the end — is now checked
  where the section is read, as an error naming the file, and pinned against the real tree by the
  facade test beside the hook pins. Seen and not taken: a pure shared module holding the embeds
  (still under `cli/internal/`, and a shared module with one consumer); a `templates/`
  subdirectory of the domain package (solves nothing); a third top-level directory (the repo has
  two components and no reason for a third). Not a breaking change: the words, the markers, and
  what lands in a project are byte for byte what they were. ADR-006 is not touched; it already
  records that the hook definitions are read from the binary and never copied, and this is one
  more file of that kind.

- **`codefall-refresh` is model-invocable, 2026-09-22.** The one skill that carries no
  `disable-model-invocation: true`. The rule held everywhere because no skill invoked another
  through the harness (**Local environment: equip and refresh, 2026-09-16**), and refresh is the
  one verb whose run has no stakes: it moves the checkout only on a fast-forward of a clean default
  branch, runs scripts the project already declared, never drafts or settles anything, and writes
  nothing but a git-ignored stamp. So an agent may run it when the session notice or preflight
  reports the environment stale, and `implement`, `design`, and `specify` now run it at that point
  instead of offering it. `test` still offers and never runs a remedy: a test run that moved the
  checkout underneath itself would invalidate what it was about to test. Every other verb stays
  deliberate — the interview verbs and `scaffold` write documents and beads, `implement` claims
  and opens pull requests, `review` and `graft` have no meaning without a user taking findings,
  `equip` drafts and confirms. `codefall-test` was the one arguable second: its `suites` and
  `changed` modes are mechanical and its description already carries trigger phrases, but findings
  are triaged with the user and the agentic modality drives the product, so it stays as it is.
  With the flag off, refresh's description sits in the startup listing every session, so it was
  cut to the first sentence and the "safe to run at any time" line. `skill-health.sh` holds the
  exception as `MODEL_INVOCABLE`, and checks a listed skill for the absence of the line as it
  checks every other for its presence. ADR-004's "every codefall skill sets" line is history and
  stays as written.

- **Every writing verb lands on a branch, 2026-09-22.** A `specify` run left its spec sitting
  uncommitted on `main`: the skill said "Do not commit" at the write step, created no branch, and
  offered nothing. `conceptualize`, `mock-up`, and `design` said the same, `equip` and `graft`
  listed the commit as something the user still owed, and the Beads section every session reads
  closed with "Do not commit or push git unless told to" — a sentence that had gone in to counter
  `bd prime`'s Dolt wording (**Beads then went back over its target**, above) and read as a git
  policy. None of that matched the one rule the guard hook holds, which is that a human performs
  every merge to the default branch. The procedure now lives once, in
  `extensions/shared/landing.md`, and every verb that writes to the repository points at it:
  branch before the first file (`spec/SPEC-003-slug`, `design/DESIGN-002-slug`, and so on; on
  another branch, ask once which to use; detached, stop), commit by path once the last file is
  written — after the mirror for `specify`, since the mirror writes the issue number into the
  document, and after the Task Plan collapses for `design` — and then one offer for the push and
  the pull request, whose body carries `Relates to #<issue>` where a tracker issue exists. The
  branch and the commit are not offered: nothing is written without the user confirming the
  document, and the commit is the record of that confirmation. The push and the pull request are
  one offer because they leave the machine. `implement` keeps its per-task landing and `review`
  its fixes-on-the-target's-branch; `test` commits run reports on whatever branch it ran on and was
  left alone. The Beads section's closing line now says commit on the work's branch and never
  merge or push the default branch, which is what the hook enforces. The tracker profile's
  `blob/main` link resolves once the pull request merges, and says so.

- **Beads are named, never hashed, 2026-09-23.** `bd` picks `<prefix>-<hash>` for a new issue —
  `codefall-k3f9` — which is unique across branches and unreadable to a person: no order, no
  meaning, nothing to say aloud. Checked against `bd` 1.3.0: `bd create --id` takes any ID under
  the database's prefix, uppercase and dots included; a taken ID is refused at creation; an ID under
  another prefix is refused unless `--force`; `bd rename` moves an ID and carries the parent, the
  edges, and every reference with it; `--id` and `--parent` do not combine on one create; the graph
  plan file has no ID field; `bd config get issue_prefix` prints the bare prefix. So every bead is
  now created with `--id`. A design's beads take the document's own numbering, which was already
  unique and append-only: `<prefix>-DESIGN-NNN` for the epic and `<prefix>-DESIGN-NNN-Tn` for a
  task, set by a rename pass right after `bd create --graph`, beside the pass that sets `spec_id`.
  Under Revise the old bead is renamed `<id>-superseded` and the replacement takes the plain ID, so
  the current bead always holds the name the mapping line records; the bead the merge gates block is
  `<epic>-MERGED`, named for the condition that closes it. Other work — tier 0, discovered — is `<prefix>-<tracker ref>`
  with `--external-ref` set to the same value where an issue exists, else `<prefix>-<slug>`, and a
  refused duplicate gets `-2`. Seen and not taken: a slug on the design form
  (`<prefix>-DESIGN-007-T2-stage-context`), which the title already carries; a hash suffix on the
  slug form (`<prefix>-<slug>-<hash>`), which puts the noise back to defend against a case
  creation already refuses; a shorter prefix, which is the project's to choose and never a skill's
  to write — the prefix is read from `bd config get issue_prefix` and no skill or template names
  one. The mapping line stays and lists the IDs in full, so `revising.md` and `/implement
  DESIGN-NNN` work as before. Existing hash IDs keep working: nothing must be renamed, and the
  Beads section of `AGENTS.md` grows by one bullet (chars/4 on 2026-09-23: 413 → 525 tokens).
- **Conceptualize became envision, 2026-09-23.** The skill is `codefall-envision`, the document is
  `docs/visions/VISION-NNN-slug.md`, and the header row and `Related` key are `Vision`. "Concept" sat
  too close to "spec": both name a thing to be built, so readers heard two grades of one document
  and the why-only scope got overlooked when explained. "Vision" names the act of seeing a problem
  and why it matters, which is the skill's whole scope. The worry that vision sounds too large was
  already answered in the skill: size is not a category. Seen and not taken: renaming the skill
  alone, which would reintroduce the mismatch; keeping `conceptualize` as an alias, unneeded because
  no project has run the verb. Material the user brings is now called a "pitch document" so the
  word vision names only the output.
- **The Task Plan stays after creation, 2026-09-23.** A design's task table used to collapse to a
  line mapping each local ID to its bead once the graph existed, on the reasoning that a task list
  in a git-tracked document diverges from the graph and nobody updates it. Since beads took the
  design's own numbering the line carried nothing a reader could not derive, and it discarded the
  one human-readable account of the breakdown: the titles, the edges, and the design refs. What can
  diverge is work state, which the table never held; titles, edges, and refs change only through
  Revise, which edits the document first and the graph after. So the table stays. The callout above
  it flips from `Staged. Not yet in Beads.` to the creation date, the epic's full ID, the per-row
  form `<prefix>-DESIGN-NNN-Tn`, and the sentence that Beads is authoritative and a difference is
  reconciled by revising the design; a revision adds its date; a removed row's ID goes on a
  `Retired:` line under the table so numbering stays append-only. The designs `AGENTS.md` now says
  a design bead's title, edges, and ref change only through Revise, never with `bd` directly, which
  is what keeps the snapshot level with the graph. Seen and not taken: a bead ID column, which
  repeats the per-row rule; a "may be out of date" disclaimer, which teaches readers to distrust the
  table and says nothing about how a difference is resolved; a task block rendered from `bd list`
  into the document, which puts work state into git. A design carrying the old mapping line still
  resolves, its epic being `<prefix>-DESIGN-NNN` regardless: `/implement DESIGN-NNN` checks the epic
  with `bd show` rather than the line, and the design's first revision rebuilds the table from the
  beads.
- **Every report ends with what the user does next, 2026-09-24.** The skills reported what they
  produced and ended with a prohibition — "do not start a specification", "do not merge" — and
  the user was left to work out the next step from the output. Now the last line of every verb's
  report is the user's next action: merge the pull request and run the next verb, in the chain's
  order (`envision` → `specify` → `mock-up` where a requirement carries `requires-mockup` →
  `design` → `implement` → review and merge the pull requests → `test`), or the remedy that is
  owed, or nothing. A preflight stop that hands over a remedy says to rerun the verb after it. The
  line lives in each `SKILL.md`, because that is the only file a project session loads; the rule
  in `extensions/skills/AGENTS.md` binds authors here and reaches no project. Three skills sat at
  the 5,000-token guideline and were trimmed of restated reasoning to make room. Seen and not
  taken: a shared `next.md` under `.codefall/shared/`, because the next action depends on where in
  the run the turn stopped, which a table per verb cannot say. Left for later: reviewing several
  pull requests in one run — a stack is one commit range, pull requests against the default branch
  are one pass each — which the review skill does not yet describe.
- **Review takes a commit range, and says how several pull requests are reviewed, 2026-09-24.**
  `codefall-implement` leaves one pull request per task, and the review skill said nothing about
  reviewing them together. A stack, where each pull request is based on the one below it, is one
  target: its top branch already diffed against the default branch, and now `<from>..<to>` names
  the same work by its ends, resolved by `git diff <from> <to>` with both commits reachable from a
  live branch, fixes landing on the branch whose tip is `<to>`, `range` in the schema's target
  kinds, and `range-<from7>-<to7>` as the findings-file key. Pull requests against the default
  branch share nothing and are one invocation each, in the order the implement report listed them;
  implement's next-action line says so. A single commit stays refused: a range is live work between
  two points, a commit is history. Seen and not taken: an epic identifier as a review target that
  fans out to one review per pull request, which would change one invocation being one review for a
  case the user can run as several.

- **Upstream documents are amended in the run that finds them wrong, 2026-09-24.** Every step
  reads the documents before it, and every finding that one was wrong went to a later run of the
  document's own verb: a spec gap in `design`'s report for `specify`, a design disagreement in a
  `design-revision` bead for `design`'s Revise mode, a vision with no path at all. Between the
  finding and that run the document stayed wrong with nothing on the page saying so. Now a verb
  amends any upstream document, at any distance, in its own run and pull request, when the
  document is `Draft` or `Ready`, the amendment is text that moves no task row or cited criterion,
  and the user takes it at the confirmation the verb already holds; every document between the
  change and the step is amended together, or none is. `design` appends the criterion a case
  exposes and re-mirrors it, so the bead cites a real identifier and `derived` narrows to what the
  spec declined; a worker amends the design's or spec's text in its branch and reports it in an
  `amended` list the root reads at the wave boundary; `review` fixes a design finding like any
  document finding; `specify` amends a `Draft` or `Ready` vision. ADR-008 records it and names
  the one consequence of ADR-007 it revises. Seen and not taken: superseding ADR-007 whole for one
  consequence, which would retire a record that is otherwise current; and letting a worker edit a
  Task Plan row or a bead's criteria, which is the graph and stays `design`'s.
- **A harness is named for its binary, 2026-09-26.** Two of the five harness names were product
  names: `claude-code` for Claude Code, whose command is `claude`, and `antigravity` for
  Antigravity, whose command is `agy`. The review script already runs a harness by
  `command -v <name>`, and `via=claude` named the binary while `.codefall/settings.json` said
  `claude-code`, so every script that starts a harness a project chose would have needed a table
  from one name to the other. Now every harness is named for its binary — `agy`, `claude`, `codex`,
  `muse`, `opencode` — and the rule is stated once, in `cli/internal/shared/harness/`. The hook
  definitions follow it: `extensions/hooks/antigravity/` is now `extensions/hooks/agy/`. The old
  spellings are still read: `harness.Parse` accepts them and returns the new name, validation
  passes a file that carries one, `codefall doctor` warns with `codefall init` as the remedy, and
  `codefall init` rewrites them in the settings and the manifest on its next run, changing nothing
  else in either file. The schema's enum lists only the new names. The merge guard's
  `--antigravity` flag keeps its name, because projects' hook files already register it. Seen and
  not taken: listing the old spellings in the schema's enum, which would document them as current;
  and a table from harness name to binary in each script, which is the mapping this removes.

- **Agents are an ordered list in project settings, 2026-09-26.** `review` picked its reviewer per
  invocation, by whoever remembered `via=`, and the consult the skills are about to gain needs the
  same choice made once. `.codefall/settings.json` gains a top-level `agents` array — each entry a
  name, a harness named for its binary or `current` for the harness running the session, and an
  optional model — whose order is the default every use walks; `review.agents` and later
  `consult.agents` carry an ordered subset when a use wants a different order, and `agentsByHarness`
  carries one per harness a session may be running in, because a second opinion from the model
  already in use is worth less. A run skips an entry this machine cannot start, advances on a
  mechanical failure or an explicit "cannot settle", tries each entry once, and names every one it
  tried. `via=` becomes a one-run override. The agent states its own harness, checked against the
  skills directory it was loaded from. Absent means `subagent` on `current`, which `init` writes
  explicitly; `doctor` reports which agents this machine can start and warns about an order with
  no `current`. ADR-009 records it. Seen and not taken: a map keyed by name, which cannot say what
  to try next; a per-user substitution file for a missing harness, when a run can look on PATH
  itself; detecting the harness by environment variable or process walk, in preflight or anywhere,
  when every harness tells its agent what it is; and `harnessAgents` or a nesting under
  `harnesses` for the override, where `harnesses` already means what the project is set up for.

- **One shared script runs a configured agent, 2026-09-26.** `review-via.sh` moved out of the
  review skill to `.codefall/shared/run-agent.sh` and takes an agent name from `settings.json`'s
  `agents` list, or the raw `harness[:model]` form `via=` has always taken, a configured name
  winning when the two collide. It runs one entry and never walks an order: the walk is the
  verb's, stated once in `running-agents.md` beside it, so the script needs no knowledge of which
  use is calling. Three decisions ADR-009 left to the script. Its exit codes are normalised into
  the three outcomes a walk needs — `70` the entry is `current` and the caller runs its own
  subagent, `64` and `69` not runnable here, `73`, `75`, and `76` ran and failed — rather than
  passing a harness's own exit code through, which collided with the script's. An authentication
  failure counts as ran-and-failed, not as not-runnable, because no harness reports it before the
  prompt is sent and both outcomes advance the walk. And the procedure file is `running-agents.md`
  rather than `agents.md`: macOS resolves `agents.md` and `AGENTS.md` to the same file, so a shared
  file of that name would have answered every `AGENTS.md` reference in the directory beside it, and
  the skill-health check found exactly that. `agy` gained a headless runner, verified by hand with
  `--print` in `--mode plan`; its `--json-schema` flag was not tried against the findings schema, so
  like Muse it reads the schema from the prompt.

- **Implement and design consult the configured agents when stuck, 2026-09-26.** The `consult`
  block joins `review` in `settings.json`, carrying only its own `agents` order, validated like
  review's and covered by doctor's no-`current` warning. The prompt and the answer's shape are
  shared, `consult-prompt.md` and `consult.schema.json` beside `run-agent.sh`: one question, the
  files, the options the run sees, back as an answer with a confidence, the reasoning, whether it is
  reversible, and `cannotSettle`; low confidence or `cannotSettle` advances the walk like a
  failure. Implement consults at two points: between a worker's first failure and the automatic
  retry, folding the answer into the retry prompt as a suggestion beside the failure reason, and
  again at the second failure so the escalation reaches the human with the analysis. Design
  consults once, at step 5, on a technical point still unsettled after the concern was raised and
  the research done; a high-confidence answer on a reversible choice comes to the user as the run's
  recommendation naming the consult, and everything else comes as analysis beside the concern. With
  nothing configured the order is one entry on `current`, so the default run consults its own
  harness's subagent — a fresh context on the same files — and configuration adds a second model
  rather than switching consulting on. Seen and not taken: workers consulting for themselves, since
  every external call is the root's like every `bd` write and a worker cannot answer the
  permission prompt an external harness might raise; consulting to settle a disagreement with the
  user, which is a preference and not a question; and a consult writing or settling an ADR, which
  stays the user's to ratify with the consult's analysis in front of them.

- **Review, specify, scaffold, and equip consult when stuck, 2026-09-26.** The same consult
  implement and design gained: one question, the shared prompt and schema, the `consult` order,
  first answer wins, the session decides. Review consults on each `notChecked` entry that is an
  unsettled question about the target, and a `high` answer citing file and line lets the session
  promote it to a finding it has verified, recorded in a new optional `consult` field; anything
  else leaves the entry where it was with the consult's view appended. Specify consults on a
  question of fact the user cannot answer — how the existing system behaves, what a term means
  here — and offers the answer as a proposal the user confirms; never on a preference, which is
  pushed back on instead. Scaffold consults before the full-list stack question when the
  description left a surface open and the directory holds files, and equip before its one question
  when the search left two candidates or a runner ambiguous; in both the answer becomes the proposed
  option and the user still picks. Left out on purpose: envision, whose every question is a
  preference; mock-up, which draws nothing and imports what the user has; graft, whose differences
  are mechanical and whose amended-document rule already forbids deciding for the user; refresh,
  which has no judgment call; and test, whose rule that a criterion is never edited to make a run
  pass is exactly what a consult would be asked to bend. Seen and not taken: a consult creating a
  finding directly, which would put an unverified claim in front of the user with the reviewer's
  authority; and consulting on the stack for an empty directory, where nothing but the user's
  preference can answer.

- **Design, implement, test, and review become model-invocable, 2026-09-27.** These four join
  `codefall-refresh` in dropping `disable-model-invocation: true`, so an agent may run them too, not
  only a user typing the slash command. The chain from `design` through `test` is what an agent
  would run end to end, carrying one piece of work from a design document to open, reviewed, tested
  pull requests without a person typing each verb in turn. `envision`, `specify`, `mock-up`,
  `scaffold`, `graft`, and `equip` stay deliberate: they turn an idea into a document or start a
  project, and a preference only the user holds sits behind most of their questions. What makes the
  four safe to hand to an agent is that the gates that matter are inside the verbs and untouched by
  this change — `implement`'s go gate still waits before claiming work, `review` and `test` still
  triage findings with the user rather than deciding for them, and the merge to `main` is still a
  human's alone, held by the guard hook. `skill-health.sh`'s `MODEL_INVOCABLE` list gains the four
  names, `docs/workflow.md`, `README.md`, `extensions/README.md`, the root `AGENTS.md`,
  `extensions/skills/AGENTS.md`, and the Codefall section every project's `AGENTS.md` carries are
  restated to match.

- **Upgrade is its own command, and init runs once, 2026-09-27.** `codefall init` did two jobs
  under one name: the first run that surveys and sets a project up, and every run after it, which
  read the settings back, compared the manifest with the binary, and reinstalled. `upgrade` was an
  alias of `init` and `--force` made a rerun behave like a first run. Now `init` refuses a project
  that has `.codefall/manifest.json`, naming `codefall upgrade`, and `upgrade` refuses a project
  that has none, naming `init`; a project set up before the manifest existed runs `init` one more
  time, which writes it. Both commands run the one use case in `initcmd`, because every step is
  shared and the steps are not pure; the facade exports `Commands` and the root mounts both.
  `--force` and the alias are gone, `--yes` moves to `upgrade`, and every remedy that said to rerun
  `codefall init` says `codefall upgrade`. ADR-010 records the rule and decides two things this
  change does not yet implement: upgrade removes files the previous manifest lists that the new
  install did not write, naming a rename as a rename from an embedded table, and it prints the
  changelog's `⚠ BREAKING CHANGES` entries between the recorded version and the binary's before it
  applies anything. It also decides that `codefall-graft` becomes `codefall-upgrade`. Seen and not
  taken: a second component for upgrade, which would have duplicated the steps or moved impure code
  into a shared module; a hand-maintained table of breaking changes, which is a second source that
  drifts from the changelog; and doctor choosing between `init` and `upgrade` in its remedies by
  reading the manifest, which is left for later since upgrade sends a manifest-less project on to
  init itself.

- **Upgrade removes what it no longer ships and warns about breaking changes, 2026-09-27.** The two
  features ADR-010 decided and did not implement. After the extension step, a cleanup step compares
  the file lists the previous manifest recorded, for the harnesses this run installs for and for
  `.codefall/`, with what the run wrote, removes every listed path the run did not write along with
  the directories it empties, and reports each: a skill directory the run wrote nothing into is named
  once, as a rename when the table in `extensions/renames.go` knows the name and as no longer
  shipped otherwise. Nothing outside the install directories is touched whatever a hand-edited
  manifest lists, nothing another entry still names is touched, and an entry with no file list or no
  record removes nothing and says so. Before any step runs, `upgrade` prints the `⚠ BREAKING
  CHANGES` bullets of every release later than the earliest version the manifest records and no
  later than the binary's, parsed from the `CHANGELOG.md` a root `changelog.go` embeds, and the
  confirmation names the count; `--yes` continues past them, and a development build at either end
  makes the range undeterminable, which is said in one line. `--harness` on upgrade now adds: the
  named harness is installed for alongside the settings' own and spliced into their list, because
  ADR-010 says it adds and the flag said so while replacing the list for one run and recording
  nothing. `doctor` names `init` when there is no manifest and `upgrade` when there is. A pure
  `version` shared module holds the three-number release comparison. Seen and not taken: parsing
  the changelog into a Go table at build time, which is the second source ADR-010 ruled out with
  extra steps; gating removal behind `--yes`, when the breaking-change question is where a person
  stops a run; and removing files for a harness the settings have dropped, which is doctor's
  left-over warning and the reader's judgement, since four harnesses share one directory.

- **Graft becomes upgrade, and offers `codefall upgrade` first, 2026-09-27.** The third change
  ADR-010 decided. `extensions/skills/codefall-graft/` moves to `codefall-upgrade/`, and a user
  types `/codefall-upgrade` where they typed `/codefall-graft`. The document procedure is unchanged
  apart from its step numbers and its branch, now `upgrade/<YYYY-MM-DD>`. A new first step reads
  `.codefall/manifest.json` and compares its version, the `shared` entry's or the highest harness
  entry's, with `codefall --version`: no manifest stops the run and names `codefall init`; no binary
  on PATH is said and the documents go ahead, since they need none; a manifest behind the binary is
  said and `codefall upgrade` is offered. On a yes the skill runs it without `--yes`, feeding the
  command's own question through `ACCESSIBLE=1` because an agent's shell has no terminal for it: a
  first run answers no, which prints the breaking changes and changes nothing, the user sees them
  and answers the question, and a second run carries that answer. The `scaffold.json` key
  `lastGraft` keeps its name, so a record written before the rename still reads. `lineage.md` and
  `extensions/renames.go` both record `graft` and `codefall-graft` as former names of
  `codefall-upgrade`, so an upgrade across this release removes `codefall-graft/` and reports it as
  a rename, and a test holds every row of the Go table to a skill the tree ships. Seen and not
  taken: having the skill run `codefall upgrade` unasked, which would move a project's installed
  version and cross breaking changes on the strength of a request about documents; and keeping two
  verbs, graft for the documents and upgrade for the files, which a user would have to run in the
  right order with nothing to tell them the order.

- **ADR-004.2, gemini dropped, and `lastGraft` becomes `lastUpgrade`, 2026-09-27.** ADR-004 says
  every codefall skill sets `disable-model-invocation: true`. Since `codefall-refresh` and then four
  chain verbs became invocable by an agent (**Design, implement, test, and review become
  model-invocable**, above), five skills do not, so their descriptions sit in every session's
  startup listing and the description rules apply to them in full. A ratified ADR is never rewritten, and the revision renames nothing, so it lands
  as the edition `ADR-004.2` with the same decision and the corrected sentence, and ADR-004's Status
  line is the one edit made to it. Gemini CLI is a deprecated harness, so `run-agent.sh` no longer
  accepts it, `via=gemini` is gone from `codefall-review`, and the findings schema no longer names it;
  a project that typed `via=gemini` now gets exit 64, which is breaking by the repository's
  definition. The `scaffold.json` key kept the name `lastGraft` through the rename to
  `codefall-upgrade` so that older records still read, but a key named for a verb that no longer
  exists is one more thing a reader has to translate, so it follows the verb to `lastUpgrade`.
  `codefall-upgrade` reads a file carrying `lastGraft` without complaint, writes `lastUpgrade` in its
  place on its next write to `scaffold.json`, and says so in its report; nothing fails on the old key.
  This repository's own `scaffold.json` was renamed by hand, the same edit the skill makes.

- **A per-user `.codefall/user.json`, carrying the persona, 2026-09-27.** The skills are to change
  how they talk to the person running them depending on whether that person is an engineer or a
  product manager, and that is a fact about the person, not the project. `settings.json` is checked
  in and read the same way by everyone who clones the project, so a persona there would be one
  person's choice imposed on the rest. The new file sits beside it, is git-ignored — `init` and
  `upgrade` add the line under its own comment, and `doctor` warns when it is missing.
  `persona` is its first field because it is
  the first setting anyone has asked for that varies by person; it is optional, and absent means
  `engineer`, which is who every skill was written for before the field existed. The format is a
  pure shared module of its own, `internal/shared/userfile`, rather than a second document type in
  `settings`, so that module stays the checked-in project file. `preflight.sh` emits
  `persona=engineer` or `persona=product-manager`, falling back to `engineer` on a file it cannot
  read, and `doctor` fails a file that is not valid so the fallback is never silent. Two later
  changes build on it: the skills read the line, with the ADR for the persona design, and a
  `codefall config persona` command writes the file. Seen and not taken: a `persona` field in
  `settings.json`, for the reason above. The same change moves doctor's two agent checks into an
  Agents category of their own, because the Harnesses heading listed the installed harnesses and
  the configured agents in one parenthetical that read as a single list.

- **`codefall config`, 2026-09-27.** A fourth component, `internal/config/`, owns one command with
  subcommands: `show` prints the effective agents, their orders, and the persona with its source;
  `agents list`, `add`, `remove`, and `order` change the list in `settings.json`; `persona` prints
  or sets the persona in `user.json`, adding its `.gitignore` line when missing. Subcommands rather
  than flags on one command, because each write has its own arguments and its own refusals. A write
  changes only the value's own text, so a checked-in file keeps its key order and layout, and it is
  refused in the settings or user file module's words when the result would not validate, or when
  the file does not validate to begin with. `remove` refuses while `review.agents`,
  `consult.agents`, or `agentsByHarness` still name the agent and lists where, rather than editing
  those orders too, because which order loses a reader is the team's decision; it also refuses the
  last agent, since an empty list means the default. Nothing prompts, so a script can run all of
  it. The helper that appends a missing ignore line under its comment moved from initcmd to the
  settings module as `WithIgnoreLines`, so `init` and `config persona` write the same line the same
  way. Seen and not taken: a `set <path> <value>` command over any settings field, which would
  bypass every rule a field-specific command can state in its refusal.

- **`codefall config` sets the narrower agent orders, 2026-09-27.** `review.agents`,
  `consult.agents`, and `agentsByHarness.<harness>` each got a subcommand: `config review agents`,
  `config consult agents`, and `config agents for <harness>`, each taking the names in order or
  `--clear`. Until now `agents remove` refused while one of them named the agent and the only way to
  change them was to edit `settings.json` by hand, which `doctor`'s remedy also said. The names follow
  the settings keys, so the path a refusal or a `doctor` finding reports reads as the command that
  changes it. `remove` still refuses rather than taking the agent out of those orders itself, for the
  reason the entry above gives, and its refusal now names the command for each order, with the rest
  of that order's names or `--clear`. A cleared consult order leaves `"consult": {}`, which the
  schema accepts; `agentsByHarness` goes with its last entry. `config review agents` refuses when
  there is no review block rather than creating one, because the block requires
  `postToPullRequest` and that is a choice the project makes.

- **Upgrade repairs a current install, 2026-09-27.** `codefall upgrade` used to print "already up
  to date" and run no step whenever the manifest recorded every harness at the binary's version, so
  `doctor`'s remedy "run `codefall upgrade`" did nothing when a `.gitignore` line or an `AGENTS.md`
  section had been removed since. A current install now runs the steps that repair the project's
  own files: the settings step's harness-spelling rewrite, the hook registrations, the `AGENTS.md`
  sections, the testing tree, and the `.ignore`, `.gitignore`, and `.gitattributes` entries. It
  still skips the extension copy, the cleanup that follows it, and Beads, and writes no manifest,
  because the record already names this version and a run that copied nothing has no file lists to
  put in it; `bd` is not needed for such a run. Only a step that changed something is printed, and
  "already up to date" is said only when none did. A shared file or skill deleted from a current
  install is still not restored, since that is the extension copy's work; `doctor` reports it with
  the same remedy.

- **Personas: the skills read `.codefall/user.json`, and `design` parks what the person cannot
  settle, 2026-09-27.** Every verb's step 1 now reads the `persona=` preflight line (or the file's
  field, for a verb that runs no preflight) and, for any value but `engineer`, follows that persona's
  section in one shared file, `extensions/shared/personas.md`, which no skill restates. `engineer`
  changes nothing. `product-manager` changes register (product vocabulary, no paths in prose, the
  next-action line unchanged), gives the interviews the room, has the engineering verbs ask before
  running, and redirects `design`'s deferral: a technical judgment the person declines is parked in a
  new conditional section, **Decisions needed**, with the options, their costs, the affected
  requirement, whether an ADR is owed, and any consult's analysis; such a design is `Draft`, creates
  no beads, and hands off to an engineer's run, whose Promote mode settles the entries and then
  creates the graph. No ADR is written under the persona. Workers never see it. ADR-011 records
  the decision. Seen and not taken: refusing `design` outright under the persona (it throws away
  the tier, the task cut, and the criteria a product manager can confirm); letting the run decide
  and record a risk (a hard-to-reverse choice confirmed by nobody who weighed it); a persona block
  in each skill (a dozen files to revise, at token budgets already spent); a persona in
  `settings.json` (one person's choice imposed on the team); and a persona in each harness's own
  config (five formats). Design, implement, specify, and scaffold each lost restated second
  sentences from their Rules and one duplicated paragraph to stay under the token guideline.

- **Upgrade reinstalls the extension on every run, 2026-09-27.** After **Upgrade repairs a current
  install** above, a current install still skipped the extension copy, the cleanup after it, and
  the manifest write, so a skill directory or a `.codefall/shared/` file deleted by hand stayed
  missing while `doctor` named `codefall upgrade` as the remedy. The skip is gone: every upgrade
  copies the extension, runs the cleanup, and writes the manifest. The copy is small and
  idempotent, and it now compares each file with what the binary ships before writing, so an
  unchanged tree writes nothing and the step reports a skip; a file that was missing or edited is
  written and named. The manifest comes out byte for byte as it went in when nothing changed, and
  is not reported. A current install still skips Beads and the version question, and needs no `bd`
  on PATH. "Already up to date" now means that no step changed anything, the extension copy and the
  cleanup included, rather than that the recorded version matched the binary's. Seen and not taken:
  a separate check that compares the manifest's file list with the disk before deciding to copy,
  which would miss an edited file and duplicate what the copy already does.

- **UI composition, and `codefall config` opens an editor, 2026-09-27.** The open item below this
  list since **Shared modules, 2026-08-27** graduates to ADR-012 with the first component that has a
  screen. `codefall config` with no arguments in a terminal opens a Bubble Tea program: a menu over
  the agents, the review, consult, and per-harness orders, and the persona, each section showing its
  value and offering its edits, Esc returning to the menu. Bubble Tea, Bubbles, and Lip Gloss v2 are
  the stack, with Huh v2 fields embedded for entry so the survey and the editor share input code. A
  reusable model lives in `internal/shared/ui/` only when it is generic over its data — `ui.OrderList`
  is the first, holding IDs and labels and never a component's type — and the shell that owns
  navigation is the component's own `presentation/`, with `main` still mounting commands alone; no
  facade exports a view. The editor and the subcommands share one use case, so the editor can do
  nothing a script cannot. The scripted tree collapsed with it: `config review agents`, `config
  consult agents`, and `config agents for <harness>`, which followed the settings keys and which the
  user found confusing, became one `config order <review|consult|harness> <name>...` with `--clear`;
  none had shipped, so nothing broke. `postToPullRequest` became optional, absent meaning false, so a
  `review` block may hold only an order and `config order review` creates one when missing. The
  `remove` refusal is two plain sentences naming the orders that still name the agent. Seen and not
  taken: Huh forms in a loop (a questionnaire with no way back and no reordering); every model in the
  shared module (breaks rule 4 on the first component type); a shell in `main` or `internal/tui/`
  drawing from contracts (widens every facade). The depguard rule was re-proven against a Bubble Tea
  import from config's `application/`: it compiled and failed lint.

- **Agents are configured per active agent, 2026-09-28.** The agents configuration from ADR-009 had
  grown four keys and a precedence rule: a project-wide list of named agents, `review.agents` and
  `consult.agents` as orders picked from it, and `agentsByHarness` as an override on top. It came from
  a misreading of the user's two sketches, which were two spellings of one design, agents keyed by
  the harness the session is running in; the editor's "none set; every harness walks the wider
  order" was where the cost showed. Nothing had shipped, so the shape changed with no migration:
  `agents` is an array of entries, each for one `activeAgent` (a harness name or `default`), each
  holding a `review` list and a `consult` list of `{harness, model?}` tried in order; one rule
  resolves it (your harness's entry, else `default`; the feature's list; a missing list means the
  default's, a missing default means `current`); `postToPullRequest` stays under top-level `review`;
  the definitions list, the agent names, the two per-feature orders, and the override are gone, and
  `via=` takes `harness[:model]` alone. `doctor` warns per list that lacks `current`; `codefall
  config` edits by active agent and feature, in an editor whose menu is Agents, Reviews, Persona, and
  as `config agents <activeAgent> <review|consult> <harness[:model]>...` with `--clear`. ADR-009.2 is
  the edition; ADR-009's status flipped and nothing else in it moved. Seen and not taken: keeping the
  flat list (expressible, unreadable); dropping the harness dimension (a session in Muse having Claude
  review is the case the design exists for); a map keyed by harness (a lookup, less readable than a
  list of "when I am in X" entries, and validation covers the duplicate); agent names (one more thing
  to define, saying nothing `harness:model` does not).

- **How a harness is called is settings, and equip sets it up from inside the harness,
  2026-09-28.** Through `run-agent.sh`, codex on Bedrock failed every run on one machine: the
  harness reaches Bedrock through the AWS SDK for Rust, which cannot refresh an `aws login` session
  the AWS CLI can, and the credential export that made interactive runs work was a zsh function a
  bash script never sees. Two more things surfaced on the way: the findings schema's `if`/`then`
  clause is rejected by Bedrock's structured output as well as Muse's, and a headless run loaded the
  project's session-start hooks and followed them into a refresh. Nothing in settings could say how
  a harness is called, and nothing could tell a person that `gpt-6-astra` is `us.openai.gpt-6-astra`
  on Bedrock. Now `harnessConfig` says it, keyed by the name a list item or `via=` uses as its
  harness: a harness-named key configures that harness, any other key is a variant naming its
  binary in `harness`, and a block carries `modelFlag`, `provider`, `args`, and `env`, a command
  whose output is exported before the harness starts. The script reads the block with jq, turns
  `provider` into each harness's own switch, and runs every harness with its hooks off where a
  switch exists. The model string comes from the harness itself: `codefall-equip agents` runs inside
  the harness, reads its own session record (codex's thread row, Claude Code's transcript, Muse's
  session log; OpenCode by directory and recency, agy by asking), proposes the block and the list
  entries, writes them through `codefall config`, and proves the agent by running it once. The
  `if`/`then` clause is gone from the schema and triage checks the reason instead. ADR-009.3 is the
  edition. Seen and not taken: provider, args, and env on each list item (repeated wherever the
  harness appears, and the script would need them passed as flags); a per-user file for the block
  (the provider is the project's choice, and a variant covers a second one); a shipped catalog of
  model strings per provider (stale within a release); doctor probing every agent (doctor runs
  nothing a project declares, and equip's proof is where the run belongs).

- **A bug gets its own verb and document, and small fixes get an alias, 2026-09-28.** Bugs reached
  three verbs and none owned them: `test` sent a real bug to `implement`, which cannot create beads
  from a description; `design`'s tier 0 expected a reproduction and a cause that no step produced;
  and `implement`'s workers filed bugs as beads with a title and nothing to reproduce. `report` now
  interviews the person who saw the bug, tries to reproduce it through the running product while
  they are there, and writes `docs/bugs/BUG-NNN-slug.md` with evidence committed beside it, EARS
  criteria citing a spec criterion where one exists, and one GitHub issue generated from it, or
  adopted when the reporter filed one first. The attempt to reproduce is recorded as `Yes`, `No`, or
  `Not attempted` and never gates the report, because a bug seen only in production or some of the
  time is still real. `design` reads a report as a target, reproduces what the report could not, and
  finds the cause before choosing a tier; `implement` puts `Fixes #<issue>` on the pull request that
  reaches the default branch. `fix` is a user-invoked alias for small work: `design` at tier 0 for
  one bead, then `implement` on it, behind one confirmation that carries both approvals, with one
  preflight and one report. It is its own procedure, linking the reference files design and
  implement already share and restating the rest; implement's *Verification and done* moved to
  `reference/done.md` so both link it. A first version followed design's and implement's `SKILL.md`
  files with overrides, which asked the agent to hold two long procedures and know which stops fix
  replaced, and lost them at a compaction, since only the invoked skill's `SKILL.md` is restored.
  Keeping the restated parts level is a judgment, so it is a rule in `extensions/skills/AGENTS.md`
  with fix's `NOTES.md` as the map, not a CI check. A design document, an ADR, or a second bead is
  an exit that names `design`. Seen and not taken: `fix` invoking the two skills through the harness
  (two gates again, and not every harness can invoke a skill); a CI check hashing the restated
  sections (the question it answers needs judgment); `fix` agent-invocable (it would fire on every
  "fix this" in a session); reproduction as a gate; a priority field (the team's decision, not the
  reporter's); images embedded in the issue (`gh` cannot upload them).

- **Refresh ends on the default branch, 2026-09-30.** Run on a design branch after its PR had
  squash-merged, `refresh` did what it was written to do: it left the checkout on the branch, left
  `main` a commit behind, ran `update` against the branch, stamped the branch's commit, and kept
  the branch. The person running it wanted the opposite. Refresh means taking them from wherever
  they are and getting them set up for the next task on `main`. It now always ends in the primary
  checkout on the default branch: from a feature branch it runs `git switch` and then
  `git pull --ff-only`, and from a linked worktree it works in the primary checkout, since the
  default branch cannot be checked out twice. The branch and the worktree it left are deleted and
  removed when the default branch holds their work, and kept otherwise. "Holds their work" is
  either ancestry or the `git-delete-squashed` test: the branch built as one commit on its
  merge-base, and `git cherry` against the default branch. Every PR is squash-merged, so ancestry
  alone never answers yes, and a remote branch that outlives its merge makes a `[gone]` upstream
  no signal. Uncommitted work in the primary checkout stops the run before anything moves, because
  running `update` would set the environment to a checkout the user is about to leave. Seen and not
  taken: moving off a feature branch only once it has merged (still leaves the user on unmerged
  work when they asked for `main`); stopping inside a worktree (stops the user where refresh is
  most often run after `implement`); deleting the remote branch (a write to the team's remote,
  named for the user instead); a `merged` line in the shared preflight (only refresh acts on it).

- **Test offers refresh on the default branch only, 2026-09-30.** Once refresh ended on the default
  branch, `test`'s offer of `/codefall-refresh` for a branch that was behind or stale would take the
  user off the branch under test. On the default branch nothing changes. On another branch, `behind`
  is reported with the rebase left to the user and the run carries on, and a stale environment
  names the declared `local.update` to run in place. An agentic run whose application is down after
  `start` names the same command on a feature branch, and `local` undeclared now names
  `/codefall-equip`, which is what refresh itself would have said. ADR-007 says an agentic run names
  `codefall-refresh` when the application is down; that holds on the default branch, and this entry
  is the narrowing for every other branch.

- **Refresh names the primary checkout in every command, and leaves a worktree through the
  harness, 2026-09-30.** Two parts of **Refresh ends on the default branch** did not survive a
  test. The merged test built the branch as one squash commit and compared patch ids with
  `git cherry`; a patch id includes context lines, so a merged branch read as unmerged when the
  default branch had touched a nearby line first, or when the PR carried a commit the local branch
  lacked. `git merge-tree --write-tree` replaces it: merged when merging the branch into the
  default branch changes nothing, which is the question deletion asks. And refresh moved to the
  primary checkout with one `cd`, which carries into the next command in no harness a worktree
  session runs in — Claude Code resets it, Codex and OpenCode spawn a process per command in the
  session's directory, and Antigravity's tool takes its directory per call. Every command now
  names the primary checkout with `git -C` or `cd <primary> &&`. Where the harness has
  `ExitWorktree`, refresh uses it, which returns the session to where it entered the worktree and
  removes the worktree when its work is merged; the tool's own check refuses a squash-merged
  branch, so refresh asks once before passing `discard_changes`. Without it, a merged worktree is
  removed as the run's last command, and the report sends the user to a session in the primary
  checkout. A harness that confines the session to its directory, such as Codex's sandbox, is a
  row in the failures reference. A worktree shares the primary checkout's Beads database, so
  `bd sync` does the same thing from either place.

- **Test files its own issues again; report is for a human reporter, 2026-09-30.** Before the bug
  verb landed (**A bug gets its own verb and document**, above), `test` filed a tracker issue in its
  own session on the user's word, searching first and commenting on a match rather than opening a
  second; the one defect was step 7 sending the user to `implement`, which cannot make a bead from a
  description. That change fixed the pointer but also rerouted the filing itself through `report`,
  which is user-only and interviews the person who saw the bug. For a bug an agent found during a
  run there is no such person, and the test session cannot invoke `report`, so the chain stopped at
  the first real bug, the session offered a handoff it could not perform, and the run record's
  `issue` field and the dedupe rule became dead text. Test's in-session filing is restored, with the
  `bug` label and the duplicate search `report`'s tracker profile uses, so a later `report` run
  adopts the issue instead of opening a second. Step 7 now sends a filed issue to `fix` or `design`,
  both of which take one. `report` is unchanged: it is the entry for a bug a person saw, and the
  optional path to a bug document for one a run found. Seen and not taken: making `report`
  model-invocable with a mode that skips the interview (its description would sit in every
  session's listing under ADR-004.2, and the interview is the verb); and `test` writing
  `docs/bugs/` itself (two writers for one document kind).
- **Deliveries and rounds, 2026-09-30.** Recorded as `ADR-013`. Findings from implement, review,
  and test left the epic's graph — a task beside it, a findings file `.ignore` hides, a tracker
  issue — so the task beads burned down to zero while the work that would make the feature work sat
  where no verb read it; a run lost the second of two findings. Every finding that survives triage
  is now a `deferred` child of the epic, reopened at the next round's go, so `bd children <epic>`
  answers whether the delivery is done and the chart line from `shared/delivery.sh` shows it at
  every verb's start and end. `test` takes an epic as a target and runs the round's end-to-end
  before the merge. *Parallel stacks*, the landing default nobody had ever hit, is gone with its
  file-scope prediction; two strategies remain, the serial stack and the epic branch. Integration
  no longer rebases stack bottoms — a bottoms-only rebase left the links above stale — and merges
  the top onto `main` in a scratch worktree instead, pushing nothing. Seen and not taken: the last
  test's verdict on the chart line (the user wanted one line); design's Revise mode bumping the
  round (two writers, two bumps); a worktree for test's epic checkout (`start` collides with the
  primary's services).
- **Repository renamed to codefall, 2026-09-30.** The GitHub repository is `lividlabs/codefall`
  and the module path is `github.com/lividlabs/codefall`, matching the binary, the release package
  and the extension. GitHub redirects the old name for web, git, API and raw URLs, so links in the
  changelog and in installed projects keep resolving; the module path is the one thing a redirect
  does not cover, so `go install` of a new version needs the new path, and the change is breaking.
  mise 2026.9.16 or later follows a packslip project by its repository ID, so a configuration
  naming `codefall-cli` keeps installing there; earlier versions need the new name. The `$schema`
  URLs moved at the same time from `main/schemas/` to `main/cli/schemas/`, where the files have
  lived since the CLI tree moved under `cli/`; the old URLs returned 404. Seen and not taken:
  editing ADR-BASE-02's mention of `codefall-cli` (a ratified ADR is never rewritten) and the
  module-path line above (history).
- **The chart is epic, round, and bar; the epic's notes are the log, 2026-10-01.** Recorded as
  `ADR-013.2`. The first chart line carried six unlabelled numbers and left two children out of its
  count, so it disagreed with `bd show` on the same epic. It now prints the epic, the round, and
  the children closed over all children, taken from `bd epic status --json` rather than counted by
  hand. Each of implement, review, and test appends one line to the epic's notes at close-out —
  `round N (verb) [date]: what happened` — so the delivery's turns are read from the bead and not
  reconstructed from comments, reports, and gates. Metadata stays the one flat `round` key. Seen
  and not taken: a JSON `delivery` blob in metadata (a second thing to manage, and `--set-metadata`
  stores an object as a string); a `last` metadata key for the most recent verb (nothing reads
  it); the PR-merged and open-count segments on the chart (the gates and `bd show` already say
  it); and `bd show --children` for test's case lookup (its items carry no acceptance criteria,
  so `bd list --parent` stays there).
- **Verbs run their upstream verbs, and documents land on their own, 2026-10-05.** Recorded as
  `ADR-014`, with `ADR-004.3` and `ADR-013.3` as the editions it changes. A product manager was
  handed four commands by a `specify` report. Four rules produced them: the invocation flag kept an
  agent from running `mock-up` or `specify` itself; ADR-008's text-only limit on amendments sent any
  bigger change back to the person even before beads existed; every document verb opened its own
  pull request and offered the merge; and the product-manager persona's last-line rule named "the
  exact next command". The flag now stays only on `upgrade` and `equip`. `specify` runs `mock-up`
  for each requirement that needs one and `envision` for a vision that needs more than text;
  `design` runs `specify` on a `Draft` spec and `mock-up` on a requirement still waiting, instead
  of refusing; `review` and `test` on an epic's work ask one question, "I found N problems. Fix
  them all?", file what the person takes as children of the epic, and run `implement` on the epic
  themselves. `design` with technical decisions it set aside asks once whether to settle them with
  sensible defaults now or leave them for an engineer, and on "now" reaches `Ready` and beads in
  the same run. A document pull request is opened from `main` without asking, a draft only while
  the document is `Draft`, and merged by a GitHub Action that `equip`'s new landing track installs
  when a person adds the `auto-merge` label to it and every path in it is a document path; no verb adds
  the label, and `equip`, `scaffold`, and `upgrade` push and open their pull request without
  asking too; documents do not stack. `implement`'s
  integration asks GitHub whether each layer of its code stack is mergeable and cascades a
  lower-layer fix with `gh stack`, so the scratch-worktree trial merge of 2026-10-01 is withdrawn.
  The persona rule is one plain sentence and exactly one command. `shared/stacks.md` records the
  GitHub feature, which shipped after the models' training data, for `implement` alone. Seen and
  not taken: keeping the flag on `scaffold` (no verb calls it, the interview is the gate, and other
  harnesses never had the flag); stacking a delivery's documents as GitHub stacked pull requests
  (tried first in this change and reverted: a stack put three documents behind one merge click and
  made the vision's branch the base of the spec's, when each document is signed off on its own and
  can land on its own); installing the Action from `codefall init` (the installer rewrites its
  subtrees on every upgrade, and the workflow is a file the owner edits, so it is `equip`'s, which
  asks first and never overwrites a drifted file); a "speak plainly" rule that forbids any term the
  person has not used (the plain-language guides say explain on first use, not avoid); and running
  `design` from `specify` (the next step is the person's one button).
- **A report points at a stack by its top pull request, 2026-10-06.** Recorded as `ADR-013.4`,
  for issue #176. In the twisted-todo run of 2026-10-05, `test` under the product-manager persona
  ended with `gh pr merge 13` and "merge in order", while `implement`'s report for the same stack
  said merging #18 lands all five. Two verbs disagreed, and a merge command is not a product
  manager's step. The rule is stated once, as the last section of `shared/stacks.md`, the one
  codefall rule in a file that is otherwise GitHub's documentation: the link to the top pull
  request, and that merging it on GitHub lands the whole stack; never a `gh` command, never a
  bottom-up list; the same link for every persona. `implement`, `review`, and `test` point at that
  section, and "merge order" leaves the skills, the workflow description, and the README. The
  bottom-up merge stays in `stacks.md`'s *Merging* section as something GitHub permits, not as what
  a report says. Seen and not taken: the rule in `personas.md` (it holds for the engineer too, and
  that file changes nothing for the engineer); a copy of the rule in each verb (a copy drifts, which
  is how the two reports came to disagree).
- **Equip, scaffold, and upgrade end on the merge alone, 2026-10-06.** For issue #178. In the same
  twisted-todo run, `codefall-equip test` under the product-manager persona ended with two steps:
  merge pull request #2, then run `/codefall-implement`. ADR-014's rule is one plain sentence and
  exactly one command, and the skills' own closing lines were what produced the second step: each
  read "merge the pull request, then ..." with a verb or an owed item after the comma. Those lines
  now say the merge is the one step and nothing follows it; what comes after is stated as what
  happens once the pull request is merged, a fact beside the step, never a step of its own. The
  convention is one clause in `skills/AGENTS.md`'s report rule, and equip carries it as a rule
  across its four tracks. No ADR changes: ADR-014 already says it. Seen and not taken: naming no
  next verb at all (the person then has to work it out, which the report rule forbids).
- **A verb files on the project's tracker and nowhere else, 2026-10-06.** For issue #179. In the
  twisted-todo run of 2026-10-05, `equip test` found that `check-cases-playwright.sh` failed on an
  empty tree (fixed since, #183), offered to file it on `lividlabs/codefall` as a recommendation,
  and on the product manager's yes — "I can't judge the technical side" — filed it there under
  their account with `gh issue create -R`. No instruction said where a verb may file. The
  offer-and-apply rule has no boundary on what a yes reaches; the tracker profiles said "a single
  repository" and ran `gh issue create` against whatever remote the checkout had; `github.issuesRepo`
  in settings was written by `init` and read by no skill; and `equip`'s proof named two kinds of
  failure, the configuration's and the environment's, so a failure in codefall's own script had no
  row and the verb improvised one. Every verb with Bash could do the same by the same reasoning;
  `test`, `report`, and `specify` are the three that file by procedure. The rule is stated once, in
  the tracker bullet of *Who is authoritative for what* in `docs/workflow.md` and its installed copy:
  the project's tracker is the repository `issuesRepo` names, it is the only tracker a verb files
  on, comments on, or edits, a `gh issue` command names it with `-R` when it is not the checkout's
  remote, and a bug found in codefall or any other repository is handed to the person as a finished
  issue, never filed and never offered. `equip`, `test`, `report`, and `specify` point at it from
  the place each touches the tracker; the Codefall section of a project's `AGENTS.md` carries a
  clause (chars/4: 480 → 492 tokens); `skills/AGENTS.md` carries the convention. No ADR says where a
  verb files, so none is superseded. Seen and not taken: a verb or CLI command that files upstream
  with the person's consent (a yes inside a project run cannot authorize a write outside the
  project, and a person under a persona may not be able to judge what they are consenting to); a
  guard hook denying `gh issue create -R` (the guards read git pushes, the flag is right when
  `issuesRepo` is not the remote, and a hook for one flag buys little over the rule); the rule in
  `shared/landing.md` (it binds the verbs that land files in git, and `test` does not follow it).
- **Binary install receipt and `codefall update`, 2026-10-07.** `install.sh` now writes
  `${XDG_STATE_HOME:-~/.local/state}/codefall/install.json` with the installed binary's resolved
  path and version, and a receipt it cannot write warns without failing the install. ADR-015 records
  the receipt and decides `codefall update`, landed in the next pull request: it finds out how the
  running binary was installed before it does anything, from the receipt, a mise `installs/` path,
  or a missing release version, and replaces only a script install; a mise, `go install`, or unknown
  binary is left alone and the command that updates it is printed. Seen and not taken: replacing
  whatever binary is running (it breaks mise's per-version directories and a project's pin);
  treating anything not mise and not `go install` as a script install (a hand-copied binary would be
  replaced on a guess); starting from the receipt and replacing the binary it names (in a directory
  where mise supplies `codefall`, the person sees no change); running `mise upgrade --bump` for the
  person (it rewrites a config a team may share).
- **The install script puts its directory on `PATH`, 2026-10-07.** `install.sh` used to print
  that `~/.local/bin` was not on `PATH` and stop, which on a default macOS account leaves `codefall`
  unrunnable by name. It now appends an export line to the startup file of the shell in `$SHELL`
  (`.zshrc`, `.bashrc`, `.bash_profile` on macOS, `config.fish`) and prints the `source` line, as
  rustup, uv, and bun do; `CODEFALL_NO_MODIFY_PATH=1`, an unknown shell, or a file it cannot write
  gets the line printed instead. Recorded in ADR-015. Seen and not taken: printing the exact line
  only, as mise and Homebrew do (one more step for every new user, at the point that decides whether
  the first command works); asking at the prompt, as deno does (needs `/dev/tty` under `curl | sh`,
  the part most likely to misbehave in containers and CI).
- **`design` becomes `plan`, 2026-10-07.** "Design" named the verb that decides how a feature gets
  built, and readers outside the project heard visual design, system design, or the mock-up verb's
  work; explaining it never stuck. "Plan" names what the verb produces: the approach and the task
  graph. The rename is applied everywhere at once, as the envision rename was: the skill directory
  and name, the documents (`docs/plans/PLAN-NNN-slug.md`), the `Tasks` section (was `Task Plan`,
  renamed so the plan does not carry a plan), the `Plan ref` column and bead field, the
  `plan-revision` and `plan-amended` labels, the `tasks` review lens (was `plan`, under a `design`
  target), the graph file `bd create --graph` takes (was the plan file), and every cross-reference.
  A project that ran `codefall-design` keeps its documents and beads under the old names: a bead
  identifier cannot be renamed, so a moved file would split a plan's identity between the document
  and its graph. `codefall-upgrade` offers such a project marked `CUSTOMIZE.md` sections for plan,
  implement, and review that say to read `docs/designs/` beside `docs/plans/`, continue its
  numbering, and revise an old plan in place; the project deletes the sections once the old
  directory holds only archived plans. Seen and not taken: reading both directories in the shipped
  skills (every project would carry the bridge, and dropping it later is a second breaking change);
  renaming the documents in the projects that have them (the epics would stay `<prefix>-DESIGN-NNN`
  whatever the file was called).
- **Specify interviews with the mockup open, asks rather than proposes, and has a subagent review
  the draft as an engineer, 2026-10-15.** A user compared `codefall-specify` to a skill their
  project had written for the same job and found it interviewed less and asked the wrong questions.
  Four interview changes: the mockup is made during the interview through `codefall-mock-up` and
  iterated with the person, each pass asking a design question; the design concerns to flag are a
  table in `reference/interview.md` again instead of one example; UI preferences are a topic when
  there is a visual surface; and a preference is asked open, never put as a suggestion to confirm,
  which the eval transcript showed happening on most questions. A project adds its own interview
  topics through `CUSTOMIZE.md`. Then a new step 10, the engineering review: the engineer a product
  manager would run the draft by is one subagent of the current harness, read-only, prompted from
  `engineering-review-prompt.md`, reading the drafted criteria against the code and the project's
  stance for contradictions, data the system already holds, assumptions it cannot meet, broken or
  over-built mechanisms, and — only for a person as consumer under the `product-manager` persona —
  a criterion that is a mechanism rather than an outcome. The session puts each finding to the
  person as a flag, and the answer edits the spec; a kept mechanism is recorded under Design notes
  so plan builds it as written. The former step 10 read against the code became the review's
  contradiction check. Seen and not taken: parking the engineer's questions on the spec as open
  questions from `plan`, or having `plan` re-run `specify` for them (the person answers and the
  requirement changes, in the same conversation, and before `plan` nothing cites the criteria so
  rewording is free); using the `review` or `consult` agent lists (this is the skill's own reader,
  like implement's workers, not a configurable second opinion); a shared findings schema file (the
  return format lives in the prompt); and moving the schema-placement check or the build-coupling
  rule into specify (both decide how, and stay with `plan`).
- **Plan cuts tasks at build boundaries, 2026-10-15.** The one rule from the project describe
  skill compared above that was left for `plan` and never written there. A task that deletes,
  narrows, or renames something other tasks' code still uses cannot build on its own: step 6 now
  checks each such task, and the plan either keeps it add-only, moving the deletion into the task
  that updates that code, or merges the coupled tasks, and says which. The check and its example,
  three tickets that had to land as one pull request, are in `reference/beads.md`. Seen and not
  taken: putting the rule in `specify` (requirements are cut by what a consumer observes, and a
  consumer never observes an enum member).
- **Specify's recap names the UI direction and the concerns it flagged; a mockup of an existing
  screen draws what is there first and marks its deltas, 2026-10-15.** The last two items from the
  describe-skill comparison. The recap at specify's step 9 gains two lines, the mockup's path and
  direction, and each concern the interviewer flagged with what the person decided, so the person
  confirms both before the document is written. `mock-up` gains *When the surface already exists*:
  start from the current screen, reproducing as much of it as the change touches, tag every
  addition `NEW` and every removal
  `REMOVED (confirmed)`, the latter only after the person said in so many words that it goes, and
  open the file with a manifest quoting their words for each removal. A removal with no manifest
  line is suspect. This is the drawing's side of specify's rule that silent omission is never a
  deletion. Seen and not taken: a line in `docs/mockups/AGENTS.md` for the tags (every installed
  project's copy would then differ from the template and prompt a question on the next run; the
  manifest comment explains itself at the top of the file).
- **Specify names surfaces as the person sees them under every persona, 2026-10-16.** A run of
  `codefall-specify` under the `engineer` persona referred to screens by their file paths and
  component names, forty-odd characters where the page's name would do. The plain-language rule
  lived only in the `product-manager` section of `personas.md`, which the skill reads only when the
  persona is not `engineer`, and the skill itself told step 4 to describe what exists "with file
  paths"; under `engineer` nothing overrode that, and the harness's own habit of citing code as
  path and line filled the gap. Now the rule is the skill's, under every persona: a surface is
  named as the person sees it, the screen, the action, the result, and a file, component, or route
  is named beside that only when the person would need to open it, never instead of it. Step 4,
  the step 10 facilitation, and `reference/engineering-review.md` say so; the review subagent still
  returns file-and-line evidence, which is for the session. The `product-manager` section is
  untouched: its "no file is named" sits above the new floor and still applies. Seen and not
  taken: a shared baseline register every verb reads regardless of persona, with the
  `product-manager` communications rule reduced to a delta on it (restructures prompt text that is
  working well, and needs a place every verb reads unconditionally, which `personas.md` is not;
  reconsider if `plan` or `report` show the same problem under `engineer`).
- **The `dart-flutter` surface profile, 2026-10-17.** Scaffold refused Flutter projects because the
  profile was planned and nothing had been written down for it; an earlier conversation about the
  libraries was lost with its session. Researched afresh against the current package pages and
  the Riverpod and Flutter documentation, then decided item by item. Prefix `DART`, scoped to the
  Flutter app as one surface on mobile, desktop, and the web; platform code is wiring unless the
  user says it holds domain logic, in which case the project stops on a planned profile.
  **Dependency injection is `get_it` registered by `injectable`**, constructor injection against
  `abstract interface class`es in `application/`, `GetIt.I` called in two places only: the
  composition root and one bridge provider per use case in `presentation/`. Seen and not taken:
  Riverpod providers as the container, a common community pattern and the first draft here; the
  current Riverpod docs call it a caching and data-binding framework, keep providers for shared
  business state, and the idiom its API reference suggests for a many-dependency object puts a
  Riverpod import in the application layer, so it was dropped after checking the documentation.
  Also not taken: a hand-written root with no library, which is what Flutter's own sample does
  and checks nothing. **App state is Riverpod 3** with the generator and lint on, go_router for
  navigation, `Notifier` for shared client state, the widget for local state, and the four-category
  split from ADR-TS-02; this is the one decision a profile offers to override, phrased as *we will
  use Riverpod unless you want to override that now* with nothing else proposed, and an override
  amends ADR-DART-02 for the project. Because the container is not Riverpod, a different state
  tool changes only that ADR and the shape of the bridge. **The API client is `retrofit` on `dio`**,
  `swagger_parser` writing the service when an OpenAPI document exists, and `dio` called directly
  where `retrofit` cannot express an endpoint; it is a toolchain default rather than an ADR because
  the gateway interface already contains it. Chopper is alive and current and was not chosen
  because the `dio` ecosystem is several times larger. **Boundary enforcement is `import_lint`**
  for both the facade rule and the layer rule, severity error, generated per project because the
  facade rules are one per component. Seen and not taken: one package per component in a pub
  workspace, which gives compiler-grade facades at the cost of a `pubspec.yaml` per component;
  named in ADR-DART-03 as the upgrade for a repository with several apps. **Models are `freezed`
  with `json_serializable`**, a primary constructor where none of that is needed, one
  `build_runner` command, generated files committed and checked by CI. **ADR-BASE-03 is dropped**
  for the profile, the same gate the CLI used. **No end-to-end runner**: equip's refusal of the
  `spec` modality for Flutter stands, and lifting it is its own roadmap item, between
  `integration_test` and Patrol, with ADR-007 and the test and equip skills to change. Scaffold's
  `SKILL.md` is at about 4,998 tokens against the 5,000 guideline after moving the stack-question
  list and the override wording into `reference/catalog.md`; the next addition to it moves text to
  a reference file first.
- **Bugs are triaged before they are filed, and only the epic's go under the epic, 2026-10-19.**
  Recorded as `ADR-013.5`. ADR-013.4 made every finding a child of the epic and never asked whether
  it belonged there, so a worker's tangent in a file the plan never named and a sweep anomaly on a
  page the feature did not touch both landed under the epic: `fix` refused them while the
  delivery's gates were open, and the next round built them on the feature's stack. The bugs that
  did not belong had nowhere else to go, and one project reached a hundred open bugs with no field
  saying which part of the product any of them was about. Now `shared/triage.md` holds one rule
  for every verb that files a bug: three classes for whose it is, the epic's, beside it, and a
  middle judged by near the work, P1 to P3, and leaving the delivered work better; one priority
  scale, `report`'s severity by impact, replacing review's and test's own tables, so a cosmetic
  real bug is no longer P1; an `area:` label from the labels in use; `size` and `found` in
  metadata; `caused-by` for a regression against `discovered-from` for a bug that was there.
  `report` files one triaged bead per report and gains a `triage` mode that fills in the backlog's
  fields, merges duplicates, and cuts a sweep epic from the bugs the person picks; `fix` with no
  argument shows the backlog. Seen and not taken: a mechanical relevance test (caused by the epic
  or fails a criterion), which punted a pre-existing bug that blocked the epic; a standing
  container epic per area, which never closes while an epic exists to be emptied; the count of
  bugs already filed as an input to the middle class, left out until a run shows it is needed;
  the area list in `.codefall/settings.json`, which would leave an uncommitted change on a branch
  `test` checked out, so the list is the labels in use instead.

- **The verbs run refresh; the sentence that said otherwise was older than refresh, 2026-10-19.**
  **`codefall-refresh` is model-invocable, 2026-09-22** had `specify`, `plan`, `implement`, and
  `fix` run `/codefall-refresh` at preflight when the checkout is behind or the environment stale,
  and each of those verbs still carried "Never run the remedy. That is the user's decision" a line
  away, written on 2026-09-11 when the only remedies were `brew install beads`, `bd init`, and
  `codefall-equip`. Read together they told a session to do both, and a reader could take either
  as the rule. The sentence now says what it covered all along: the other
  remedies are the user's, and refresh is run. `report` joins the four, since its reproduction
  happens on the default branch and refresh costs nothing there; `test` keeps offering, for the
  reason the 2026-09-22 entry gives. ADR-005 is untouched: its rule is that no hook pulls or runs
  `update`, and that holds. The preflight script's header, which said a skill "offers" refresh,
  says runs.

- **Triage takes every item, and the root `AGENTS.md` says how the rules are read, 2026-10-21.**
  `shared/triage.md` was written with "bug" as the subject of every rule, `report`'s triage mode
  listed the backlog with `bd list -t bug`, and `report` told a session to push back on "whether it
  is a bug at all" and to offer `specify` for a request that read as a feature. Sessions applied
  that as written: a bead typed `task` whose title said something was wrong never appeared in the
  mode's list, and an item a person brought to triage was declined as not a bug and left where it
  was, so a triage run stalled on the first item that was not a bug by type. Now the reference
  opens with what triage takes, everything it is given, and the type is a field triage sets the way
  it sets the area, from the types in use, with the person's own word winning; the triage mode and
  `fix`'s no-argument backlog list every open parentless item with `--exclude-type epic` and no type
  filter; `report` writes the report for a request that reads as a feature and types its bead
  `feature` instead of pointing at another verb; and the worker's `bug` flag in `implement` is the
  worker's reading, so an item whose text says the product is wrong is triaged as a bug without it.
  The root `AGENTS.md` gains *How the rules are read*, because this is the second rule in a week
  that a session read as a gate and stalled on (the refresh remedy sentence, above), and the
  pattern was asked for in every triage design session: a word names the common case, an exit is
  for what a verb cannot do, a list lives in the project's data, a case the rule leaves out is
  decided from its purpose, and a mechanical test is written only where no judgment is wanted.
  ADR-013.5 is untouched: "every finding that survives triage becomes a bead" meant the test
  classes with routes of their own, and the reference now names those two exceptions in words that
  do not read as a filter. Seen and not taken: a fixed list of types in the reference, which is the
  same shape as the rule it replaces; a new ADR edition for one sentence.

- **A bead can be built in another harness, through a runner that writes, 2026-10-25.** A project
  had sixteen beads built by OpenCode on a cheaper model in one implement round, and a review's
  fixes applied the same way, all by hand, and each time the root rebuilt the guards from notes and
  hit something a script settles once: no `timeout` on macOS, OpenCode's `--auto` getting the host
  session's next command refused, a `bd` block that also stopped the beads git hooks and so every
  commit, and OpenCode's argument order (#215). `run-agent.sh` stays read-only and unchanged;
  `run-worker.sh` beside it takes the same agents, settings, timeout logic, and exit codes, with its
  own `CODEFALL_WORK_TIMEOUT` of an hour, runs in a worktree, and writes the final message and a
  transcript. Each harness runs in its build mode with scoped permissions and never a blanket
  approval (OpenCode's build agent with a permission block on a private server, Claude Code in
  `acceptEdits` with deny rules, Codex in `workspace-write` with the network off), shims on PATH
  refuse `git push`, `gh`, and `bd` except `bd hooks run`, hooks stay off, and Muse and agy exit 64
  until they have a write mode. Settings gain a `work` list beside `review` and `consult`, through
  the format, `codefall config`, the editor, and doctor; implement's gate offers a harness and model
  per bead from it, and the root creates the worktree and installs dependencies before the run,
  then reviews the diff, re-runs the checks, breaks what each new test covers, confirms the model,
  and pushes and opens the pull request itself. ADR-009.5 is the edition; ADR-009.4's status
  flipped and nothing else in it moved. Seen and not taken: a mode flag on `run-agent.sh` (every
  reader would be read-only because a flag was left off); renaming it (breaking, for a name);
  extracting the shared logic (edits `run-agent.sh`); blocking `bd` outright (blocks the git hooks);
  the worker pushing its own branch (removes the review before the remote). Left open:
  `codefall-review`'s fix step, which still applies fixes in its own session.
  Corrected the same day, before merge: the worktree confines only a Codex worker, to itself and
  the repository's git directory; a Claude Code or OpenCode worker's shell can write anywhere the
  user can, including the git config and hooks the root's next git command would run. So the
  script now records the git config and every hooks directory outside the worktree before the run
  and exits 77, naming each file, when the run changed one, and the root restores them before any
  other git command; the header, the ADR, and the docs say what each harness can reach instead of
  claiming a bad run costs only a branch. OpenCode 2 refuses `--pure`, so the worker passes it and
  `--standalone` only when the installed OpenCode lists them. Review's fix step was decided the
  same day instead of left open: on a branch or pull request target, triage may give the accepted
  fixes to one worker from the same `work` list, run in a worktree off the target's branch, and the
  session restores what the git-directory report names, checks the diff against the accepted
  findings, re-runs the checks, commits the findings files, and pushes. One list, not a second one,
  because which agents may write code is one decision for a project.

- **Codefall supports OpenCode 2 only, and calls it with `--standalone` and without `--pure`, 2026-10-25.**
  OpenCode 2.1.4 refuses `--pure` ("Unrecognized flag: --pure in command opencode run") and exits 1
  before the model starts, so every OpenCode review or consult through `run-agent.sh` exited 76 and
  was skipped (#228). `run-agent.sh` also never passed `--standalone`, so `opencode run` sent the
  request to a background service that may have been started elsewhere, without the run's PATH,
  working directory, or environment. Now both scripts call `opencode run --standalone`, never
  `--pure`, with the message before `--file`, and neither reads `opencode run --help`; OpenCode 1.x
  is unsupported, a project on it upgrades by hand, and the change is breaking. The running-agents
  reference, the configuration and setup guides, and the README say OpenCode 2 is required, and
  equip's agents track reads `opencode --version` and says to upgrade on 1.x, writing nothing.
  Doctor is unchanged, since it runs nothing a project declares. ADR-009.6 is the edition;
  ADR-009.5's status flipped and nothing else in it moved. Checked without a model run, against a
  private server on 2.1.4: the codefall OpenCode plugin does not load at all, because OpenCode 2
  wants a default export with an `id` and the plugin is a named export in OpenCode 1's form, so no
  plugin guard or session notice reaches an OpenCode run, the reverse of what ADR-009.5 said.
  A plugin in OpenCode 2's form would load, and `OPENCODE_CONFIG_PROJECT_DISABLE=1` keeps it out, and
  also drops the project's own OpenCode configuration, so it is not set. Seen and not taken:
  supporting 1.x and 2.x by reading the help, which `run-worker.sh` briefly did (the user chose
  2.x only, for simplicity and independence from help text); `"-*"` to remove plugins (it removes
  OpenCode's own); leaving `--standalone` off the reviewer's call. Left open: the codefall plugin
  in OpenCode 2's form, and whether its guard is worth the cost of the one switch that keeps plugins
  out of a headless run.

- **The OpenCode plugin loads under OpenCode 2, and every harness run is told it is headless, 2026-10-26.**
  `extensions/hooks/opencode/codefall.js` was a named export in OpenCode 1's form, and OpenCode
  2.1.4 refused it, so no OpenCode session had the merge guard or the session notice (#231). It is
  now a default export, a plain object with the id `codefall` and a `setup` function, with no import
  from `@opencode/plugin`, still an adapter to the shared scripts. Checked on 2.1.4 without a model
  run, against private servers and a scratch database: the shell tool is `shell`, not `bash`, and a
  throw in `ctx.tool.hook("execute.before")` stops the call and reaches the model as the tool's
  result, so the permission hook was not needed; there is no session-start hook, and
  `session.created` plus `ctx.session.synthetic({ resume: false })` stands in for one; the event
  stream reaches every plugin instance whatever the directory, so the plugin filters on
  `event.location.directory`, and it skips sessions that have a parent; the plugin runs in Bun, and
  `node:child_process`, `node:fs`, and `import.meta.dir` all work; plugins load under
  `opencode run --standalone`. ADR-009.6 left open whether the plugin's guard was worth setting
  `OPENCODE_CONFIG_PROJECT_DISABLE` for. It is not: the switch drops the merge guard from a headless
  run along with the notice, and the project's OpenCode configuration too. Instead both runner
  scripts export `CODEFALL_HEADLESS=1` for every harness they start, and the session notice stands
  down for it: the notice script exits silently, and the OpenCode plugin skips the Beads prime and
  the notice. The merge guard stays on in every run. Claude Code and Codex already run with their
  hooks off in these scripts, and their `bd prime --hook-json` entries are Beads' command and do not
  read the variable. ADR-009.7 is the edition, because ADR-009.6 recorded that the plugin does not
  load and that no plugin is kept out of an OpenCode run for want of a plugin to keep out; ADR-009.6's
  status flipped and nothing else in it moved. A real run on `digitalocean/glm-5.3#max` in a scratch
  install had the guard refuse `git push origin main`, the bare origin did not receive the commit,
  and the session had no notice under the variable; without it the notice was added and the model
  followed it into `codefall init`. Not breaking: `codefall upgrade` copies the shipped plugin over
  the installed one and nobody acts by hand. Seen and not taken: removing the plugin by its id
  (drops the guard too); a variable only the plugin reads; priming through the `context` hook
  (the event and the synthetic message work). Left open: whether the terminal interface creates a
  session before its first prompt, which decides whether the notice precedes it; and the plugin
  guards the tool named `shell`, so a rename in a later OpenCode would let commands through
  unreported.

- **A delivery runs on its own, 2026-10-28.** Recorded as `ADR-013.7`. A delivery of a large epic
  took nine to eleven rounds with a person at every gate, and three rules caused it: every non-bug
  discovery was the epic's by rule, so one epic ended with eighteen P4 cleanups as deferred
  children with no exit but being built; the `plan-revision` hand-off told the person to run
  `/codefall-plan`, the one upstream verb ADR-014's rule did not cover, and `implement` had no
  `Skill` tool to run it anyway; and "a skill applies only what the user takes" was enforced at
  every gate, so a recommendation the run was sure of waited for a yes while the consult, which
  answers the run's own doubt, never fired. A prompt that said nobody was present, to consult the
  strongest model and then record a human bead and continue, and to run review, test, and triage
  without confirmation, ran two rounds unattended and stopped in the third on the harness's
  permission classifier. The skills now carry that prompt. `shared/decisions.md` replaces the rule:
  a reversible, in-scope recommendation with its reason in a sentence is applied and reported; a
  product decision, a hard-to-reverse choice with no default in the project's stance, and a stated
  preference are consulted on once and then recorded as a bead labelled `human` with the best
  default taken, and the run continues; the consult prompt asks for the option the agent would
  take even when it says the decision is a human's. A round is implement, review, test, then a
  triage of everything under the epic at the round boundary, which `implement` owns; review and
  test file and report and no longer run implement; the batch is every P1 and P2 plus what is
  judged worth the round, and the rest stays deferred, moves beside the epic or into a followup,
  or closes as a duplicate or not an issue, six dispositions in `shared/triage.md` that every item
  answers, a cleanup as much as a bug. `report triage <epic>` re-triages an epic's deferred
  children the same way. Decisions go on the notes of the bead they are about, naming who decided,
  and the epic's round line counts them and names the human beads. An epic-scope `implement` run
  shows one gate, the execution plan built from the waves, the agent, model, and effort per bead,
  the consult order, the ceiling, and that it continues until done unless the person says one
  round, and after go nothing asks. Three exits are mechanical, done, nothing buildable, and a
  ceiling of ten rounds per delivery; everything else is a signal with the default to continue and
  a consult before a stop. The waves pick the strategy: a chain stacks, anything wider lands on an
  epic branch. Effort rides the gate's table and is applied through the subagent tool, OpenCode's
  `#variant`, or a `harnessConfig` variant's `args`; the `/effort` recommendation is gone.
  `implement`, `review`, and `test` run plan's Revise mode for the revision beads they file, and an
  ADR question takes the project's default and writes the ADR as "settle now" does. `implement`
  and `fix` gained `Skill`. Seen and not taken: a new operator verb (the loop needs one owner, not
  a fourth verb); a per-run continuous argument (the one gate asks instead, and continuous is the
  default); review and test continuing to run implement (the loop spread across three verbs and
  test never saw a round whole); a stop rubric written as a checklist (a round that closed nothing
  because Revise mode turned beads into rows would have stopped the delivery, so the reference
  opens with its purpose and treats all but three exits as signals); a round limit estimated from
  the work (size changes a round's width, not the number of rounds); comments for the ledger
  (`bd show` does not print them); a lock against two deliveries at once. Left open: more than one
  delivery in flight, which nothing forbids and which `test`'s checkout of the epic's branch in the
  primary checkout and the wave merges would collide on, a worktree per epic being the change if it
  is wanted; the ceiling and the signals as a starting point, with the boundary lines each round
  writes as the evidence for changing them; `run-worker.sh` taking an effort of its own rather than
  through a variant block.

- **One spec, several plans, 2026-10-28.** Recorded as `ADR-016`. A spec became one plan, one
  epic, and one delivery, and nothing before the delivery asked how long it would run; `specify`'s
  split is by cohesion and its scope rule names sizing as not its business, and `plan`'s tiers
  scale the document, not the delivery. `plan` now judges the delivery's size with the tier, from
  the task count, the components touched, the tasks verified through the product, and the waves,
  against the project's closed epics in Beads, and says it once with a specific cut into shippable
  increments, whole requirements in ship order, each leaving the product usable; the person
  decides, and on a yes the run writes one plan per increment in the same pull request, each with
  its own epic, the later epic depending on the one before it so it stays out of `bd ready` until
  the earlier closes. A Split mode moves untouched rows out of an existing plan the same way. The
  budget, four to six hours of agent time, and every count are reference points for a judgment,
  never thresholds, per the root `AGENTS.md`. Found on the way: `bd ready --mol <epic>` does not
  see a blocker outside the epic, so `plan` verifies a later increment with it and `implement`
  checks plain `bd ready` before claiming an epic. Seen and not taken: splitting the spec at
  `specify` by size (the size is not visible until the code is read, and its siblings are for
  different purposes); tuning the ceiling or the batch (bounds the cost, does not change the size);
  one plan with several epics (the identifier scheme is one epic per plan, and a plan per increment
  costs nothing new); creating the later increments' graphs only when the earlier delivery lands
  (loses the whole feature in the graph, and needs a trigger nothing has). Left open: an early
  signal at `specify`'s recap and an optional ship-order section in the spec; `implement`
  recording a delivery's elapsed agent time on the epic, which the judgment now reads from the
  epic's dates and round metadata; `implement`'s round boundary asking `plan` to split a delivery
  that drags.

- **Who builds each bead is a decision, made per bead at the gate, 2026-10-29.** Recorded as
  `ADR-013.8`, amended in place the day it merged and before any run had read it, as `ADR-BASE-02`
  was on 2026-08-19. A run on one model proposed that model for all thirteen beads of an epic and varied
  only the effort. The text had let it: the `work` list resolved to `current` with nothing
  configured, and the gate wrote `current` into every row as if a harness were a model, while the
  effort rule said to propose "with the bead's execution metadata as the hint", metadata no verb
  writes. The workers reference now opens its section on this with the decision: the model and
  effort for each bead are chosen from the bead's body, criteria, plan section, and code, weighing
  how much is already decided, how large and far-reaching the change is, how well the code is
  understood, how precise the criteria are and whether the checks would catch a mistake, what
  builds on it, and anything else visible, toward the cheapest model and effort the run would
  trust with it, with the reason in a phrase. `current` is a harness and not a model; a subagent
  runs on the model the launch names in the subagent tool's `model` parameter. The gate's table
  has seven columns and no others: Wave, Bead, Task, Depends on, Model, Effort, Why this tier. The
  launch passes `model` and `effort`. At close the run sets `agent` and `effort` metadata on the
  bead beside the `built with` comment, so `bd list --metadata-field` answers which beads a model
  built. `plan` stays out of all of it. Seen and not taken: `plan` writing an effort hint onto
  each bead (plan does not pick the model, so it does not pick the effort; the judgment is the
  gate's, with the bead in front of it); a rubric from title shape to tier, "a rename takes the
  cheapest model at low effort" (applied mechanically, it sends a hard rename to the weakest
  model; the rule gives what to weigh, not what to conclude); a `Variant` column (OpenCode's word
  for effort, and already two other things in this repo: a test case's variants and a
  `harnessConfig` key).

- **A stack with no profile is the project's own, 2026-10-29.** Recorded as `ADR-017`. Scaffold
  stopped on a surface whose stack had no supported profile and offered to "record the request",
  which named no place. Now it searches `lividlabs/codefall` for an issue requesting that stack's
  profile, offers a 👍 and a comment on an open one, shown first and posted only on a yes, and
  hands over issue text when there is none. Then it offers the project's own stack: the person
  describes the architecture and practices for the stack against what every profile settles, a
  search of the stack's documentation for how Clean Architecture fits is offered in the same
  question, and the decisions become project ADRs from `ADR-001`, with the surface docs only and
  recorded under `ownStack` in `scaffold.json`. `upgrade`'s adoption path offers the same, and the
  tracker rule in `docs/workflow.md` gains its one exception. Seen and not taken: the run picking
  the stack's tooling (the improvised profile the stop existed to prevent); filing a new request on
  codefall's tracker (a public act on another repository is the person's to write); offering the
  core alone (it was already available to anyone who asked, and leaves the surface with no
  decisions). The search queries the `profile request` label, created on `lividlabs/codefall` for
  this, and the title, since maintainers label a request at triage and a new one may not carry it
  yet. A surface on its own stack stays docs only whatever depth the others take: the code tiers
  come from a profile's depth notes, and scaffold has no tested way to prove the boundary lint fails
  on a violation without one. Left open: moving a project's own-stack ADRs onto a profile that
  ships later for its stack.

- **The first push to the Dolt remote is codefall's, 2026-11-09.** `bd init` wires the git origin
  as the Dolt remote whenever the repository has one (bd 1.3) and pushes nothing to it. A remote
  with no branch fails every pull, so a project `codefall init` had just finished failed its first
  `/codefall-refresh` at `bd sync`, exit 1, `no branches found in remote`, and refresh's table read
  that as the environment's fault (#216). Now init's Beads step asks `bd dolt remote list --json`
  after `bd init` and runs `bd dolt push` when a remote is listed, on a database it just made and
  on no other. A push bd refuses is a clause of the step's sentence with the command to run, not a
  failed step, because the database works without it. Refresh's table gains a row for the message,
  and refresh makes the push and syncs again, for a project set up before init did. Wiring a
  remote where none exists stays the person's, as before: that decides where the beads travel, and
  a push to a remote bd already wired does not. Seen and not taken: reading "Configured Dolt
  remote" out of what `bd init` printed (the JSON listing is what bd offers a program); `--yes` on
  the push (it consents to adopting a remote, and nothing is adopted after one is listed); failing
  init when the push fails (a missing SSH key would leave the project half set up); a `doctor`
  check for a wired, empty remote (refresh reaches the same project first). The Beads section
  of `AGENTS.md` gains one bullet for the same message, in a second pull request the same day: a
  verb that runs `bd dolt pull` before any bead write, on a project set up before init pushed,
  meets the error outside refresh, and the section's no-remote bullet did not match it (chars/4:
  653 → 685 tokens).

- **A serial stack is built in one worktree, 2026-11-10.** `implement` gave every worker a
  worktree of its own, and on a serial stack each one installed the project's dependencies again
  and kept them until the stack merged: 45 worktrees and 13 GB on one follow-up epic, 1.3 GB of
  every installed worktree being `node_modules` (#234). Workers on a stack run one at a time, so
  the separate worktrees bought nothing. Now the root makes one worktree for the stack, named for
  the epic, puts it on each link's branch, installs the dependencies once and again only when the
  next base moved a lockfile or a manifest, and checks that the worktree is clean before each
  link. The worker prompt gains `{{WORKTREE}}`, `own` or a path, and a worker given a path opens
  every command with `cd` and leaves the tree committed. A later round and a resumed run reuse the
  worktree, and close-out offers it for cleanup once, when every pull request in the stack has
  merged. A single bead and the waves of an epic branch keep a worktree per worker. In Claude
  Code the worker is a subagent launched without isolation, because nothing moves a subagent into
  an existing worktree: `cd` does not carry between its commands, and `EnterWorktree` with a path
  is refused both from the primary checkout and from an isolated agent, each tried that day. The
  root reads the primary checkout's branch and status after every worker, since a command without
  its `cd` lands there. Seen and not taken: launching with isolation and switching (refused, and
  an isolated agent's writes are limited to its own worktree); the root's session entering the
  worktree so that workers inherit it (every `bd` write is the root's in the primary checkout);
  an offer to delete only the installed dependencies of a worktree whose pull request is open
  (which directories those are is the project's to say, and with one worktree per stack and
  worker pull requests merged into the epic branch at each wave boundary, few such worktrees are
  left). Left open: a harness that accepts an existing worktree for a subagent, which would
  replace the `cd` rule.

- **Init and create run doctor's checks on git, bd, and gh first, 2026-11-12.** `codefall create`
  checked git and the directory, made the directory, the repository, and the first commit, and
  only then ran init, whose preflight was the first place a missing `bd` was noticed. `codefall
  init` checked `bd` and git and treated `gh` as optional, so it finished cleanly on a machine
  where `report`, `specify`, and `implement` would fail on their first issue or pull request
  (#256). Now both commands run the five doctor checks that are about the machine,
  `git-installed`, `bd-installed`, `gh-installed`, `gh-auth`, and `gh-scopes`, and refuse to
  start when one fails. The refusal prints each failing category as doctor prints it, the remedy
  under the problem, and the error counts the failures. Create runs the checks before its first
  question and before the directory exists. Init runs them after the refusals that need no tool,
  a bad flag and a project that is upgrade's, and before the survey. A missing or logged-out
  `gh` refuses a run whatever the tracker, because `implement` opens pull requests with it on a
  project whose tracker is Beads. A warning, a token without the project scopes, refuses nothing
  and is not printed. `git-installed` is new, in a Git category of its own ahead of Beads: doctor
  had no check for git, and without one a machine missing git and `bd` was told about them in two
  runs. Doctor now has twenty-seven checks in eight categories. The checks stay in doctor: its
  facade exports `Prerequisites`, a function over a context and a writer, and `main` passes it to
  `initcmd.Commands` and `create.Command`, as it passes init's command to create. The init
  command `main` builds for create is given `initcmd.Checked`, so one run asks `gh` once. The
  change is released as breaking: a machine that ran `codefall init` without `gh`, or with a
  `gh` that was not logged in, has to install it and log in before the command starts. Seen
  and not taken: a shared module holding the checks (it runs commands, so it is not pure and no
  `application/` could import it, and doctor's check, result, and scope rules would move out of
  its `domain/` or be written twice); the checks in `codefall upgrade` (it repairs an install, a
  machine without `gh` can do that today, and refusing it would be a breaking change); a refusal
  for `gh` only when the tracker is GitHub (the survey chooses the tracker, and create runs
  before there is a directory to hold one); a doctor check that the directory is a git work tree
  (init asks that where it is about to write, and create runs before the directory exists). Left
  open: the checks that remain in init's and create's own preflights, `bd` and git on PATH,
  which upgrade still needs from init's.

- **The project commands move under `codefall project`, 2026-11-18.** What `init` sets up has a
  name, a *project*: the skills and the config they read, set up together and never apart. `init`,
  `upgrade`, and `create` are `codefall project init`, `codefall project upgrade`, and
  `codefall project create`, mounted on a group `main` builds. The names they had at the root stay
  as hidden commands that refuse in one sentence naming the new one, each exported by the component
  that held the name. `config` and `doctor` stay at the root and are mounted a second time on the
  group, each mount a command of its own, and the two spellings do the same thing because every
  setting and every check is about the project today. The project's settings file is
  `.codefall/project.json`. The settings step moves `.codefall/settings.json` there, in init as
  well as in upgrade: upgrade refuses a project that has no manifest and names init, so a project
  with the old file and no manifest has only init to run, and an init that refused it would leave
  it no command at all. A project that has both files keeps `project.json` and is told the other is
  its own to remove. A test in `cli/cmd/codefall` holds every `codefall <command>` the installed
  text names to the tree `main` builds; it lives there because `extensions/` cannot import
  `cli/internal/`, and the composition root is the one package that sees both. The two renames are
  breaking and are released together, so a project crosses one breaking release. The group exists
  because codefall is growing an IDE of its own, whose commands and settings will not depend on a
  project. ADR-018 records the reasoning and the alternatives seen and not taken, and
  `docs/plans/PLAN-001-codefall-project.md` the tasks. Left open: the three items under Open below.
- **The Go profile's HTTP layer is `chi`, 2026-11-23.** The `go` profile named no router and no
  way for a handler to report an error, so every scaffolded Go service chose its own. Recorded as
  the template `ADR-GO-04`, which a Go surface that serves no HTTP drops, the way a backend-only
  project drops `ADR-TS-02`. It is a profile ADR and not a base one, because a base ADR reaches a
  Flutter app and a CLI. **The router is `chi` v5**, imported only in a component's
  `presentation/` and in the shared module `internal/shared/httpx/`, and a `depguard` rule holds
  it there. A handler reads a path parameter with `r.PathValue`, which chi fills in, so no handler
  imports chi. Seen and not taken: the standard library's `ServeMux`, which has no route groups
  and no middleware stack; Gin and Echo, whose handlers take a context type of their own; Fiber,
  which does not run on `net/http`; and `huma` over chi, which also decides how the API contract
  is written. **A handler returns its error** through an adapter the project owns, and one
  function, `writeError`, turns an error into a response: an `*httpx.Error` gives its status and
  detail through any `%w` wrapping, and any other error is a 500 logged with `log/slog` and sent
  with no text. **The error body is RFC 9457 problem details**; the `typescript-react` profile
  has no HTTP layer and so no shape to match. **The handler gives a domain error its status**,
  because `domain/` and `application/` name no transport. A panic and an unknown path go through
  `writeError`, by a recover middleware of the module's own in place of chi's `Recoverer`. A
  wrong method keeps chi's 405, because a handler set in its place loses the `Allow` header;
  this was checked against chi 5.5.0. **Scaffold ships no Go source for it**: the ADR holds the
  code, and the profile's depth notes list the files and tests the runnable skeleton owes, as
  they do for the rest of the profile. The ADR's code was copied from a sample project that
  passed `go build`, `go vet`, `golangci-lint run`, and `go test`, with the lint rule proven
  against deliberate chi imports. Left open: a gRPC library, a queue client, and a CLI library
  for the profile; request validation and an OpenAPI document; and the database library.
- **The Go profile's data access is `sqlc` on `pgx`, with goose, 2026-11-23.** The `go` profile
  named no database library and no migration tool. Recorded as the template `ADR-GO-05`, which a
  Go surface with no database drops. **The database is the project's to choose and PostgreSQL is
  the default**: it is the one override the `go` profile offers at the interview. MySQL and SQLite
  keep `sqlc` and goose and amend the ADR; a database `sqlc` does not read drops it. Only the
  PostgreSQL path was run here. **Queries are `sqlc`**, generating for `pgx/v5`, with `pgxpool` for
  connections. Seen and not taken: GORM and `bun`, which build queries while the program runs;
  `ent`, whose schema is one graph for the whole app, the shared data model ADR-BASE-03 forbids;
  and `pgx` alone. Also not taken: `sqlc`'s `database/sql` mode, first recommended here for its
  standard types and dropped after generating both ways, because in that mode the generated code
  imports `lib/pq` for arrays beside whichever driver the project uses. **Two `sqlc` settings give
  the generated rows standard types**: pointers for nullable columns, which `mo.PointerToOption`
  turns into an `Option`, and overrides for `timestamptz` and `uuid`. A `uuid` is
  `google/uuid`'s type and the repository parses an id before the query; with `uuid` mapped to
  `string`, a malformed id reached PostgreSQL and came back to the client as a 500. **Each
  component owns its SQL**, in its own `infrastructure/`, with a PostgreSQL schema and a goose
  version table of its own, and one `sqlc.yaml` entry whose schema is its own migrations: a query
  that joined another component's table failed `sqlc generate`. **A transaction is a `Transactor`
  interface in `application/`**, implemented with `pgx` and carried in the context. Seen and not
  taken: one transaction per repository method, which cannot join two writes, and passing
  transaction-bound repositories to the function, which is more code. **Migrations are goose**,
  compiled into the app and run by `<app> migrate`, never at startup. Atlas writes a migration
  from a description of the schema and was not taken because its free edition does not manage
  views, functions, triggers, or extensions; `golang-migrate` and `tern` were not compared.
  **Repository tests run against a real PostgreSQL** named by `TEST_DATABASE_URL` and are skipped
  without it; `testcontainers-go` was not taken for the size of its dependency. **`sqlc` is
  installed with `mise`** and stays out of `go.mod`, where it added 37 requirement lines as a Go
  tool. `sqlc generate` fails on a component with no query, so a skeleton has migrations and no
  `sqlc.yaml`, which arrives with the first query. The ADR's code was copied from a sample project
  run against PostgreSQL 17. Left open: the `mise` command in the profile was not run; the
  `go` profile's lint template still rejects `samber/mo` in `domain/`, which this ADR's own
  example uses.
- **The Go profile's lint template enforces all five boundary rules, 2026-11-23.** Scaffold
  requires the boundary config to enforce five rules, and the `go` profile told it to emit two
  `depguard` rules that enforced part of one. A fresh agent tested the config as specified:
  `net/http` in `domain/`, `database/sql` in `application/`, and a shared module importing a
  component each passed lint, and `samber/mo` in `domain/`, which ADR-GO-03 asks for, failed. The
  agent then wrote four rules of its own. The template ADR-GO-02 now shows five rules. The two
  strict lists allow `samber/mo` and deny `net/http` and `database/sql`, the two packages rule 5
  names; this repository's own config denies all of `net`, and `os` in `domain/`, and the template
  does not copy that. **"Sideways" in rule 2 now has a meaning**: `infrastructure/` and
  `presentation/` do not import each other, held by a deny rule on each. `shared-modules` holds
  rule 4. One `application-layer` rule serves every component, with an allow entry for each,
  because the compiler already keeps one component out of another's; the profile's "one rule per
  component" had been read as three rules. The sample enables golangci-lint's standard linters,
  where it had enabled `depguard` alone. A new component is four entries, and the profile and the
  skeleton say so. Seen and not taken: `go-arch-lint` in place of `depguard`, a second tool for
  what five rules express. The config was assembled from the YAML in ADR-GO-02, ADR-GO-04, and
  ADR-GO-05 word for word and proven against nine deliberate imports. This repository's own copy
  of ADR-GO-02 in `docs/adrs/` is unchanged, and `codefall-upgrade` will offer it the revision.
- **The Go profile's HTTP and data ADRs follow what a surface does, 2026-11-23.** As first written,
  the profile decided between them by the kind of program: its examples said a CLI has no
  database and a worker serves no HTTP. A CLI can hold a database, and a service can have none.
  ADR-GO-04 is now taken by a surface that answers HTTP requests and ADR-GO-05 by one that reads or
  writes a relational database, each on its own, so a surface takes both, either, or neither.
  Whatever else a surface talks to, such as a message broker, a queue, or a cache, is a gateway
  with no ADR in the profile, and the project records its client in an ADR of its own. Any other
  way a surface is reached, such as gRPC, a queue it consumes, or a CLI's commands, is delivery
  with no ADR in the profile either; a gRPC ADR was raised and not taken yet. In
  ADR-GO-05, `migrate` is a command of the app, which a CLI adds beside its other commands, and
  the references to ADR-BASE-03 and ADR-GO-04 read correctly on a surface that has neither:
  component-owned tables now rest on ADR-BASE-02's facade. The profile says what else changes on
  SQLite. Left open: a CLI on SQLite has not been built or run.
- **Three rules the Go profile left unsaid, 2026-11-23.** They close the comparison with
  `typescript-react` that began this work. **Three places resolve from the injector**: the
  composition root, a registration function's providers, and the functions a facade exports for
  the root to call. Everything else takes what it needs through its constructor and never holds
  the injector. ADR-GO-01 had no such rule, and its line preferring the error-returning form
  "anywhere that runs later" read as leave to resolve later. **Every service lives as long as the
  process**, and what belongs to one request travels in `context.Context`; a `samber/do` scope is
  not opened per request. **Every dependency is added with `go get`**, which the profile had said
  for chi, `pgx`, and goose alone. Not taken from the comparison: guidance on choosing between a
  service, a worker, and a CLI, because the profile now asks what a surface does and not what kind
  of program it is.
- **The Go profile's libraries are defaults a user may replace, 2026-11-23.** The profile named
  one override, the database, and said nothing of the rest, which read as though chi could not be
  changed. The skill's own rule is that the stack is the user's: a user who names another library
  gets it by an amendment to that ADR, its decisions kept and its code rewritten. The profile now
  says so, and says the stance is what cannot be replaced. The router stays unasked at the
  interview, which the skill keeps to one question.
- **What a second fresh run found in the Go profile, 2026-11-23.** An agent with none of the
  conversation scaffolded a Go API with a database from the documents, then added one feature by
  the project's own `AGENTS.md` and ADRs. Its project passed build, vet, lint, and test, and its
  requests behaved. Two things were wrong. **`mise use sqlc@latest` writes `latest`, not a
  version**; the profile now says `--pin`. That command was the one never run here before.
  **The repository tests emptied the local database**: nothing said what `TEST_DATABASE_URL`
  names, the agent pointed it at the database the app used, and the three rows it had just
  created were gone. Each test now makes a database of its own on that server and drops it, so a
  test cannot touch a database it did not make. Seen and not taken: a separate test database
  created by compose, which keeps the protection in a sentence. **An unset `DATABASE_URL` stops
  the app at startup**; passed through empty, the app started and failed at its first query.
  **Every connection returns `timestamptz` in UTC**, set once on the pool; the API had answered
  in the server's local zone. **`migrate` logs what each component applied**, which makes "the
  second run changes nothing" something a run can see. **A repository takes its queries through
  the transaction helper from its first method**; the agent had left the helper out until a
  transaction was needed, which would have let a later transaction skip those methods. The rest
  closed guesses: code the ADRs called and never showed, a use case's interface declared in
  `presentation/`, the `*sql.DB` example that disagreed with the pool, the compose file's details,
  and where `DATABASE_URL` gets its local value. Left open: who makes a new row's id and creation
  time, which the agent gave to the database because the lint rules keep a UUID library out of
  the inner rings.
- **A table's key is the project's decision, with a `uuid` from the database where none is made,
  2026-11-23.** ADR-GO-05 showed reading a row and nothing about creating one. PostgreSQL gives a
  table no id unless its definition declares one, and the choice of key is the application's: the
  ADR says so and does not make it. Where nobody has decided, a table gets a `uuid` key the
  database generates, `uuidv7()` on PostgreSQL 18 and later and `gen_random_uuid()` before, and
  the insert returns the row. An id made in the application comes through an interface in
  `application/`, because the lint rules keep an id library out of the inner rings. Scaffold does
  not ask about keys: a skeleton has no table, the skill excludes schema questions, and the
  profile's one question is the database. Seen and not taken: no fallback at all, which leaves an
  agent to pick silently, as the fresh agent did.
- **Two statements this work had made untrue, 2026-11-23.** The scaffold skill, its depth
  reference, and the `go` profile each said the local `start` script has nothing to bring up; on a
  surface with a database the profile gives it one, and all three now allow for that. The equip
  skill's signals table sent goose migrations to `goose up`; it now also names the app's own
  command, which a `go` profile project uses.
- **`--test-dir` may stand alone, 2026-12-21 (#290).** A run with nobody to ask stopped on a
  missing `--test-dir`, as ADR-007 means it to: where the test cases live is the project's
  choice. The flag's help said `(default testing)`, which reads as leave to omit it, and
  `codefall project create` made the directory before init refused. Decided by the project's
  owner: the choice stays required, and taking the usual root costs one word. `--test-dir` alone
  takes `testing`, and `--test-dir=<directory>` names another. With neither, and nobody to ask,
  `create` now refuses before it makes anything. The cost is in the flag library: a flag that may
  stand alone does not take the word after it, so `--test-dir e2e` would read as `testing` and a
  stray word. Both commands refuse that form and say how the directory is written. Tried with
  the built binary: the four cases behaved as described. Seen and not taken: a `--defaults` flag
  that accepts every offered answer, which hides the one choice this flag exists to make. Seen and
  not taken: `--no-test-dir`, for a project with no testing root. `codefall project upgrade` gives
  a project that declares none the usual root, so the choice would need a record in the settings
  that upgrade, doctor, and the test skill all read. The owner left it out: every project chooses
  a testing root.
- **The consult and findings schemas require every property, 2026-12-21 (#273).** Codex sends
  the schema to its provider as a strict output format, and OpenAI's own API refuses one whose
  `required` leaves a property out. Every review and consult through codex there exited 76 before
  the model answered. `reversible` is now required. The 20 properties of the findings schema that
  were optional are required and take `null`. The project took the same course when Bedrock and
  Muse refused the `if`/`then` clause: the one schema is written so that every provider accepts
  it. Seen and not taken: leaving `--output-schema` off for codex on that provider. The script
  cannot tell which provider a bare codex reaches, and the answer would no longer be held to the
  schema. Seen and not taken: a strict copy of each schema that `run-agent.sh` builds for codex
  alone, which needs jq and leaves two shapes to keep level. Tested with Claude Code 2.1.353
  through `--json-schema`, by the script's call without `--bare`, which could not sign in where
  the test ran. A consult, a review with no findings, and a review with one finding each exited 0
  and validated against the schema, with `null` in `base`, `upstream`, `epic`, `tried`, `heading`,
  `patch`, `reason`, `bead`, and `consult`. Not tested: codex on OpenAI's API with these files.
  The issue's author ran copies changed the same way there, except that `reversible` was nullable
  in them. Not tested: codex through Bedrock. Not tested: a whole review, where the session
  triages and rewrites a file in the new shape.
- **Every project takes package-by-component, 2026-12-21 (#288).** Scaffold judged a project's
  shape and sent a cohesive domain, or one whose parts nobody knew, to ports-and-adapters. A fresh
  agent scaffolded a React notes app described as one cohesive thing. No document said what
  ports-and-adapters looks like on disk, so it put the four layers directly under `src/`. On that
  layout ADR-TS-03's config, as written, reported three correct imports and passed `react`
  imported from `domain/`, and the agent rewrote the config and two ADRs to reach green. Decided by
  the project's owner: one layout, because nobody can tell that a second capability will never be
  added, and a part nobody can name is not built. A product with one capability is one component.
  A project with none named starts with no component folder. `shape` and `architecture` are no
  longer written to `scaffold.json`. Seen and not taken: a documented ports-and-adapters layout
  with a second lint sample for each profile, which doubles the samples to keep proven. The same
  change makes the scaffold skill describe the directory `codefall project init` sets up, where
  `AGENTS.md` always exists, and reads `pluginVersion` from `.codefall/manifest.json`. Not tested:
  a scaffold run on the changed skill.
- **The inner-layer lint rules moved to `list-mode: original`, 2026-12-21 (#282).** Under
  golangci-lint v2.16 the `net`, `database/sql`, and `os` deny entries in `domain-layer` and
  `application-layer` denied nothing. depguard v2.3.0 lists `$gostd` as one exact entry per
  package, and in strict mode an exact allow entry outranks a prefix deny entry. In original mode a
  deny entry always wins and an import still has to match an allow entry. Fifty-one deliberate
  imports from doctor's `domain/` and `application/` ran under v2.12.2 and v2.16.0: both reported
  the same 32 and passed the same 19. v2.16.0 is the first golangci-lint release with depguard
  v2.3.0. Seen and not taken: exact entries, the form the `go` profile's ADR-GO-02 took. `os$`,
  `net/http$`, and `database/sql$` reported 17 of the 32, and matching the prefixes takes 22
  entries in `domain-layer` and 18 in `application-layer`, with one more for each package a Go
  release adds under `net`. Seen and not taken: leaving `list-mode` out, which reads the same
  today and follows depguard's default if that changes. Seen and not taken: a second list in lax
  mode holding only the three deny entries, which reported the same 32 and costs two more rules.
  depguard's README keeps original mode for backwards compatibility and does not recommend it. A
  depguard that drops the mode refuses the file: an unknown mode name stopped both linters with
  "is not a known list mode". ADR-GO-02's sample still says `list-mode: strict`. What it decides
  holds: an inner layer imports only what its list names. CI's pin stayed at v2.12.2 until #291
  moved it to v2.16.0: the config denies the same imports under both, and nothing held it back.
- **Each profile's sample lint config runs in CI, 2026-12-21 (#283).**
  `extensions/scripts/profile-lint.sh` takes the config out of the boundary-enforcement ADR,
  writes it into a fixture project, and runs the real linter: the clean fixture has to pass, and
  one forbidden import per rule has to be reported. It ran 56 checks: 24 for `go` under
  golangci-lint v2.12.2 and v2.16.0, 14 for `dart-flutter` under import_lint 2.0.0 and Flutter
  3.50.3, and 18 for `typescript-react` under eslint-plugin-boundaries 7.4.5 and ESLint 10.17.0.
  Six faults put into the ADRs by hand each failed it, among them the two that shipped: deny
  entries without `$` (#279) and an `except` written as a string (#281). The Dart fixture depends
  on Flutter, so the `package:flutter` rule met a real Flutter import for the first time, and
  reported it. **ADR-TS-03 gained a config**, where it had stated its rules in words. Its default
  is `disallow`, and it checks packages as well as files, so the inner layers import Inversify in
  `application/` and no other package. Two settings fail silently when left out, and the fixture
  holds an import for each: without `checkAllOrigins`, `react` from `domain/` passes, and without
  the `import/resolver` setting, a path-alias import from `presentation/` to `infrastructure/`
  passes. Seen and not taken: a list of denied packages for the inner layers, which lets through
  any gateway library nobody named. A consequence: a component's `types.ts` sits in its
  `application/`, because a layer cannot import a file from its component's folder or from
  `src/`. Tested once by hand and not in the fixture: a Next.js `src/app/` reads as a component
  with no layers, and a route handler there may import an `index.ts` and no layer. Not tested:
  the six Dart rules for forbidden packages that ADR-DART-03 names and does not show, React
  Native, and the CI job, which first runs when a pull request opens. The tool versions are held
  by the fixtures' lockfiles and the workflow, so a newer linter is tried only when someone moves
  them.
- **ADR-TS-03's package rule became a list the project grows, 2026-12-21 (#289).** The config
  merged in #286 let `application/` import Inversify and the inner rings nothing else, so every
  other library failed lint until someone added it. The project's owner called that too strict:
  nobody can keep a list of every safe library. Decided: the list stays an allow list, in the
  project's own `eslint.config.mjs`, named `innerPackages`. It starts with `inversify`, `zod`,
  `date-fns`, and `uuid`, for `domain/`, `application/`, and `src/shared/domain/`. A change that
  first imports another library adds its name without asking, and the review skill's
  `conventions` lens reads the list for a UI framework or a library that reaches the network or
  storage. Seen and not taken: a list of blocked packages, which goes stale the same way. Seen and
  not taken: no package rule, which leaves the whole rule to review. Seen and not taken: a lint
  rule that reads each package's own `package.json` for a React peer dependency, which cannot see
  a network library and needs a rule of its own. **A shared module is imported through its
  `index.ts`.** The ADR said a shared module has one, and the config did not check it. #287 holds
  the same gap in the Dart profile. **Two first-run faults from the trial are closed.** The ADR's
  block is laid out for a line width of 100, and the profile says to run the project's formatter
  on the copied file. `update` guards `npm ci` with a stamp of the lockfile: in a project of 138
  packages the first run took 3.1 s, the next two 0.1 s, and a run after the lockfile changed
  2.9 s. Tested: 20 checks in `profile-lint.sh`, and by hand a sub-path import, `date-fns/format`,
  and two packages that are not on the list. Not tested: whether an agent building a feature adds
  to the list before it meets the error.
- **The trial on 0.43.0 passed, and four small gaps were closed, 2026-12-21 (#297).** An agent
  scaffolded "a simple todo app, in TypeScript" from release 0.43.0. Install, lint, format check,
  type-check, test, and build each passed on the first run, the lint config was ADR-TS-03's block
  unchanged, and four forbidden imports were each reported. The agent listed eleven places where
  the documents left it guessing, and the project's owner took four. A React app with no server
  had no topology to pick, so an SPA alone is a third. Such an app skips ADR-BASE-03, as a desktop
  or mobile app does. Each profile lists its `.gitignore` entries, because the file `codefall
  project create` writes is for no stack: the TypeScript project left `node_modules/` and `dist/`
  untracked. `catalog.md` said its paths start from the skill's directory, and they start from its
  own. The rest were left alone: none caused a wrong result. Not run the real way in the trial:
  the install script, whose host the test machine could not reach, and `gh auth status`.
- **Specify may suggest an answer beside a question, 2026-12-27 (#301).** The skill's rule "Ask; do
  not propose", added on 2026-10-15, let it suggest an answer only to a question of fact. A
  preference with an obvious answer, such as "newest first?", was asked as an open question, and the
  person wrote out what a yes would have said. Decided by the project's owner: the rule was partly
  on purpose, and it is removed. The skill may put a suggested answer beside a question, the person
  confirms it or changes it, and nothing suggested is written before that. The skill
  leaves a question open when it would be guessing, and a preference is still never sent to the
  consult agents. Seen and left alone: the engineering review's subagent still writes its questions
  without a proposed answer, because it writes to the session and not to the person. Tested: the
  skill-health and workflow-sync scripts. Not tested: an interview run on the new wording, so
  whether the skill now suggests an answer too often is not known.
- **Specify starts from a vision when it is given one, 2026-12-27 (#217).** `envision` and
  `scaffold` both end by naming `/codefall-specify VISION-NNN`, and `specify` had no instruction for
  that argument. In a project whose vision listed six specs in order, it asked "What would you like
  to build?" and the person had to point at the list. Decided by the project's owner: `specify`
  reads the vision it is given, says so, and skips the opening question. When the vision lists
  proposed specs, it shows the ones with no document under `docs/specs/`, in the vision's order, and
  the person picks one. With no vision to work from, it keeps the open question and adds that a
  suggestion is available. A description given as the argument is the answer to that question. The
  interview is unchanged, because a vision carries the why and not the acceptance criteria. Decided
  while building: a named vision that lists no specs is itself the answer when it describes one
  feature, and when it describes several the skill asks which part to specify first. Seen and not
  taken: a **Proposed specs** section in the vision template, which has none, so the skill reads the
  list under whatever heading the vision gives it. Tested: the skill-health and workflow-sync
  scripts. Not tested: a run of `specify` on a vision, with or without a list.
- **Scaffold writes the person's description down, and specify offers it for the first spec,
  2026-12-27 (#300).** Without a vision, `scaffold` asked what the person was building, matched a
  profile from the answer, and dropped the sentence. `specify` then asked for it again, and no verb
  read the Parking lot. Decided by the project's owner: `scaffold` writes the description into the
  project's `docs/decision-log.md`, and while the project has no spec, `specify` offers it and the
  Parking lot as the start, for the person to confirm or correct. In every other run `specify` opens
  as before. `scaffold` asks and decides nothing new. Decided while building: the description is
  quoted whole in the `Open` entry that records the missing vision, because that entry already said
  the surfaces came from a description. A vision or a description given as the argument, or a vision
  that lists unwritten specs, comes before what `scaffold` wrote, and an archived spec counts as a
  spec. Seen and not taken: the Parking lot as the place, which holds what `scaffold` heard and did
  not act on, and `.codefall/scaffold.json`, which people do not read. A project scaffolded earlier
  has no quotation, so `specify` offers its Parking lot alone. Tested: the skill-health and
  workflow-sync scripts and the Go tests. Not tested: a run of `scaffold` without a vision followed
  by a run of `specify`.
- **Specify confirms the spec once, on the document, 2026-12-27 (#306).** Step 9 printed a recap of
  twelve lines and waited for a yes, and step 11 showed the whole document and waited for another
  yes to the same content. Decided by the project's owner: the review is of the document itself,
  because a person finds it easier to open a document, read it, and comment on changes than to
  confirm a recap in the conversation. The recap is printed and is no longer a question. `specify`
  still asks about a line the interview left thin, and a person can still correct a line by
  replying. The cost is an engineering review spent on a recap the person would have corrected.
  Decided while building: a correction goes into the draft whenever it arrives, and the engineering
  review still runs once. Seen and not taken: removing the recap, which is how the skill finds a
  topic it did not interview. Left for later: committing the first draft before the person reads it
  and their changes second, so that the difference can improve the skill. `decisions.md` does not
  allow that today, because it says a document an interview produces is shown before its first
  write. The simulated person in `evals/twisted-todo` no longer confirms the recap. Tested: the
  skill-health and workflow-sync scripts and the Go tests. Not tested: a run of `specify` on the new
  wording, and the eval.
- **Scaffold uses the directory `init` set up, 2026-12-27 (#305).** `scaffold` asked where the
  project goes in every run, so a person who ran `codefall project create` and opened a session in
  the new directory was asked for a place they had already chosen. Decided by the project's owner: a
  directory `codefall project init` set up is the target, and `scaffold` says so in one line and
  asks nothing. In any other directory it asks, as before. A path given with the command wins in
  both cases, and a directory that holds other files is still named before anything is written.
  Decided while building: the sign that `init` ran is `.codefall/manifest.json` in the working
  directory, because `init` writes it only when every step has succeeded. Seen and not taken:
  `.codefall/project.json`, which a run that failed partway can leave behind. A project set up
  before the manifest existed is still asked. Tested: the skill-health and workflow-sync scripts
  and the Go tests. Not tested: a run of `scaffold` in either kind of directory.
- **Scaffold's depth default follows what the directory holds, 2026-12-27 (#302).** The default was
  docs only everywhere, and on a new project no later verb wrote the project files: the first worker
  in `implement` made the manifest and the lint configuration from the ADRs, without the profile's
  depth notes. Decided by the project's owner: a directory with files of its own defaults to docs
  only, one without defaults to project files with no application code, and a runnable skeleton comes
  on request. The person can still pick any of the three. Decided while building: "files of its own"
  means source or build files, so what `create` and `init` write does not count, and neither do
  documents such as a vision, notes, or a licence. The list is in the skill's `reference/depth.md`.
  The sentence from #305 that names other files before writing now uses the same test, because read
  as written it named `create`'s own `README.md`. Seen and not taken: counting any file codefall did
  not write, which gives docs only to a new project that holds a licence or a page of notes. A
  surface on the project's own stack stays docs only, per `reference/unsupported.md`. Tested: the
  skill-health and workflow-sync scripts and the Go tests. Not tested: a run of `scaffold` in either
  kind of directory, and a docs-only scaffold followed by `implement`, whose account comes from
  reading the skills.
- **Scaffold and plan set the test harness up, 2026-12-27 (#303).** The *test harness* is the runner
  for a project's test cases, and only `equip` could set it up, in a pull request of its own. `plan`
  gave a test case to every task verified through the wired product, and `implement` left each one
  unstarted, so a new project's first epic stopped while the person ran `equip`, merged, and came
  back. Decided by the project's owner: `scaffold` sets the harness up in its own pull request when
  it writes project files or a skeleton, and asks nothing new. `plan` puts one task, "Set up the
  test harness", at the front of an epic whose cases have no runner, and `implement` builds it as a
  pull request of its own. Harness setup still never goes into a feature's pull request, and
  `/codefall-equip test` still works by hand. ADR-007.2 supersedes ADR-007, which gave the harness
  to `equip` alone. `equip` is a person's to start because it changes settings. The harness task
  writes `test.runners` too, and the person's approval of it in the plan's table stands in for that
  start. Decided while building: where nobody approved the task, nothing adds it. An epic planned
  earlier, a single bead, and a Revise run another verb started keep the old stop, which names
  `/codefall-equip test`. `fix` keeps it as well, because it has one bead. `implement` reads the
  declaration from the branch a bead is cut from, and `test` from the epic's branch, because the
  primary checkout says `unequipped` until the harness pull request merges. The task counts toward
  neither the tier nor the delivery's size and needs no ADR. A Go surface takes `go test` even when
  it serves HTTP, unless a declared runner already covers it. With no `local` block, the pull
  request that sets Playwright up declares `start` and `update` first, because `update` installs the
  browsers. A task that both creates the package and carries a case is split, since it and the
  harness task would wait on each other. On a directory that already held a project, `scaffold`
  leaves a runner it finds as it is. A Codex worker does not get a task that installs Playwright,
  because its sandbox has no network. Seen and not taken: `implement` adding the task to an old
  epic, and `fix` naming `plan`. The followers reference in `equip` also covered `scaffold` at
  skeleton depth alone, and now covers project files. Tested: the skill-health and workflow-sync
  scripts and the Go tests. Not tested: a run of `scaffold` that sets a harness up, a plan with a
  harness task, or `implement` on one, in any harness. Tried with `bd` 1.4.2: finding a closed
  harness task by its title, an epic that waits on a single bead, and the refusal of a cycle.
- **Init asks which remote a project uses, 2026-12-27 (#307).** `codefall project create` and
  `codefall project init` refused to start without `gh`, a login, and its scopes, even for a project
  that would never touch GitHub, because no setting said which remote a project uses. Decided by the
  project's owner: `gh` is needed for pull requests if and only if the project has a GitHub remote,
  and `init` asks. The answers are GitHub and None. With None both commands start without `gh`; `git`
  and `bd` are required either way. This replaces the part of the 2026-11-12 entry that required `gh`
  of every project. The answer is `remoteHost` in `.codefall/project.json`, `github` or `none`, and
  absent means `github`, so an existing project changes nothing and `upgrade` has nothing to do. The
  flag is `--remote-host`, because `create` already has a `--remote` that takes a URL. The change is
  not breaking: a run with no terminal and no flag takes GitHub, as it did. Decided while building:
  the question is a form of its own, before the rest of the survey, and `gh` is checked right after
  it. When the command line settles the answer, all the tools are checked at once. `--remote`,
  `--push`, `--tracker github`, `--issues-repo`, `--issues-project`, and `--review-post-to-pr` settle
  it as GitHub, because the only other answer is that there is no remote. Each of them is refused
  beside `--remote-host none`. `create` also refuses `--remote none` and `--remote github`, which git
  would take as a path. None fixes the tracker as `beads` and leaves
  out the question about posting a review to a pull request. `doctor` leaves its `gh` checks out when
  the settings say `none`, and fails settings that pair `none` with the `github` tracker. Seen and not
  taken: reading the host out of the `--remote` URL, because an SSH alias names GitHub under another
  host; and a `codefall config` command for the field, because `config` changes neither the tracker,
  the harnesses, nor the testing root. A remote on another host has no answer of its own and is
  treated as GitHub, as before. What the skills do when the answer is None is #309. Tested: the Go
  tests, and the built binary by hand with `gh` off the PATH, where None finished and GitHub was
  refused before the directory existed. Not tested: a real `gh` login, and any skill in a project with
  no remote.
- **Scaffold uses a language's rules on any library, and writes a project for a stack with no
  profile, 2026-12-27 (#304).** A *stack* is a language plus what the project is built on: a
  framework, a host, or a library. A profile was matched as one thing, so a TypeScript plugin for
  NodeBB either got React's rules or got none, and a surface with no profile stayed docs only
  whatever depth the rest took. The person on such a stack answered the most questions and left
  with no manifest and no linter. Decided by the project's owner: `scaffold` always uses a
  language's rules when it has them, looks the library up when there is one, and writes a project.
  A stack with a profile gets the same ADRs and the same questions as before. A language codefall
  knows on a library it has no notes for takes the language's rules, and the run reads the
  library's own documentation, shows the person how the library fits, and writes once they
  confirm. A library of the project's own takes the language's rules less the parts with nothing
  to act on. A language it does not know keeps the interview, and then gets the project written
  from the person's answers, with only the tools they named. Every case takes the depth default
  from #302 and is checked the same way. ADR-017.2 supersedes ADR-017, which made such a surface
  docs only. Decided while building: the catalog names each profile's language and the libraries
  it has notes for, and each `PROFILE.md` says which of its parts are which. No profile is
  renamed. For `typescript-react` the language's ADRs are ADR-TS-01 and ADR-TS-03, and for `go`
  they are ADR-GO-01 to ADR-GO-03. Dart without Flutter keeps ADR-DART-03 and most of ADR-DART-01,
  and nothing of the toolchain, which the run looks up. What decides the case is who starts the
  program. A program its own entry point starts is a service, a worker, or a command-line tool: it
  takes its profile whole, and nothing is looked up for a library it calls, Express and an ORM
  included. A plugin is loaded by its host and a front end is rendered by its library, so that is
  what is matched. A surface on two libraries keeps the notes of each one the catalog names: a
  Remix app is still a React front end, and only Remix is looked up. An answer of "None of these"
  leads to the language and a second match, and only a language no profile has reaches the
  interview. The lookup covers what a profile would have held and stops there: what the library
  is, its required files, how it loads them, how code on it is tested, and what it constrains.
  When the documentation cannot be reached the run asks the person and does not fill the gap in. A
  library's required files are the outer ring, which ADR-BASE-01 already places: the file the
  library loads is the project's entry and holds no logic, a function it calls is delivery, and
  what the code calls in it is a gateway. Boundary enforcement loses nothing on a surface that is
  itself a library. Wiring took four drafts. Two dropped the dependency-injection ADR for a
  library that reaches no outside system, a third brought the container in with the first class
  that needed it, and a fourth gave separate rules for a library that is a project and a library
  inside a project that has an app. The project's owner rejected the first two, because dependency
  injection is not only for binding outside systems: it keeps layers, components, and classes less
  dependent on each other and lets a test inject what it needs. The owner rejected the fourth
  because the two kinds of library are neighbours, and a fixed rule for one breaks when the
  project around it does something else. Decided by the project's owner, as one rule for the
  project: how classes are written is the same everywhere, a class receives its collaborators
  through its constructor as interfaces and creates only plain values itself. Wiring is decided
  once for the whole project, and everything in the project follows it. A project with an app
  wires with the container, as its profile's ADR says, and nothing an app gets changes. A project
  with no app starts with factories written by hand, behind the facade, and may move to the
  container when its wiring grows past what one function holds comfortably, kept behind the
  facade. A project has an app when it holds a program that starts by its own entry point or a
  front end that a browser or a device renders. A plugin is a library: its host loads it, so a
  project that is a plugin has no app, starts with factories, and has the file its host loads call
  them. It follows that a library or a plugin in a project with an app does what its project does,
  and that a library that is the whole project is a project with one member. The profile's
  dependency-injection ADR is emitted either way. The owner's reasons: a container in a library
  that other projects import is a dependency of each of them, forces its wiring on them, and makes
  simple use harder; keeping it behind the facade removes the last two; and a small project's
  wiring fits one function. The owner called it "the pragmatic approach". Decided while building:
  in TypeScript a factory sits in the component's `infrastructure/`, because ADR-TS-03's `root`
  type cannot construct from inside a component; in Go it is an exported constructor function in
  the component's facade package; in Dart it is a function under `src/infrastructure/` that the
  facade exports. The profile ADRs are not edited here; #319, which follows, revises them to state
  the rule. `.codefall/scaffold.json` records a surface matched by its language alone under
  `languageRules`. `scaffold` writes nothing under `declined`. A plugin and a library get no test
  harness, because equip's table lists neither, except a Go library, which takes `go test`. A
  surface in a language with no profile gets a harness only when the person named its runner.
  `upgrade` reads `languageRules` for which ADRs apply and writes it when a project adopts the
  stance, and does not look a library up. The rule that nothing comes from what the run knows
  covers a decision an ADR records and a fact about a language or a library. A tool a profile owes
  and does not name, such as the TypeScript formatter and test runner, is still the run's to pick
  and report, and no default was named for one. Seen and not taken: a `typescript` profile beside
  `typescript-react`, which would be a rename for `upgrade`'s lineage; looking up a library a
  program calls; and a request on codefall's tracker for notes on a library. A first draft sent a
  Go API with PostgreSQL and a Node service on Express away from their profiles, and a review
  caught it before it merged. Tried by hand, in TypeScript: a library with no dependencies at the
  project files tier, with npm. Install, lint, the format check, the type-check, and the tests
  each passed, and ADR-TS-03's configuration reported a deliberate import for each of the five
  rules. Three commands failed first on a project with no source, with or without React: `tsc`
  found no input, the test runner found no test, and the formatter's check reported the ADRs,
  `scaffold.json`, and `AGENTS.md`. The profile's depth notes now say what makes each pass, for a
  React project too. The linter also reported nothing for an import whose path did not resolve, so
  a violation has to name a file that exists. Tried in Go: on a module holding only `go.mod`, `go
  vet` and `go test` exited 1 and `golangci-lint run` exited 5, and one file holding a package
  clause made all three exit 0. Tried again in TypeScript, on a project that is one library: one
  use case that depends on an interface, wired by a hand-written factory with no container, passed
  its four commands, and the boundary rules reported a deliberate import for each of the five
  rules. The project then started using Inversify 8 inside the same factory. The facade, the
  package's entry, and both tests did not change, the four commands passed, and a consumer script
  that calls the factory imported nothing of Inversify. Not shown by that: a library with more
  than one component, and a packed build installed in another project. Go and Dart were not run.
  Tried as far as the confirmation: a NodeBB plugin. NodeBB's documentation site was refused by
  the session's network and its documentation repository was read in its place. The pages did not
  say which module format NodeBB loads, whether TypeScript needs a build, or how a plugin is
  tested without a running forum, and the confirmation lists each as a question. Tested: the
  skill-health and workflow-sync scripts and the Go tests. Not tested: a run of `scaffold` in a
  harness on any of the four cases; a library with no notes past the confirmation; the runnable
  skeleton on a library; the unknown-language path at a code tier; any Go or Dart surface on its
  language rules alone; the project files tier of the Dart profile on a package with no source;
  and `upgrade` on a project with `languageRules`.
- **The profile dependency-injection ADRs state the wiring rule, 2026-12-28 (#319).** ADR-TS-01,
  ADR-GO-01, and ADR-DART-01 each stated one decision, the container, as if it held for every
  project. #304 put the wiring rule in the `scaffold` skill and the profiles and left the ADRs
  alone, so a project with no app held a decision record that disagreed with its own `AGENTS.md`.
  Decided by the project's owner: each ADR states the rule itself. How classes are written is the
  same everywhere: a class receives its collaborators through its constructor, typed as
  interfaces, and does not create them, a plain value excepted. Wiring is decided once for the
  whole project, and everything in the project follows it. A project with an app wires with the
  container the ADR names, as before. A project with no app starts with factories written by hand,
  behind the facade, and may move to the container when its wiring grows past what one function
  holds comfortably, kept behind the facade. A plugin is a library, so a project that is a plugin
  has no app. Nothing an app gets changes. Decided while building: each ADR gets the same passage
  at the head of its Decision, and one sentence in each is scoped to a project with an app:
  Inversify "across all TypeScript packages", `samber/do` with "one injector per app", and
  `get_it` with "one container per app". ADR-TS-01's sentence on rebinding a token in tests is
  scoped the same way. No other sentence changed, and the sentences on a component's registration
  function and on `GetIt.I` are as they were. The templates are edited in place, as #279, #281,
  and #298 edited theirs: a template is not a ratified ADR, and `lineage.md` gets no row because
  nothing was renamed, moved, or retired. A new project receives the revised text under the same
  identifier. A project that holds the old text keeps it: `codefall-upgrade` reports the template
  as revised, offers it as a superseding edition, `ADR-TS-01.2` in that project, when the
  project's copy is untouched, shows the difference and leaves the file alone when the copy was
  amended or edited, and offers a debt issue for each edition taken. Codefall's own
  `docs/adrs/ADR-GO-01` is such a copy, amended on 2026-08-19, and is not touched here; codefall
  is an app, so nothing in it changes. The skill, the profiles, the notes, and ADR-017.2 now point
  at the ADR for the rule and keep only what the ADR leaves to them: where a factory sits so that
  the boundary configuration passes. Seen and not taken: a second template file per ADR named
  `.2`, because the edition suffix is counted in the project that takes it. Tested: the
  skill-health and workflow-sync scripts and the Go tests. Not tested: `codefall-upgrade` on a
  project that holds the old text.

## Open

- **The IDE.** Codefall is growing one. What it does, the commands it adds, and the name and place
  of its settings file are not decided; ADR-018 settles only that none of them depends on a project.
- **`codefall project remove`.** Deleting what a project's install wrote, from the record the
  manifest keeps.
- **A skill set that does not ship in the binary.** The manifest records one owner for every file
  today, and installing a second set needs it to record which set wrote which.
- **A CLI ADR for the `go` profile.** The profile decides nothing about a CLI's command library or
  the shape of its commands. This repository chose its own in ADR-002, which is where a profile
  ADR would start.
- **A gRPC ADR for the `go` profile.** Raised on 2026-11-23 and not taken yet. It would decide the
  library, how `.proto` files are compiled, how a domain error becomes a status code, and whether
  gRPC shares a port with HTTP.

## Parking lot

Product detail heard during scaffolding but deliberately not acted on — it belongs to `specify` and
`architect`, not here.

- (empty — the project was scaffolded before its capabilities were described)
