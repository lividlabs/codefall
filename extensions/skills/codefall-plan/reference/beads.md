# Beads: creating and verifying the graph

Read before creating the graph (step 9); *The harness task* and *Cut at build boundaries* are read
at step 6, while the tasks are being staged. At tier 0, which skips step 6, the whole file is read
at step 4, so that step 7 shows every bead the run will create, the harness task included.

## Contents

- What gets created
- The test case in a bead's criteria
- The harness task
- Cut at build boundaries
- The graph file
- Name the beads
- Verify the graph
- Publish the graph

## What gets created

| Bead | One per | Type | Body |
| --- | --- | --- | --- |
| Epic | plan document | `epic` | The Overview, and the path to the document |
| Task | Tasks row | `task`, or `bug` where it is one | What to do, the plan ref, and acceptance criteria |

**Every task bead carries acceptance criteria** — two to five checkable statements, drawn from the
spec requirements the task serves and the Hard Constraints that bind it. A criterion that traces to
a spec requirement cites it (`R3: context survives a restart`). Write them as checks, not restated
task text; `codefall-implement` verifies them before closing the bead.

Tier 0 has no epic. One or two beads are created directly, with the reproduction, the cause, and
acceptance criteria in the body — the bead must be self-sufficient. Each is created with `--id`:
`<prefix>-<tracker ref>` (`gh-123`, `jira-ABC-42`) where a tracker issue exists, with
`--external-ref` set to the same value, else `<prefix>-<slug>`. A taken ID is refused; append `-2`
and retry. `<prefix>` is what `bd config get issue_prefix` prints.

**A fix for a bug report** is type `bug`. Its body names the report's path, its reproduction is the
report's steps, and its criteria are the report's, each citing its identifier in full —
`BUG-012-AC-01`. The tracker ref in its ID is the report's `**Issue:**` row.

## The test case in a bead's criteria

A task whose work is verified through the wired product — the real interface, against the real
services, as a user meets it — carries a test case, and the bead's acceptance criteria are where it
is written. Nothing is created here: `codefall-implement` writes the case file from these criteria
before it writes the code, and `codefall-test` runs it.

Three things go in the criteria.

- **The case**, as `<area>/<slug>` — a product area and a hyphenated slug. That is the path the file
  takes under the testing root's `test-cases/`, and it is the case's identifier.
- **The modalities**, `spec`, `agentic`, or both. `agentic` only where verifying an outcome needs
  judgement — generated prose, conversational behaviour, visual wrongness a locator cannot assess.
  `spec` otherwise. Neither where unit tests verify the task, and a driver being available is not a
  reason to add one.
- **Every criterion the case will hold**, each carrying its source. A criterion that restates a spec
  criterion cites it in full — `SPEC-003-REQ-01-AC-01`, the form `codefall-specify` writes and the
  form `grep` finds; one that restates a bug report's criterion cites `BUG-012-AC-01` the same way.
  A criterion that goes further is marked `derived`, cites the requirement it elaborates —
  `SPEC-003-REQ-01` — and says in one line what it adds: a boundary, a negative path, error handling. A case covers every criterion of the requirement it tests, or records why one was
  dropped.

```
Case: checkout/place-order · modalities: spec, agentic
1. An order placed with a valid card reaches a confirmation naming the order id.
   (SPEC-003-REQ-01-AC-01)
2. A declined card leaves the cart intact and states why, without charging.
   (derived from SPEC-003-REQ-01 — the negative path; the spec names only the accepted card.)
```

**The implementation is never a source.** Not the code, not clicking through the application to see
what it does, not a pull request's own text. Reading code for mechanics — a control's role, its
accessible name — is allowed; reading it to decide what should happen is not.

**A gap the criteria expose is appended to the spec, in this run.** Where the spec is silent or
ambiguous, draft the criterion in the spec's own EARS form under the requirement it belongs to,
taking the next `AC` number — numbering is append-only, so nothing already cited moves — and show
it at step 7 beside the task plan as a spec amendment. On yes, the bead's criterion cites the new
identifier in full; the spec is edited on this run's branch at step 8, and the requirement's tracker
issue is regenerated per the *Refreshing* sequence in
`../../codefall-specify/trackers/<name>/PROFILE.md`, the existing-requirement case alone. On no, the
criterion is written marked `derived`, which from here on means the spec was offered it and
declined. Nothing is patched into the case.

**The user's approval of the task plan is the sign-off** the derived criteria need, so every such
criterion is shown at step 7 and nothing later asks again.

The case-file format `codefall-implement` writes to is
`../../codefall-test/reference/case-file.md`.

Every bead gets `--spec-id` set to the plan document's path, so `bd list --spec <path>` finds a
plan's beads from the graph side, as `bd list --parent <prefix>-PLAN-NNN` does from the epic.
The epic gains children this run never creates: `codefall-implement`, `codefall-review`, and
`codefall-test` file what they find under it, with `--parent` and a `discovered-from` edge, and
those are not Tasks rows; `revising.md` says how a later run tells them apart.

