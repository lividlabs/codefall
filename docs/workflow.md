# How codefall works

codefall is a set of verbs — skills a coding harness runs on request — plus the CLI that installs
them into a project. The verbs chain from an idea to open pull requests, and every step leaves
something in the repository or in the task graph that the next step reads. Humans decide at each
gate; a person merges every code pull request, and a GitHub Action the project installs merges a
document pull request once a person adds the `auto-merge` label to it or approves it. This file is
the map; each verb's `SKILL.md` under [`extensions/skills/`](../extensions/skills/) holds the
procedure, and the [guide](guide/) explains each one for the people using it. This file is edited here; the three
sections from *The chain*
on are copied into [`extensions/shared/workflow.md`](../extensions/shared/workflow.md), which `init`
installs, by `extensions/scripts/workflow-sync.sh --write`, and CI fails when the copy drifts.

## What `init` puts in place

`codefall project init` (or `codefall project create` for a new directory) asks which remote the
project uses, GitHub or none, and requires `gh` only for GitHub. It then asks which harnesses the
project uses and installs for each:

- the skills, into the harness's own skills directory (`.claude/skills/`, `.agents/skills/`), because
  that is the one place a harness finds them by convention;
- `.codefall/`, once for all harnesses: `project.json` (what the project told `init`, read back by
  the verbs), `manifest.json` (what the last run wrote), `hooks/shared/` (the guard scripts), and
  `shared/` (the files every skill reads and the scripts a verb runs);
- two hooks: a `PreToolUse` guard that denies merges and pushes to the default branch, and, where
  the harness has the event, a `SessionStart` prime on what Beads knows plus a notice naming what
  needs attention — `main` moved, the environment stale, a runner nobody declared, a Beads
  precondition blocking. The notice reports and never pulls or runs anything;
- marked sections in the project's `AGENTS.md` — Codefall, Beads, Local environment, Testing — and
  the testing root with its `test-cases/` directory. The Codefall section is the frame the other
  three sit inside, and it points at `.codefall/shared/workflow.md`, the installed copy of the
  chain, the verbs beside it, and who is authoritative for what;
- the entries other tools read: `.ignore` for what codefall commits and nobody greps, `.gitignore`
  for the refresh stamp, the per-user `.codefall/user.json`, and a test run's output, and
  `.gitattributes` for a union merge of bd's append-only interaction log, each appended only when
  the file does not already name it.

`codefall doctor` checks that all of it is present and runnable. [ADR-006](adrs/ADR-006-install-layout.md)
records the layout. `codefall config` changes who reviews, consults, and builds in `project.json` and
the persona in `user.json` afterwards, one command at a time and without prompting.

## The chain

`upgrade` and `equip` are invoked deliberately by a user (`disable-model-invocation: true`), because
each changes the install or the project's settings. Every other verb an agent may run too, and **a
verb runs the verb upstream of it** when the work needs that verb's judgment: `specify` runs
`mock-up` for a requirement with a visual surface, `plan` runs `specify` to settle a `Draft` spec
and `mock-up` for a requirement still waiting on one, and `specify` runs `envision` when a vision
needs more than a text amendment, `implement` runs `review` and `test` on the epic's work when its
frontier is empty, and `implement`, `review`, and `test` run `plan`'s Revise mode for the
revision beads they filed. It runs in the same session and on the same branch, under the
confirmation the verb already holds, and asks the person only for a product decision; nobody is
told to run a command and come back. `plan` with technical decisions it set aside asks once
whether to settle them with sensible defaults now or leave them for an engineer, and on "now"
reaches `Ready` and beads in the same run. Whichever way a verb starts, it reports what it found
and what it decided, per `.codefall/shared/decisions.md`: a recommendation it can give a reason
for is applied and reported; a product decision, a hard-to-reverse choice the project's stance
gives no default for, and a preference the person has stated are consulted on once and then
recorded as a human bead with the best default taken.

The work on one epic from the plan's graph to the human merge is a **delivery**, taken in
**rounds** of `implement`, `review`, `test`, and a triage of everything the round found. A
delivery ends when the epic has no open children but the landed bead and any human bead, and the
last test run against it passed. `implement` on an epic runs the whole delivery from one gate:
when its frontier is empty it runs `review` and `test`, triages what they found, picks the next
round's batch, the P1s and P2s plus what it judges worth the round, and goes again, until the
delivery is done, nothing in the batch can be built, or the round number reaches a ceiling; a
person who wants one round at a time says so at the gate. A *run* is one invocation of one verb; a
*session* is one conversation. Every handoff between verbs is a bead, a document, a report, or a
pull request, so a `/clear` between verbs loses nothing, and a run that stops names the one
command that resumes it. In order:

