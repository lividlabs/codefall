codefall
--------

**Opinionated skills for the software development lifecycle.**

This directory is the extension: what `codefall project init` installs into a project. The
command-line tool that installs it is in [`cli/`](../cli/).

| Skill | Does |
| --- | --- |
| [`codefall-envision`](skills/codefall-envision/SKILL.md) | Get an idea onto paper before anyone specifies or scaffolds it: a numbered vision document under `docs/visions/` carrying the problem, the rough shape of an answer, and what nobody has decided yet. |
| [`codefall-scaffold`](skills/codefall-scaffold/SKILL.md) | Start a new project on the Clean + package-by-component stance: ratified ADRs, scoped `AGENTS.md`, and, by default on a new project, project files and boundary lint. |
| [`codefall-upgrade`](skills/codefall-upgrade/SKILL.md) | Bring a project's install and docs current: offer `codefall project upgrade` when the manifest is behind the binary, then report what changed in the templates since the project's version, with per-file provenance, and apply only what the user takes. Also handles first-time adoption of the stance. |
| [`codefall-specify`](skills/codefall-specify/SKILL.md) | Turn a feature idea into a specification another session can implement: a spec document under `docs/specs/` holding requirements with EARS acceptance criteria, mirrored to the issue tracker. |
| [`codefall-report`](skills/codefall-report/SKILL.md) | Turn a bug into a report another session can fix: interview the person who saw it for the steps, the expected and actual result, screenshots, and the environment, try to reproduce it on the spot, and write a bug report under `docs/bugs/` with acceptance criteria, mirrored to the issue tracker, with one bead triaged per `shared/triage.md`. With `triage`, walk the backlog, every open item whatever its type, fill in missing fields, merge duplicates, and create a followup epic from the items the person picks. |
| [`codefall-fix`](skills/codefall-fix/SKILL.md) | Fix something small in one run: `plan` at tier 0 for one bead, then `implement` on it, behind one confirmation instead of two. Takes a bead, a bug report, an issue, or a description; stops and names `plan` when the work needs a plan document, an ADR, or more than one bead. Never merges to `main`. |
| [`codefall-mock-up`](skills/codefall-mock-up/SKILL.md) | Get the visual surface of a feature into the repository under `docs/mockups/`: import what a design tool exported, or make the mockup here, matching the app's own design system. |
| [`codefall-plan`](skills/codefall-plan/SKILL.md) | Decide how a feature gets built and put the work into the graph: a plan document under `docs/plans/` scaled to the change, ADRs for hard-to-reverse choices, and the tasks in Beads with their dependency edges, each carrying the acceptance criteria it is verified against and the test case where one is called for, with a task that sets the test harness up first when the project has none. |
| [`codefall-implement`](skills/codefall-implement/SKILL.md) | Execute the graph: claim ready beads, build each in a worker worktree with tests as part of done, write the test case a bead's criteria name before the code, verify against acceptance criteria, open PRs, and walk the waves until the frontier is empty. Never merges to `main`, and sets a test harness up only as the task `plan` gave it. |
| [`codefall-review`](skills/codefall-review/SKILL.md) | Review something and fix what the user accepts: uncommitted work, a branch, an open PR, a path, a document, or a description of what to look at. A subagent or another harness reviews, the session triages with the user and applies what they take, and every finding is committed under `.codefall/reviews/`. |
| [`codefall-test`](skills/codefall-test/SKILL.md) | Run what the project declares: every suite, the subset the changed files reach, a named subset, or one test case in its `spec` or `agentic` modality. A spec case runs through the project's own runner; an agentic case is driven step by step and judged against the case's criteria. Every run is reported under `.codefall/tests/`, and findings are triaged rather than turned into edits that make a run pass. |
| [`codefall-equip`](skills/codefall-equip/SKILL.md) | Equip a project with the four things the other verbs need it to have: the local-environment scripts `codefall-refresh` runs — `start` and `update`, declared under `local`; the test harness `codefall-test` runs cases through — a spec runner per surface, its configuration pointed at the testing root, declared in `test.runners` and with its commands recorded in the testing root's `AGENTS.md`; the agents `codefall-review`, every consult, and `codefall-implement`'s workers reach for — how a harness is called, under `harnessConfig`, and the `agents` lists, set up from any harness; and the document landing — the GitHub Action that merges a document pull request once a person adds the `auto-merge` label to it or approves it, and the label itself. Finds what the project already has or drafts it from what the repository or the session shows. One track per run; scaffold and implement follow the local and test ones as procedures. |
| [`codefall-refresh`](skills/codefall-refresh/SKILL.md) | Take the user from wherever they are to the default branch, current: leave a feature branch or an implement worktree for the primary checkout, switch to the default branch and fast-forward it, clean up the branch and worktree whose work has merged, sync the Beads database with its Dolt remote, run the declared `start` and `update`, record the commit the environment now matches, and turn a failure into a sentence that says what to do. Safe to run at any time. |

