# codefall-plan — where it came from

What this took from elsewhere, and what it deliberately did not, so nobody re-adds it. None of this
is instruction — the skill is the instruction.

## Taken

**From Kiro**, the primary model: the plan document's section set, and the principle that the
plan document is architecture only, with tasks living somewhere else. Kiro requires six sections —
Overview, Architecture, Components and Interfaces, Data Models, Error Handling, Testing Strategy —
and three of those are conditional here, because a required section with nothing behind it teaches
readers to skim. Also from Kiro: research inline rather than in sibling files, and bug fixes routed
away from the full artifact, which is tier 0.

**From spec-kit**: the Technical Context block, which forces concreteness where prose hand-waves;
the shape of the Alternatives table; and numbered-identifier traceability, which here is the local
task IDs and the Plan ref column.

**From a project's own describe skill**, compared against `codefall-specify` in October 2026: the
check at step 6 that a task deleting or renaming something other tasks still use cannot build on
its own, with its two fixes — keep the first task add-only, or merge the coupled tasks. That skill
had learned it from an epic cut into three tickets that had to land as one pull request. It was
weighed for `codefall-specify` and refused there: requirements are cut by what a consumer observes,
and a consumer never observes an enum member.

**From `codefall-envision`**: the `Related` row as a labeled list rather than a set of rows. A
new kind of upstream artifact costs a label rather than an edit to the template and the skill; when
a bug-report verb lands, its plans carry `bug: BUG-012` and nothing else moves.

**From `codefall-specify`**: status describes the document, never the work. It diverges from
`codefall-envision`, which carries an `Active` state because a vision has no tracker
representation to carry it. A plan has one — the beads it created — so there is no `Active` here.

## Dropped

**From spec-kit**: the constitution check, the phase gate and its re-check ceremony, the Project
Structure section, and the `research.md` / `data-model.md` / `quickstart.md` / `contracts/` file
sprawl. Codefall's stance is that what gets proposed gets built, so the gating and negotiation loops
have nothing to gate — what is kept is the structure that keeps documents scannable and
machine-parseable.

**A per-row hash in the Tasks table.** Beads holds the content that was created, so a later run
compares the document against the graph itself rather than against a record of what the document
used to say.

**A bead ID column in the Tasks table.** Every row's bead is `<prefix>-PLAN-NNN-Tn`; a column would
repeat that rule once per row.

**A "may be out of date" disclaimer over the table.** It teaches readers to distrust the table and
says nothing about how a difference is resolved. The callout instead dates the plan, says Beads is
authoritative, and names Revise as the reconciliation.

**Recording both the spec and its vision on `Related`.** A spec already names its vision in its
own `**Vision:**` row; a plan that carries both keeps a second copy of a link nothing keeps in
sync.

## Why the test harness is a task

`codefall-implement` starts no task with a test case until the project has a harness, and the person
used to find that out after go, one stop into the epic (#303). Plan is the first verb that knows a
case is coming, and its table is where the person approves work, so the harness is a row there. It is
one row and not a line in the first feature task, because its reviewer reads a dependency, a
configuration file, an `update` step, and a settings key, and a feature's reviewer did not ask to.
Every task with a case waits on it, the ones whose own runner already exists included: the cost is one
pull request's wait, and the edge needs no judgment.

A project that ran `init` and never `equip` has no `local` block either, so a Playwright task there
also equips the project. That is step 6's rule for the first task that introduces a tool, applied to
the task that now comes first. The other course, leaving the browsers out of `update`, would give
the next checkout a runner that cannot start.

It counts toward neither the tier nor the delivery's size, so a one-task fix does not earn a plan
document by needing a runner. The runner is the default codefall gives the surface, so no choice was
made that an ADR would record. A Revise run that `codefall-implement` starts adds no harness task,
since the approval that stands in for running `codefall-equip` is a person's.

## Why the Tasks table stays

The table used to collapse to a line mapping each local ID to the hash `bd` had picked, on the
reasoning that a task list left in a git-tracked document diverges from the graph and nobody updates
it. Two things changed. Beads took the plan's own numbering, so the line carried nothing a reader
could not derive; and Revise works row by row, editing the document first and the graph after, so
the table is the input to the one path that changes a plan's tasks. What can diverge is work
state, which the table never held. So the table stays, dated, with Beads authoritative for state and
for anything filed under the epic since, and the plans `AGENTS.md` forbids editing a plan bead's
title, edges, or ref with `bd` directly, which is what keeps the two level.