| Verb | Reads | Writes | Hands to |
| --- | --- | --- | --- |
| `envision` | whatever the user arrived with: a sentence, a pitch document, a folder of mockups | `docs/visions/VISION-NNN-slug.md`, the *why*; sources kept verbatim under `docs/visions/sources/` | `scaffold` requires one; `specify` may draw on one |
| `scaffold` | a vision; an interview for what a template cannot decide; the project's consult agents when a stack stays open; a library's own documentation, when a profile has the language and no notes for the library | ratified ADRs, scoped `AGENTS.md` files, a decision log that quotes the person's description when there is no vision, and, by default on a new project, project files, boundary lint, the `start` and `update` scripts, and the test harness for each surface that has a runner | a project ready for `specify` |
| `specify` | the idea or vision, or, before the project's first spec, the description and product detail `scaffold` left in the decision log; an audit of what already exists, and an engineering review of the draft by a subagent reading it against the code; the project's consult agents for a question of fact the user cannot answer | `docs/specs/SPEC-NNN-slug.md`, the *what*: requirements with EARS acceptance criteria, mirrored to the tracker, when the project has one, as a parent issue and one child per requirement; the mockups its requirements need, made through `mock-up` in the same run | `plan` |
| `report` | the person who saw a bug, interviewed; the running product, driven through their steps; a test run's report or an issue they filed; in its `triage` mode, the backlog in Beads, every open item whatever its type | `docs/bugs/BUG-NNN-slug.md`, what is wrong: the steps, the expected and actual result, evidence committed beside it, whether it reproduced, and EARS acceptance criteria, mirrored to one tracker issue when the project has one; one bead, triaged by type, area, priority, and size per `.codefall/shared/triage.md`; in `triage` mode, the backlog's fields and a followup epic created from the items the person picked | `fix` or `plan`; `implement`, for a followup |
| `mock-up` | a design-tool export, or nothing; run by `specify` or `plan` for a requirement that needs one, or alone | `docs/mockups/<slug>/`, matching the app's own design system | `plan`; a requirement whose Design notes still say `Mockup: pending` is one `plan` runs `mock-up` for before it starts |
| `plan` | the spec, the vision, the code; the project's consult agents for a technical point it cannot settle | `docs/plans/PLAN-NNN-slug.md`, the *how*, scaled to the change, or one plan per shippable increment when the work is more than one delivery, each later epic waiting on the one before it; ADRs for hard-to-reverse choices; beads with dependency edges, each carrying its acceptance criteria and, where the task is verified through the wired product, the test case and its criteria, with a task at the front of the epic that sets the test harness up when the project declares no runner for that surface; or, when the person chose to leave the decisions it set aside for an engineer, a `Draft` carrying them | `implement`; `plan` again, for a `Draft` with decisions needed |
| `implement` | ready beads, an epic, or a plan; the project's work agents, proposed per bead with a model and an effort at the gate; its consult agents when a worker fails or a question is not the run's | a worktree per task, or one for the whole of a serial stack, the test case before the code, verification against the bead's criteria and the project's checks, a pull request per task, walked in waves on an epic branch or as a serial stack when the graph is a chain, until the frontier is empty; then `review` and `test` on the epic's work, a triage of everything under the epic, the next round's batch, and the next round, until the delivery is done or a stop it names | the human, who merges when the graph is empty and answers the human beads; `plan`'s Revise mode, which it runs itself for a disagreement that moves work |
| `review` | anything live: uncommitted work, a branch, a PR, a commit range, a path, a document, an epic's work; the project's consult agents for what the reviewer could not settle | `.codefall/reviews/`, a JSON and Markdown pair per review; fixes on the target's branch for the findings worth fixing; on an epic's work, the problems as beads triaged per `.codefall/shared/triage.md`: children of the epic when they are the epic's, built by `implement` in the next round, and open bugs beside it otherwise | the human; `test`, on an epic's work; `plan`'s Revise mode, which it runs itself for a finding that moves work |
| `test` | what the project declares: suites, the changed subset, one case in its `spec` or `agentic` modality, or an epic's work on its branch | `.codefall/tests/`, a report per run; findings triaged, never an edit that makes a run pass; on an epic's work, the problems as beads triaged per `.codefall/shared/triage.md`: children of the epic when they are the epic's, built by `implement` in the next round, and open bugs beside it otherwise | `implement`, whose round boundary takes the next batch; `fix` or `plan` for work outside a delivery; `report`, when the user wants a bug document |