## The harness task

A *test harness* is the runner for a project's test cases, Playwright or `go test`, and
`codefall-implement` starts no task that carries a case until one is declared. Setting it up has a
task and a pull request of its own, never a share of a feature's.

**When a task carries a test case**, find its surface in *The runner each surface takes*, in
`codefall-equip`'s testing reference (`reference/testing.md` in that skill's directory), and read
`test.runners` in `.codefall/project.json`. When no declared runner covers that surface, add one
task to the plan:

| Field | What it is |
| --- | --- |
| Title | `Set up the test harness`, exactly: `codefall-implement` and later plans find it by that |
| Place | The first row: `T1` in a new plan, the next unused number in a plan that exists |
| Depends on | `—`, or the task that creates the package or module the runner goes in, when this plan has one |
| Who waits on it | Every task that carries a test case |
| Plan ref | `Tasks`; the body is the whole brief |

One task covers every runner that is missing. A surface that table gives no runner, or does not
list, gets no task.

**A declared runner that covers the surface wins.** That table gives an HTTP API Playwright and a Go
service `go test`, so a Go service that serves HTTP is covered by either, and a project that
declares `playwright` for it needs no task. When neither is declared, a Go surface takes `go test`
alone.

**When one task both creates the package and carries a case, split it**, or each would wait on the
other. The package, its manifest, and its build files become a task with no case, the harness task
waits on that one, and the rest, with the case, waits on the harness task.

**Look for a runner the project already has**, per *What to search for* in the same reference. The
criteria say whether the task declares what is there or sets the default up:

```
Runner: playwright, for the web front end — set up; no configuration exists.
1. `test.runners` in `.codefall/project.json` names `playwright`, and its configuration collects from
   `testing/test-cases`.
2. The Runners section of `testing/AGENTS.md` has its run-all and run-one commands.
3. The declared `update` installs what it needs, and a second run exits `0` quickly.
4. Every check under *Proving it* in codefall-equip's testing reference passes.
```

**With no `local` block, there is no `update` to add a step to.** A task that sets Playwright up is
then the first one that introduces a tool, so it carries the "equip the project" criterion that step
6 gives such a task, and later tasks do not. Search for existing scripts as *No `local` block yet*
in `codefall-equip`'s followers reference says, and write what the task will do in place of
criterion 3:

```
3. The project declares no `local` block, so this task equips it: `make dev-up` is declared as
   `start`, and `update` is drafted. `update` installs Playwright's browsers, and a second run exits
   `0` quickly.
```

When the harness task waits on one that creates the package, that earlier task is the first to
introduce a tool and carries the criterion instead. A task that sets up `go test` alone installs
nothing and needs no criterion 3.

**The person's approval at step 7 stands in for starting `/codefall-equip`**, which only a person
may start because it changes settings. Show the task's criteria there. A Revise run that another
verb started has nobody to approve them, so it adds no harness task: it adds the row that needs
the case, and the report names `/codefall-equip test`.

**The task is setup, not design.** It counts toward neither the tier nor the size of the delivery,
and calls for no ADR and no conditional section. At tier 0 it is one more bead,
`<prefix>-test-harness`. Each bead that carries a case depends on it,
`bd dep add <bead> <prefix>-test-harness`, and the report's last line names it.

**Search the graph before adding it**, closed beads included, because a bead closes when its pull
request opens and not when it merges:

```bash
bd list --all --title-contains "Set up the test harness" --limit 0
git fetch origin && git show origin/<default branch>:.codefall/project.json
```

A harness task has not merged while the runner its criteria name is missing from `test.runners` on
the default branch. Its bead's comments name its pull request. When one that covers this surface has
not merged, add no second one, and wait on it instead:

| Where it is | What waits, and on what |
| --- | --- |
| In this plan's own epic, as when a revision adds a row with a case | The new row, on that task. Closed or open, the epic's branch or stack carries it |
| In another epic | This plan's epic, on that epic, by the edge the increments reference beside this file gives. At tier 0, the bead with the case, on the harness task |
| In no epic, a tier-0 harness bead | This plan's epic, or the tier-0 bead, on that bead: `bd dep add <epic or bead> <harness bead>` |

A closed bead holds nothing back, so when the harness task outside this epic is closed already, the
report also names its pull request as the one to merge before `codefall-implement` runs. In a split,
the first plan with a test case carries the task, and the later ones wait already.

**`test=undeclared` in the preflight** means the project has no testing root. Add the task, and say
in the report that `codefall project upgrade` declares the root before `codefall-implement` can
build it.

## Cut at build boundaries

Tasks are usually cut by feature, and the compiler does not respect that cut. A task that deletes,
narrows, or renames something other code uses — a type, an enum member, an interface, an exported
function, a database column — breaks every piece of code that uses it the moment it lands. When
that code belongs to other tasks, there is no point at which the first task builds and passes its
tests on its own, so it cannot be merged by itself, whatever the staging table says.

