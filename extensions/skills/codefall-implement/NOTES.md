# codefall-implement — where it came from

What this took from elsewhere, what it deliberately did not, and why the rules are shaped the way
they are. None of this is instruction — the skill is the instruction. This exists so nobody re-adds
something that was removed on purpose.

## Taken

**From the dev-implement skill pair** that preceded this extension: the worker-prompt pattern with
strategy encoded in `BASE_REF`/`PR_TARGET`, the go-block, wave execution with verified worker
results, the recovery table, and the humans-merge-`main` rule with its hook.

**From Kiro**: the one-task-at-a-time worker discipline and read-everything-first; drift
reconciliation at resume, which became the recovery table.

**From beads' own docs**: close-at-done with gates carrying the merge seam.

## Dropped

**From the dev-implement pair**: `MAX_STACK_DEPTH = 4` — the depth cap solved a cosmetic problem
and a 12-PR stack works; the two-skill split — one skill decides scope at run time; and the board
scripts — beads replaced the project board.

**Parallel stacks**, the original default, with spec-kit's rule that parallel means file-disjoint
and the file-scope prediction and hotspot rule that served it. In practice the classifier never
picked it, the prediction machinery was the largest part of the landing reference, and two stacks
each targeting `main` doubled every question about where a later round's bead goes. Two strategies
remain: the serial stack, and the epic branch for parallel waves (ADR-013).

**Restacking the stack bottoms onto `main` at integration.** It arrived with the import and was
never recorded here. Rebasing the bottom alone left every link above based on commits that no
longer existed, so the stack above it stopped merging cleanly. A scratch-worktree trial merge
replaced it for a week; then GitHub's own stacked pull requests (public preview, 2026-07-30) made
both unnecessary. GitHub rebases the layers above a merged one, and `gh stack rebase` cascades a
lower-layer fix. Integration now asks GitHub whether each layer is mergeable and nothing is rebased
or force-pushed by hand (ADR-014).

**From Kiro and spec-kit**: checklist gates and the converge audit — review is another verb.

## Adapted

**Gates attach to a landed child bead**, not to dependents and not to the epic. A stacked dependent
deliberately builds on its parent's branch, so gating it would block exactly what stacking allows.
`bd gate create` rejects an epic, and an epic already refuses to close while children are open, so
one extra child task carries the gates and the epic follows it.

**Workers do not self-claim with `bd ready --claim`**, diverging from beads' multi-agent docs. That
pattern arbitrates races between peer agents pulling a shared queue; this skill's topology is
dispatcher and workers, the root assigns work top-down, and the default embedded database is
single-writer besides. That is why every `bd` write is the root's: architecture, not etiquette.

## Why there is no depth cap

A deep stack used to cost a muddy three-dot diff on the top PR until the chain drained. GitHub's
stacked pull requests show each layer its own diff, so that cost is gone; what remains is
wall-clock, disclosed at the go gate. Any DAG serializes into a single stack by topological order,
so the single stack is always available and costs nothing in structure.

## Why workers are verified, never trusted

A worker can run its whole verification and stop without pushing, and the harness still reports it
completed. So link N+1 launches only after the root has confirmed link N's branch is on the remote
and its PR exists.

## Why a serial stack shares one worktree