A contained fix skips the documents: `plan` writes beads only when a change stays inside one
component and comes to a task or two, and `specify` is for features, not every change. A bug a
person saw starts at `report` instead of `specify`; a bug a test run found starts as the issue `test`
files on the user's word. Either way `plan` finds its cause before it chooses a tier. `fix` runs
the two steps for one such change in a single run: `plan` at tier 0 for one bead, then `implement`
on it, behind one confirmation, stopping to name `plan` when the work needs a document, an ADR, or
a second bead. It takes a bead, a bug report, an issue, or a description.

The chain runs backward at the moment a step finds an earlier document wrong. A verb amends any
upstream document, at any distance, in its own run and its own pull request, when the document's
lifecycle allows the edit (a `Draft` or `Ready` spec, plan, or vision; never an `Active` vision
or a ratified ADR), the amendment is text that moves no work (no task row changed, no criterion a
bead cites retired or reworded; a spec is amended by appending), and the user takes it at the
confirmation the verb already holds. Every document between the change and the step is amended
together, or none is. What fails those tests is filed as a bead labelled `plan-revision` with the
plan's path as its `spec_id`; `plan` lists those at its start, and its Revise mode closes each
one: amended into the document, turned into a task row, or rejected with why. An amendment
`implement` or `review` makes is also recorded as a closed bead labelled `plan-amended`, with the
same `spec_id`, so which documents were wrong, and where, can be listed later.
[ADR-008](https://github.com/lividlabs/codefall/blob/main/docs/adrs/ADR-008-upstream-amendments.md)
records the rule.

Every item a verb finds during a delivery — a code discovery, a cleanup, a deferred review finding,
a bug a test run found, a revision bead — is triaged first, per `.codefall/shared/triage.md`,
whatever its kind. One that stops the epic from shipping, that the epic's changes caused, or that
sits in code the epic is changing is the epic's: a `deferred` child, taken at a round boundary, or
an `open` child when the round still running should build it. One in a feature the epic never
touched sits beside it, as an `open` bead with no parent, typed and labelled with its area,
priority, and size, where `fix` picks it up or `report`'s triage mode creates a followup epic from
it; the rest is judged by whether it is near the work, P1 to P3, and leaves the delivered work
better. An item already filed is a comment on the bead that exists, and one that is not an issue is
named in the report and never filed. The same fields go on every item a verb files, so the backlog
reads as one list whoever found it, and `report`'s triage mode given an epic re-triages that
epic's deferred children the same way. The round number is metadata on the epic, written by
`implement` alone at its round boundary, which also runs `plan`'s Revise mode for open revision
beads, triages everything under the epic, picks the batch, and decides whether another round runs:
three exits are mechanical, the delivery done, nothing in the batch buildable, and a ceiling of
ten rounds; everything else is a signal weighed with the default to continue, and a consult before
a stop on signals.
Each verb prints the delivery's one-line chart from
`.codefall/shared/delivery.sh` at its start and in its close-out — the epic, the round, and the
children closed over the children in all, counted as `bd epic status` counts them — appends one
line to the epic's notes (`round N (verb) [date]: what happened`, with the decisions it made and
the human beads it filed counted and named), writes each decision on the notes of the bead it is
about, and then says it is safe to `/clear`.
[ADR-013.7](https://github.com/lividlabs/codefall/blob/main/docs/adrs/ADR-013.7-deliveries.md)
records the rule.

## Keeping the project current

Four verbs sit beside the chain rather than in it:

- **`equip`** builds and rebuilds what the other verbs need the project to have. One track is the
  local environment: `start` and `update`, declared under `local` in `.codefall/project.json`
  ([ADR-005](https://github.com/lividlabs/codefall/blob/main/docs/adrs/ADR-005-local-environment-scripts.md)).
  The other is the test harness: a spec runner per surface, declared in `test.runners`, its
  commands recorded in the testing root's `AGENTS.md`
  ([ADR-007.2](https://github.com/lividlabs/codefall/blob/main/docs/adrs/ADR-007.2-test-cases.md)).
  The third is the agents: how another harness is called, under `harnessConfig`, and who reviews,
  consults, and builds, in the `agents` lists, set up from any harness
  ([ADR-009.7](https://github.com/lividlabs/codefall/blob/main/docs/adrs/ADR-009.7-agents.md)).
  The fourth is the document landing: the GitHub Action that merges a document pull request once
  a person adds the `auto-merge` label to it or approves it, and the label itself, with the branch
  rule read and
  reported, never changed
  ([ADR-014](https://github.com/lividlabs/codefall/blob/main/docs/adrs/ADR-014-upstream-verbs-and-document-landing.md)).
  One run equips one track, and each lands as its own pull request, which a person merges. What a
  search leaves ambiguous is consulted on once before the one question. Two other verbs follow the
  first two tracks. `scaffold` sets up the scripts and the harness in its own pull request when it
  writes project files, and `implement` builds the harness task `plan` put in an epic, as a pull
  request of its own. A feature task's pull request never sets a harness up.
- **`refresh`** is what to run instead of pulling by hand, and it ends on `main` wherever it
  starts: leave a feature branch or an implement worktree for the primary checkout, switch it to
  `main` and fast-forward it, delete the branch and remove the worktree it left when their work is
  merged, `bd sync` the beads with their Dolt remote, run `start`, run `update` when the commit
  moved, record the commit in a git-ignored stamp. Uncommitted work in the primary checkout stops
  it. It never rebases, stashes, deletes a remote branch, or settles a conflict the sync halts on.
- **`upgrade`** brings the install and the documents current, in that order. When the manifest
  records an older version than the binary's, it offers `codefall project upgrade`, runs it only on
  a yes, and puts the command's breaking changes and its question to the user. Then it brings a
  scaffolded project's documents up to the current templates, reporting each difference with its
  provenance and applying only what the user takes. For each new ADR that supersedes an old one, it
  offers a debt issue on the project's tracker, with an epic bead beside it. The issue asks whether
  the new ADR leaves technical debt in the code, and whoever takes it reads the code. It also
  handles first-time adoption of the stance on an existing repo. A missing template the user declines is recorded and not offered
  again, and `/codefall-upgrade adopt` offers the declined ones again.
- **`codefall project upgrade`** prints the breaking changes recorded between the installed version
  and the binary's and asks to continue, then reinstalls the skills, shared files, and hooks for
  the harnesses the settings record, replaces its own marked sections and registrations, rewrites
  a harness name still spelled the old way, points a `$schema` URL an earlier release wrote at the
  current one, removes what the previous install wrote that this one does not ship, and touches
  nothing else. `codefall project init` runs once and refuses a project that has a manifest, naming
  `codefall project upgrade`
  ([ADR-010](https://github.com/lividlabs/codefall/blob/main/docs/adrs/ADR-010-upgrade.md)).

The scripts stay current at the point of introduction: a task that adds infrastructure, a
dependency, a migration, or generated code changes `start` or `update` in the same pull request.
`plan` names it in the task, `implement` counts it toward done, and `review` carries a lens for it.

## Who is authoritative for what

- **Documents in the repository** are canonical for the why (vision), the what (spec), what is
  wrong (bug report), and the how (plan). Each carries a `Status` that describes the document only.
- **The tracker** mirrors specs and bug reports so people can see what is ready, in progress, and
  done; the document stays canonical. Which tracker is `tracker` in `.codefall/project.json`, and
  that value names the profile a verb reads, `codefall-specify/trackers/<name>/PROFILE.md` and
  `codefall-report/trackers/<name>/PROFILE.md`: `github` is GitHub Issues in the repository
  `github.issuesRepo` names, and `beads` is no mirror at all — the documents and Beads carry
  everything, and a verb that would create, search, refresh, or close an issue does nothing. Beads
  holds the tasks under either. The tracker is the project's own, and the only tracker a verb files
  on, comments on, or edits; a `gh issue` command names it with `-R` when it is not the
  checkout's remote. A bug a verb finds in codefall itself, or in any other repository, is handed to
  the person as a finished issue — a title and a body, ready to paste — and named in the verb's
  report. No verb files it, and no verb offers to: a yes given inside a run reaches this project and
  nothing beyond it, and filing on another repository is the person's own act, on their own account.
  One exception reaches codefall's tracker. When no supported profile has a surface's language,
  `scaffold` and `upgrade` search `lividlabs/codefall` for a request for that stack, and offer a 👍
  reaction and a comment on an open one, posted on the person's account only on a yes. A new
  request is never filed there; it is handed over like a bug (ADR-017.2).
- **Beads** is authoritative for task state from the moment a plan's staged task table is approved
  and becomes beads. A plan keeps its task table — the tasks, edges, and plan refs it decided,
  under the epic's ID — and never a copy of work state.
  The database on a machine is a local Dolt copy; the team's is `refs/dolt/data` on the git remote,
  and only `bd dolt pull` and `bd dolt push` move it. Every verb that writes a bead pushes after the
  write, and `refresh` syncs before work starts, so `bd ready` answers for the team and not for one
  checkout. A project with no Dolt remote is told so once and works on this machine alone.
- **A task bead closes at done** — criteria verified, checks green, PR open — not at merge, because
  the close is what releases the next link in a stack. Gates carry the merge seam: every PR gates a
  "landed" bead inside the epic, and the next session's `bd gate check` turns merges into bead
  state. **The epic closes when the graph is empty and the code is on `main`**, and the graph is
  not empty while a child `review` or `test` filed is open.
- **Done is read from the graph.** `bd children <epic>` with nothing open but the landed bead, and
  the last test run against the epic passed. No verb declares a delivery done; the chart shows it.
- **No verb merges to `main`.** A person merges every code pull request: `implement` ends at open
  PRs and the link to the top of the stack, which lands every layer when merged on GitHub, `review`
  and `test` point at the stack the same way, and the guard hook denies the alternative in every
  harness. A GitHub Action the project installs with `equip landing` merges a document pull request
  once a person adds the `auto-merge` label to it or approves it and its diff holds only document
  paths; no verb adds the label or approves, and a project without the Action merges those by hand.
- **Everything short of the merge is the verb's.** A verb that writes to the repository branches
  from `main` before its first file, commits what it wrote by path, pushes, and opens the pull
  request without asking; a document never sits uncommitted on `main`. A document verb opens an
  ordinary pull request, a draft only while the document is `Draft`, and its report says to add the
  `auto-merge` label when the person wants it merged or to have someone approve it; `scaffold`,
  `equip`, and `upgrade` open one a
  person merges. `implement` does this per task, as one GitHub stack per epic; documents do not
  stack. All of them follow `.codefall/shared/landing.md`, the shared landing procedure.
- **The context that finds a problem never fixes it.** `review` runs in the first agent this machine
  can run from the review list of the project's entry for the harness the session is in, else its
  `default` entry, a subagent of the current harness with nothing configured, and `via=` overrides
  that for one run. Wherever it runs, that context reviews
  and this session triages and applies. A test criterion is never written from the
  implementation it verifies, and never edited to make a run pass.
- **A skill refuses only what it cannot do.** A missing runner, tool, or tracker profile is an exit;
  disagreement about size or fit is said aloud and then the user's call is followed.
- **A run decides what it can give a reason for.** `.codefall/shared/decisions.md` is the rule
  every verb reads: a recommendation that is reversible, inside the run's scope, and has its
  reason in a sentence is applied and reported, not asked; a product decision, a hard-to-reverse
  choice the project's stance gives no default for, and a preference the person has stated are a
  person's. A document an interview produces is shown before its first write, and `implement`'s
  go gate on an epic is the one gate of a delivery. Every decision is written on the notes of the
  bead it is about, or on the epic, naming who decided.
- **A consult proposes; the session decides.** A run that cannot settle a question that is not its
  own puts it once to the consult list of the project's entry for the harness the session is in,
  else its `default` entry, a subagent of the current harness when nothing is configured, and
  reads the answer as analysis: never a write, never an ADR, never a stand-in for a preference the
  user has stated, and every consult named in the report. An answer that settles it is applied;
  one that cannot becomes a bead labelled `human`, carrying the question and the default the run
  took, and the run continues, stopping only when nothing it has left can be built without the
  answer.
- **A worker in another harness never pushes.** `implement` may give a bead, and `review` the fixes
  the person took on a branch, to an agent from the work list, which works through `.codefall/shared/run-worker.sh` in a worktree, with scoped
  permissions and with `git push`, `gh`, and `bd` refused. The worktree is not a sandbox for every
  harness, so the script also reports any change to the repository's git config or hooks. The
  session that ran it restores what that report names, reviews the diff against the bead, re-runs
  the checks, confirms each new test fails against broken code, and pushes itself.