The example this rule comes from: a shared list had states that included `SENT` and `ACCEPTED`,
and a feature replaced them with a `TEMPLATE` state. The work was cut into three tickets — change
the list of states, the sharing work, the templates work. The moment the first ticket removed the
two states, the sharing and templates code that still used them stopped compiling. The three
tickets had to land as one pull request, after each one had absorbed part of the others.

**Before writing the staging table**, look at each task that deletes or renames something. List the
code that uses it. If any of that code is another task's, do one of two things and say which in the
plan:

| Fix | When | What the tasks become |
| --- | --- | --- |
| **Keep the first task add-only** | The new thing can live beside the old one for a while | The first task adds the new state, the new optional field, the new function, and touches nothing that uses the old one. The deletion of the old thing moves into the later task that updates that code |
| **Merge the coupled tasks** | The change is a deletion or rename and cannot be split | One task does the change and updates every user of it. Do not stage it as three |

The cost of missing this is a round trip: `codefall-implement`'s worker is told to report a task cut
wrong as a `plan` discovery rather than widen its scope, and the discovery comes back here as a
revision. Catching it at the cut is cheaper.

## The graph file

`bd create --graph` takes a graph file and creates every node and edge in one call, then prints the
mapping the document needs. The plan's node keys **are** the Tasks table's local IDs.

```json
{
  "nodes": [
    { "key": "EPIC", "type": "epic",
      "title": "PLAN-007: Stage context handoff",
      "description": "<the Overview, and docs/plans/PLAN-007-stage-context.md>" },
    { "key": "T1", "type": "task", "parent_key": "EPIC",
      "title": "Add StageContext type + serde",
      "description": "<what to do> · Plan ref: PLAN-007 § Components and Interfaces" },
    { "key": "T2", "type": "task", "parent_key": "EPIC",
      "title": "Wire context load into /scaffold",
      "description": "<what to do> · Plan ref: PLAN-007 § Architecture" }
  ],
  "edges": [
    { "from_key": "T2", "to_key": "T1", "type": "blocks" }
  ]
}
```

```bash
bd create --graph <graph.json> --dry-run    # validates the graph, creates nothing
bd create --graph <graph.json>
```

```
Created 3 issues
  EPIC -> booking-a2g
  T1 -> booking-unz
  T2 -> booking-s58
```

**The edge direction is the trap.** Despite the type name, `from_key` is the **dependent** and
`to_key` is the **blocker**: `{"from_key": "T2", "to_key": "T1", "type": "blocks"}` means T2 is
blocked by T1. It maps straight off the staging table — the row's own ID is `from_key`, and each
entry in its **Depends on** column is a `to_key`. Getting it backwards produces a graph that runs in
reverse, and nothing but the ready set will tell you.

**The graph file carries only these fields.** `key`, `title`, `type`, `description`, `labels`,
`priority`, `parent_key` on a node; `from_key`, `to_key`, `type` on an edge. Anything else is
**silently dropped** with a warning. Neither `--spec-id` nor `--acceptance` is among them, and
there is no ID field, so all three are set afterwards, in one pass over the creation output: the
rename below, then the update.

```bash
bd update <id> --spec-id docs/plans/PLAN-007-stage-context.md \
  --acceptance $'R3: context survives a restart\nHard constraint: one open write txn per booking'
```

## Name the beads

The graph is created with the hash IDs `bd` picks and renamed to the document's own numbering,
behind the project's prefix, before anything cites them:

| Bead | ID |
| --- | --- |
| Epic | `<prefix>-PLAN-NNN` |
| Task `Tn` | `<prefix>-PLAN-NNN-Tn` |

`<prefix>` is what `bd config get issue_prefix` prints. Never write a project's prefix into a
skill or a template; `bd create` and `bd rename` refuse an ID under another prefix. `bd rename`
carries the parent, the edges, and every reference with it.

```bash
bd rename booking-a2g booking-PLAN-007
bd rename booking-unz booking-PLAN-007-T1
bd rename booking-s58 booking-PLAN-007-T2
```

A rename refused because the ID exists means this plan's beads were created before, whatever
the callout says. Reconcile per `revising.md`; never create a second graph beside the first.

## Verify the graph

Creation is not verification, and a reversed edge is invisible in the creation output.

```bash
bd ready          # the unblocked set
bd dep cycles     # must find none
```

**The ready set must be exactly the rows whose Depends on column is `—`**, plus the epic. If a task
with prerequisites is ready, or a root task is not, the edges went in backwards — fix them before
the callout is rewritten, while the table still says it is staged. A later increment of a split is
checked with `bd ready --mol <its epic>` instead, because plain `bd ready` hides all of it while the
epic before it is open; the increments reference beside this file has the edge and the reason.

## Publish the graph

```bash
bd dolt push
```

A bead write is this machine's until it is pushed: the database is Dolt, and the team's copy is
`refs/dolt/data` on the git remote. Push once the graph verifies and before the callout is
rewritten, so a teammate's `bd ready` shows the same roots the table records. A project with no Dolt
remote says it skipped and exits 0: say once that the graph is this machine's, and carry on.
