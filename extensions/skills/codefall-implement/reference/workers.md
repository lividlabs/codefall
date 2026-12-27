# Workers

One background agent per bead. A single bead and each worker of an epic branch's wave get a
worktree of their own. A serial stack has one worktree, which its workers use in turn. Read at
step 5 for the `work` and `consult` lists the gate names, and at step 6, before rendering the first
prompt.

## Contents

- Launching
- Who builds each bead
- Workers in another harness
- Chains
- The stack's worktree
- Results
- Failure handling
- Consulting
- Worktrees survive the run

## Launching

`Agent` with `isolation: 'worktree'`, `model` set to the bead's Model cell in the gate's table, and
`effort` set to its Effort cell, prompted from `../worker-prompt.md`, rendered by substituting
`{{BEAD_ID}}`, `{{TITLE}}`, `{{BODY}}`, `{{ACCEPTANCE}}`, `{{PLAN_REF}}`, `{{BRANCH}}`,
`{{BASE_REF}}`, `{{PR_TARGET}}`, `{{VERIFY_COMMANDS}}`, `{{RELATES_LINE}}`, `{{REPO}}`,
`{{TESTING_ROOT}}`, `{{CASE_FILE_FORMAT}}`, `{{EQUIP_REFERENCE}}`, `{{RUNNER}}`, which is
`subagent` here, and `{{WORKTREE}}`, which is `own` here. A link of a serial stack is launched
without `isolation`, into the worktree the root made, per [The stack's worktree](#the-stacks-worktree). A bead the gate
gave to another harness is launched per [Workers in another harness](#workers-in-another-harness)
instead.

**The three testing placeholders are resolved by the root, not the worker.**

| Placeholder | What the root renders |
| --- | --- |
| `{{TESTING_ROOT}}` | `test.dir` from `.codefall/project.json`, as the worker sees it from the repository root — `testing` |
| `{{CASE_FILE_FORMAT}}` | the absolute path of `codefall-test`'s `reference/case-file.md` in the skills directory this run was invoked from — `<repo>/.claude/skills/codefall-test/reference/case-file.md`, or `.agents/skills/…` under a harness that mirrors the tree |
| `{{EQUIP_REFERENCE}}` | the absolute path of `codefall-equip`'s `reference` directory in the same skills directory — `<repo>/.claude/skills/codefall-equip/reference` |

A worker reads both by absolute path because it cannot resolve a skill-relative one: it runs in the
project, not in the skills directory. Render all three on every prompt; a bead whose criteria name
no case, and that is not the harness task, never reads them.

- **Single-bead scope also gets a worktree.** The primary checkout stays free for the user.
- **The worker is strategy-blind.** Stacked versus epic is fully encoded in `BASE_REF` and
  `PR_TARGET`. Branch names are root-supplied and deterministic — `feat/<bead>-<slug>` — so a
  stacked link's `BASE_REF` can name its predecessor's branch before that worker exists. A later
  round's `BASE_REF` is the stack's open top or the epic branch, per *Later rounds* in the landing
  reference beside this file.
- **Worktree isolation seeds from the repo's default HEAD**, not from `BASE_REF`. An isolated
  worker's first act is its own `git fetch` followed by
  `git checkout -b {{BRANCH}} origin/{{BASE_REF}}` — off the remote-tracking ref, because git's
  one-branch-one-worktree rule makes a plain checkout fail when another worktree holds that branch.
- **Workers never run `bd`.** Everything a worker needs from the tracker travels in its prompt, and
  every tracker write is the root's.

## Who builds each bead

Every bead is built by a model at an effort, and choosing them is the root's decision, made for
each bead at the gate before anything is claimed. It sets what the delivery costs and how well
each task is built. It is made from the bead, not from its title: read the body, the acceptance
criteria, and the plan section it cites, and look at the code it touches.

Weigh what the bead shows. How much of the change the body and the plan have already decided,
and how much the worker will have to decide. How large the change is, and how many files and
callers it reaches. Whether the code it touches is well understood and follows a pattern the
repository already has. How precise the acceptance criteria are, and whether the project's
checks would catch a mistake. Which other beads build on this one. Anything else the bead or the
code makes visible. From that, propose the cheapest model and effort you would trust with it,
and state the reason in a phrase.

**The `work` list decides the harness, never the model.** The list, resolved as *Resolving the
list* in `../../../../.codefall/shared/running-agents.md` resolves a `consult` list, says which
harnesses may build a bead and the order to try them; with nothing configured it is `current`, a
subagent of this session. `current` is a harness, not a model. Every harness offers several
models, and a subagent of this session runs on whichever one the launch names in the subagent
tool's `model` parameter: `sonnet`, `opus`, or `fable` in Claude Code. muse and agy have no write
mode and are passed over, as is a harness not on PATH.

The gate shows the decision as one table, one row per bead, with these columns and no others:

| Column | Holds |
| --- | --- |
| Wave | The wave the execution plan put the bead in |
| Bead | The bead's ID |
| Task | The bead's title as `bd` holds it, not a description of the work |
| Depends on | The IDs of the beads that block it, or `—` |
| Model | The model, named as its harness names it, with the harness in front when it is not this one: `sonnet`, `opencode:digitalocean/glm-5.3`, without the `#variant` suffix |
| Effort | `low`, `medium`, `high`, `xhigh`, or `max` |
| Why this tier | The reason this bead gets this model at this effort, in a phrase |

The person changes any cell at the gate, and the gate's one approval covers the run.

The launch applies the row the way the harness takes it: `model` and `effort` on this harness's
subagent tool for a subagent of this session; the Effort cell appended to the model as its
`#variant` suffix for OpenCode, `opencode:digitalocean/glm-5.3#max`; and for Codex and Claude
Code through `run-worker.sh`, the model after the colon and a `harnessConfig` variant whose
`args` carry the effort, `-c model_reasoning_effort=high` or `--effort high`, named in the list
as `codex-high` or `claude-high`. A harness with no way to take an effort runs at its default,
and the Effort cell says so. Nobody is asked to set the session's effort; the root's own is the
person's to set before the run, and the gate states it.

## Workers in another harness

A bead may be built by an agent on another harness and model: a cheaper model for a mechanical
bead, a stronger one for a hard one. The worker runs through
`../../../../.codefall/shared/run-worker.sh`, which starts the harness in its build mode with
scoped permissions inside a worktree the root made, with `git push`, `gh`, and `bd` refused on its
PATH. Everything else a subagent worker does itself, the root does for this one, before and after.
The worker still never runs `bd`, never pushes, and never opens a pull request.

The worktree is where the work is meant to land, not a wall. A Codex worker can write the worktree
and the repository's common git directory, which holds its config and hooks. A Claude Code or
OpenCode worker's shell can write anywhere the user can. The script checks the git config and the
hooks directories outside the worktree, which the diff never shows; nothing checks the rest.

### Before the run

1. **The worktree.** `git fetch origin`, then
   `git worktree add -b <BRANCH> <path> origin/<BASE_REF>`, at the path this harness uses for its
   own worktrees (`.claude/worktrees/<bead>` under Claude Code). On a serial stack the worktree is
   the stack's, put on `<BRANCH>` with its dependencies current per
   [The stack's worktree](#the-stacks-worktree), which covers this step and the next.
2. **The dependencies.** Install them in the worktree with the command the project's `AGENTS.md`
   gives, or its declared `update` script. A worker may have no network, so it cannot fetch them.
   **A harness task that sets Playwright up does not go to Codex**, whose sandbox has the network
   off: it could neither add the dependency nor fetch the browsers its proof needs. A Claude Code
   or OpenCode worker can do both.
3. **The prompt.** Render `../worker-prompt.md` with `{{RUNNER}}` as `run-worker.sh`,
   `{{WORKTREE}}` as the worktree's absolute path, and `{{CASE_FILE_FORMAT}}` and
   `{{EQUIP_REFERENCE}}` as the copies inside the worktree, since a worker may not read outside it.
   Write the prompt and the out-file outside the worktree, so the worker cannot commit them.
4. **The run.** From the primary checkout, in the background, since a run can take most of an hour:

   ```
   ../../../../.codefall/shared/run-worker.sh <harness>[:<model>] <worktree> <prompt-file> <out-file>
   ```

   The transcript lands in `<out-file>.transcript`. Waves of an epic branch run several at once, one
   worktree each.

| Exit | Meaning | Do |
| --- | --- | --- |
| `0` | The worker finished | Read its result: the last JSON object in the out-file, after any narration |
| `70` | The agent is on `current` | Launch a subagent worker per *Launching* |
| `69`, `64` | Not runnable here | Take the next agent in the `work` list, else a subagent; say so |
| `73`, `75`, `76` | Ran and failed | A failure result, handled per *Failure handling* |
| `77` | Ran and changed the git config or a hooks directory | Step 1 below first, then a failure result |

### After the run

Step 1 follows every run. After a `success` result all of them follow, since that is where the
root's work starts, not where it ends:

1. **Read the git-directory report.** On exit `77` the script's stderr and the transcript list each
   file it found added, removed, or changed in the repository's git config, its own worktree's
   config, the common `hooks` directory, and the `core.hooksPath` directory when that is outside
   the worktree. Before any further git command in the primary checkout, which would run a planted
   hook, read each one and restore it: `git config --unset` the planted key, delete or restore the
   hook, `chmod -x` a sample made executable. Say in the report what was found and restored. The
   bead is then a failure result, whatever the worker's own result said.
2. **Review the diff** — `git -C <worktree> diff origin/<BASE_REF>...HEAD` — against the bead's
   acceptance criteria, one by one, and against its scope.
3. **Re-run the project's checks** in the worktree: the `VERIFY_COMMANDS` the prompt carried, and
   `.codefall/shared/check-cases.sh` when a case file was written.
4. **Break what each new test covers.** For every test the worker added, change the code it covers
   so the behavior is wrong — invert the condition, drop the line — run that test, confirm it
   fails, and restore the code. A test that still passes covers nothing; fix it, or treat the bead
   as failed.
5. **Confirm the model.** OpenCode: the script prints a `run-worker: opencode session` line, to
   stderr and the transcript, with the model and variant OpenCode recorded in `session_v2.model`.
   When the line is missing, read it by hand, with the worktree's physical path:

   ```
   sqlite3 -readonly ~/.local/share/opencode/opencode.db \
     "select model from session_v2 where directory = '<worktree>' order by time_created desc limit 1"
   ```

   A variant OpenCode does not know fails the run with "reasoning_effort must be one of […]"
   rather than falling back. Claude Code: the `system` `init` event at the top of the transcript
   carries `model`. Codex: the transcript's header names it.
6. **Push and open the pull request.** `git -C <worktree> push -u origin <BRANCH>`, with the branch
   named: the guard hook denies a push with no refspec while the primary checkout is on the default
   branch. Then `gh pr create --base <PR_TARGET> --head <BRANCH>` with the `body` the worker's
   result carries and the `RELATES_LINE`. From here the bead is verified, commented, and closed like any other, with
   `built with <harness>:<model>#<effort>` in the comment and the `agent` and `effort` metadata per
   *Claim, work, close* in `beads.md`.

A criterion that does not hold, a change outside the bead, or a test that covers nothing is the
root's to fix in the worktree when the fix is small, and otherwise a failure result for the retry
per *Failure handling*; the worker is not resumed.

## Chains

**A serial stack is strictly sequential; parallelism is the epic branch's waves.** Link N+1
launches only after the root has verified two facts about link N: the branch is on the remote, and
the PR exists. The root checks, never trusts. A link built in another harness meets both only once
the root has pushed it and opened its pull request.

## The stack's worktree

A serial stack is built in one worktree. Its workers run one at a time, each on a branch cut from
the branch before, so a worktree per worker would add a copy of the project's installed
dependencies for every bead and keep it until the stack merged. The root makes the worktree, puts
it on each link's branch, and hands it to the worker.

1. **Make it once**, before the first launch. `git fetch origin`, then
   `git worktree add --detach <path> origin/<BASE_REF>` with the first link's base, at the path this
   harness uses for its own worktrees, named for the epic (`.claude/worktrees/<epic>` under Claude
   Code). Install the dependencies in it with the project's declared `update` script, or the command
   its `AGENTS.md` gives. A later round and a resumed run use the worktree `git worktree list`
   shows at that path, and make it again when it is gone.
2. **Check it before each link.** `git -C <path> status --porcelain` prints nothing when the last
   worker committed everything. Ignored build output and caches do not show, and stay. Anything it
   prints is work that worker left: commit and push what belongs to its bead, set the rest aside
   with `git -C <path> stash push -u -m <bead>`, and name the stash in the report.
3. **Put it on the link's branch.** `git fetch origin`, then
   `git -C <path> diff --name-only HEAD origin/<BASE_REF>`, then
   `git -C <path> checkout -b <BRANCH> origin/<BASE_REF>`. The base is usually the branch the last
   worker left checked out, and the diff lists nothing. A lockfile or a dependency manifest in the
   list means the installed copy is behind the base: install again after the checkout. A worker
   whose own bead changes the dependencies installs them itself.
4. **Launch the worker without `isolation`**, with `{{WORKTREE}}` rendered as the worktree's
   absolute path. A subagent starts in the primary checkout, and its shell returns there after
   every command, so the prompt has it open every command with `cd <path> &&` and name every file
   by its absolute path. A worker in another harness is started inside the worktree by
   `run-worker.sh`.
5. **Read the primary checkout after the worker**, beside the two facts under *Chains*:
   `git branch --show-current` and `git status --porcelain` there answer as they did before the
   launch. A difference is a command the worker ran without its `cd`: move the work to the
   worktree or undo it before the next link, and say so in the report.

A retry uses the same worktree: the failed worker's uncommitted work is stashed as in step 2 and
its branch renamed `<BRANCH>-failed`, so the fresh worker starts from the base on a branch of the
same name. A layer the root fixes at integration is fixed here too, on the branch that owns the
change.

## Results

The worker's final message is exactly one JSON object:

```json
{"bead": "booking-PLAN-007-T2", "status": "success", "pr": 102,
 "branch": "feat/booking-PLAN-007-T2-wire-context",
 "discovered": [{"kind": "code", "title": "Parser drops trailing comma", "context": "…",
                 "from": "booking-PLAN-007-T2", "bug": true, "caused": false},
                {"kind": "plan", "title": "§ Architecture names a StageStore the code replaced",
                 "context": "…", "from": "booking-PLAN-007-T2", "blocks": "Tasks row T4"}],
 "amended": [{"document": "docs/plans/PLAN-007-stage-context.md", "section": "Architecture",
              "summary": "StageStore renamed to StageContext, matching the code"}]}
```

or `{"bead": "…", "status": "failure", "reason": "…"}`. A worker run through `run-worker.sh` sends
`"pr": null` and a `body`, the pull request body it would have written, since the root opens the
pull request. The `discovered` list is how tangent work
reaches the root, which files it — the worker's diff stays scoped to its bead. `kind` is `code` or
`plan` and picks the form under *Discovered work* in `beads.md`. A `code` item that is a bug says
so with `"bug": true` and whether the worker's own change caused it with `"caused"`. The root
triages every `code` item, a bug or not, per `../../../../.codefall/shared/triage.md` before
filing: whose it is, which of the six dispositions it gets, how bad it is, which area. The
`amended` list names each upstream document the worker amended in its branch; the root
reads it at the wave boundary per *Amendments* in `beads.md`, and records each entry as a closed
`plan-amended` bead there.

**A `plan` item is checked before it is filed.** Its `blocks` names the one thing that stopped
the worker amending: a Tasks row, a criterion a bead cites, or a frozen document. The root reads
that against the plan, and a `blocks` that holds is filed as a `plan-revision` bead. A `blocks`
that names none of the three, or names a row or criterion the fix would not in fact change, on a
document whose Status is `Draft` or `Ready`, is text the worker could have amended: the root
resumes the worker with a message naming the item and the test it failed, and the worker amends,
pushes, and reports again, the document now in its `amended` list. No bead is filed for an item
sent back. The close-out report names every item sent back beside the beads that were filed. A
worker that cannot be resumed — it failed, or the harness has released it — leaves the item filed
as a `plan-revision` bead whose body says the fix is text this run could not land.

## Failure handling

A worker returning `{"status": "failure"}` gets **one consult, then one automatic retry**. The root
consults per *Consulting* below on the failure reason and the bead, and launches a fresh worker at
higher effort or a stronger model with the failure reason and the consult's answer folded into its
prompt. A second failure gets one more consult, and then the bead is **skipped**: the root unclaims
it, appends the failure and the consult's analysis to its notes, and goes on with the rest of the
wave and the run. A skipped bead holds back nothing but the beads that depend on it; the report
lists it, and the round boundary reads it as a signal, per the rounds reference beside this file.
When the consult's
analysis says the task is cut wrong, or the question is one the run cannot settle, a human bead is
filed per `../../../../.codefall/shared/decisions.md` beside the skip. The run stops only when
every bead left is skipped or blocked. Nothing retries more than once on its own, and nothing is
consulted twice on the same failure. A worker that is alive but stalled is resumed with a message,
not replaced.

## Consulting

The root consults; a worker never does. Every call to another agent is the root's, in the primary
checkout, as every `bd` write is. The procedure is *Consulting* in
`../../../../.codefall/shared/running-agents.md`; this is what implement puts into it.

**The question**, rendered into `../../../../.codefall/shared/consult-prompt.md`: `QUESTION` is why
the worker failed, in its own words from `reason`, and what the bead asked for; `FILES` are the
bead's Plan ref section and the files the worker's branch touched, or the plan's predicted files
when nothing was pushed; `CONTEXT` is the bead body and acceptance criteria; `OPTIONS` are the
courses the root can see — a different approach the plan allows, a missing precondition to name,
a task that is cut wrong and belongs back with `codefall-plan`; `PRIOR` is the failure of an
earlier agent in the order, or empty. `SCHEMA` is `../../../../.codefall/shared/consult.schema.json`.

**The order** is the entry's `consult` list, resolved and walked as `running-agents.md` says, with
`../../../../.codefall/shared/run-agent.sh`. With nothing configured it is one `current` agent,
and the root runs the consult as a subagent, at high effort or above: a fresh context reading the
same files, which is why the default run consults too. The go gate names the resolved order.

**What the answer does.** Before the retry: an answer that names a course the bead allows is folded
into the retry prompt beside the failure reason, as a suggestion the fresh worker weighs and not an
instruction — the worker still reads the plan and the code first. `cannotSettle`, or no agent
answering, means the retry runs on the failure reason alone, as before. At the second failure: the
answer, or the fact that none came, goes on the skipped bead's notes, so whoever reads it next sees
the analysis beside the failure. A consult never changes the graph, never edits a bead, and never
overrides a plan; an answer that says the task is cut wrong is filed as a `plan-revision` bead for
Revise mode at the next round boundary.

**The record.** The `bd comment` that records what ran on the bead names the agent consulted and
its answer in one line; the close-out report lists every consult, by bead, with who answered and
who was skipped or failed.

## Worktrees survive the run

Cleanup is an offer at close-out — never automatic, and never for a worktree whose PR is still open.
A stack's worktree is one offer for the whole stack, made once every pull request in the stack has
merged. `codefall-refresh` is the one exception: run from inside a worktree whose work has merged,
it removes that worktree and nothing else.