`codefall-upgrade` and `codefall-equip` are explicitly invoked and carry
`disable-model-invocation: true`, since each changes the install or the settings. Every other verb
an agent may run too, and a verb runs the verb upstream of it when the work needs it, so a person is
never told to run a command and come back: `specify` runs `mock-up`, `plan` runs `specify` and
`mock-up`, `implement` runs `review` and `test` on the epic's work and the next round itself, and
all three run `plan`'s Revise mode for the revision beads they file. A delivery runs as rounds of
implement, review, test, and triage from one gate, each handoff a bead, a document, a report, or a
pull request; what a verb decides on its own, and what it records as a question for a person, is
in [`shared/decisions.md`](shared/decisions.md). A document verb pushes and opens its pull request
without asking and tells the person to add the `auto-merge` label when they want it merged or to
have someone approve it; the GitHub Action `codefall-equip landing` installs merges a labelled or
approved pull request, and no verb adds the label or approves. A person merges every code pull request. The extension also ships hooks per harness, defined
under [`hooks/`](hooks/): a `PreToolUse` guard that denies merges and pushes to the default branch
everywhere, `gh stack merge` among them, plus, for the harnesses that have the event (Claude Code,
Codex, and OpenCode), a
`SessionStart` prime on what Beads knows and a notice naming what the project needs done — the
checkout behind the default branch, an environment that has not been refreshed since `HEAD` moved, a
testing root or a runner nobody has declared, a Beads precondition that is blocking. The notice
reads the shared preflight, prints nothing when everything is current, and reports only: no hook
pulls or runs the project's `update`. The shared scripts both hooks run live in `hooks/shared/`;
`codefall project init` merges the definitions or copies the plugin.

`codefall project init` copies three of the directories here and leaves the rest. `skills/` goes
into each chosen harness's own skills directory, because that is the only part a harness finds by
convention. `hooks/shared/` and [`shared/`](shared/) go into the project's `.codefall/`, once per
install whatever harnesses were chosen, because every path that reaches them is codefall's at both
ends — a skill names a shared file `../../../.codefall/shared/<file>`, and every harness's hook
definition names `.codefall/hooks/shared/…`. The per-harness definitions under `hooks/<harness>/`
are read straight from the binary and never copied, and so are the documents under
[`agents/`](agents/): the four sections `init` writes into a project's `AGENTS.md` and the two
skeletons it writes at the testing root. This file, [`AGENTS.md`](AGENTS.md),
[`skills/AGENTS.md`](skills/AGENTS.md), [`docs/`](docs/), and each skill's `NOTES.md` are written
for someone working on codefall and are installed nowhere.
[ADR-006](../docs/adrs/ADR-006-install-layout.md) records the layout.

See the [architecture guide](../docs/guide/architecture.md) for the architectural stance and the
surface catalog, and the [repository README](../README.md) for installation.

## License

[MIT](../LICENSE) — Copyright (c) 2026 Livid Labs, LLC, authored by Dave Jensen.

The templates under `skills/codefall-scaffold/templates/`, and everything `codefall-scaffold` copies
from them into your project, are additionally available under [0BSD](../LICENSE): no attribution, no
notice, no obligation. Your architecture documents are yours.