Every worker had a worktree of its own, seeded by the harness. On a serial stack that bought
nothing: workers run one at a time, and link N+1 starts only after link N is verified. It cost a
copy of the project's dependencies per bead, kept until the stack merged. One follow-up epic, a
serial stack of 45 unmerged pull requests over nine rounds, held 13 GB of worker worktrees; a
worktree with dependencies installed was 1.6 GB, 1.3 GB of it `node_modules` (#234). Now the root
makes one worktree for the stack and each worker builds in it in turn. The waves of an epic branch
run at once and keep a worktree each, and a single bead keeps the harness's own.

Claude Code has no way to start a subagent in a worktree that already exists, which is why the
worker is launched without isolation and told to open every command with `cd`. Three things were
tried on 2026-11-10 and are not worth trying again until the harness changes: a `cd` does not carry
from one of a subagent's shell commands to the next; `EnterWorktree` with a `path` is refused from
a subagent started in the primary checkout, "switching is only available to sessions whose working
directory is inside a worktree"; and from a subagent started with isolation it is refused because
that agent's writes are limited to its own worktree. A subagent started in the primary checkout
does read, write, edit, and commit in the stack's worktree by path. What the prompt cannot enforce
the root checks: the primary checkout's branch and status are read after every worker.

The root puts the worktree on each link's branch and installs the dependencies, as it already did
for a worker in another harness, so the worker's first step is a check and not a setup. The diff
between what is checked out and the next base says when a lockfile moved, which is the one time the
installed copy is stale between links.

## Why the go gate is the only question

After go, nothing asks. Under ADR-013 through ADR-013.6 a failure was the one mid-run stop, and a
delivery still needed a person at review's and test's "Fix them all?", at every bead offer, and at
the hand-off that told them to run plan; a large epic took nine to eleven rounds that way, each
with a person at the keyboard. A person then ran one with a prompt that said nobody was present,
to consult and then record a question and continue, and to run review, test, and triage without
confirmation, and it ran two rounds unattended. ADR-013.7 writes that into the skill: the shared
decisions reference says what a run decides, what it consults on, and what becomes a human bead,
and the one gate is where a person says whether they are staying for one round or leaving. The
rule sits near the top of `SKILL.md` and is repeated at each place a run would otherwise stop,
because the tail of a skill drops after compaction and a continuous delivery compacts. Background
workers cannot answer permission prompts, which is why the gate states the permissions condition
and offers single-task mode when it fails.

## Why a round ends at test and the loop lives here

Review and test used to run implement at their close-out, so a round ran as implement, review,
implement, test, implement, and test never saw a round's work whole. Now a round is implement,
review, test, then the boundary, and implement runs the other two: one place to read when a
delivery behaves badly, and review and test are plain verbs that file and report. The boundary is
where everything under the epic is triaged at once, which is also where a cleanup that never
belonged to the epic leaves it, and where the batch is picked, P1s and P2s plus what is judged worth
the round, so that findings stop begetting findings.

## Why a stop needs a reason, and why there is a ceiling

The first draft of the rounds reference was a checklist, and a checklist is what a model applies
mechanically: a round that closed nothing because Revise mode turned revision beads into rows
would have stopped the delivery. The reference opens with its purpose, keeps three mechanical
exits for what the run can do nothing about, and lists everything else as a signal weighed with the
default to continue, with a consult before a stop on signals. The ceiling, ten per delivery, exists
for the case where the signals are wrong; the batch rule is expected to end a delivery around round
three, so reaching the ceiling is itself the finding.

## Why the waves come before the strategy

The serial stack was the default from ADR-013.6 and the epic branch was the option a person asked
for. A continuous run has nobody to ask, and the graph already answers: every wave one bead wide is
a chain and stacks, anything wider lands on an epic branch with one merge at the end, which is
where the person comes back in. The gate shows the result as the execution plan rather than
offering a choice.

## Why the harness is read from the base

Preflight reads `test.runners` in the primary checkout, which stays on `main`. When an epic carries
its own harness task (#303), that checkout says `unequipped` until the task's pull request merges,
and every later task would stop on a harness its own base already holds. So a bead with a case is
held against the branch it is cut from. Preflight's value did not change: it still answers for the
checkout it runs in. The check fetches first, because the root merges a wave's pull requests on
GitHub and the local copy of the epic branch would still show no runner at the next wave. It looks
for the harness task in the whole graph and not only among the bead's blockers, so that a fix beside
an epic that is setting the harness up does not send the person to set up a second one.

An epic with no harness task keeps the old stop, which names `/codefall-equip test`. Adding the task
from here was seen and not taken: it changes settings, the person approved no such row, and this verb
never re-cuts the graph. The stop is said at the gate, while the person is there, and the tasks that
need no case are built.

A Codex worker cannot build a harness task that installs Playwright, because its sandbox has the
network off. `run-worker.sh` refuses nothing else the task needs: it writes settings, a
configuration, and a lockfile inside the worktree, and it needs no `git push`, `gh`, or `bd`.

## Why closed means done, not merged

That is beads' own semantics — "closing a beads issue means 'work is done' but the code may still
be on a feature branch" — and it is what lets a stacked dependent start the moment its parent's
branch is pushed. The merge is tracked separately by the gates. The epic is different: it closes
when the graph is empty and the code is on `main`, and the graph is not empty while a child review
or test filed is open. Done for the delivery is read from the graph, never declared (ADR-013).

## Why discovered work is a child of the epic, and why not all of it

A finding that lived beside the graph, in a findings file, or in a tracker issue alone was invisible
to the next verb's start, and the person running the chain had to remember it. As a child of the
epic it holds the epic open, shows on the chart, and is claimed by a later round like any task.
It is created `deferred` so the round still running does not pick it up: `bd ready` skips
`deferred`, and the round boundary is where it opens. ADR-013.5 asked whose a bug is before filing
it and left every non-bug the epic's by rule; one epic reached eighteen P4 cleanups as deferred
children, and a deferred child had no reader but the next round. Now every item answers the
question, and triage has six dispositions, this round, a duplicate, and not an issue beside the
three places a bead can go. `plan-amended` beads are parented too, for a complete `bd children`,
and excluded from the counts because they are records, not work.

## Why the epic's round is the one metadata implement writes

The round has to live somewhere every verb can read and the chart can print, and only one verb may
bump it or a review that files both a code child and a revision bead produces two bumps. Implement
owns the moment a round starts — the go gate of a re-entry run — so it writes `round` there and
nowhere else; plan's Revise mode adds children and bumps nothing.

## Why the mirror is coarse

Requirement sub-issues close with the parent, never individually, because beads carry plan refs,
not requirement IDs, and a mirror that guesses is worse than one that is coarse.
