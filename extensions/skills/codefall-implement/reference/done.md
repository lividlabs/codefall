# Verification and done

When a bead is done, where the commands that check it come from, and what they check. Read at
step 3, before the approach is formed, and again at step 6. `codefall-fix` reads it for its one bead.

A bead is done when three things are true: **its acceptance criteria hold, the project's checks are
green, and its PR is open.** Done is not merged.

**Where the commands come from.** Implement hardcodes no build, lint, or test invocation:

1. `.codefall/skills/codefall-implement/CUSTOMIZE.md` — verb-specific tuning, such as a fast subset per bead
   with the full suite reserved for pre-PR;
2. the project's `AGENTS.md` — scaffolded projects carry the command list in their verification
   section;
3. inference from the repo (`package.json` scripts, `Makefile`, `go.mod`) — stated at the go gate,
   with an offer to record the inferred commands in `AGENTS.md`.

The resolved list is passed into worker prompts. Workers re-derive nothing.

**The checks:**

- The project's own verification commands, run until clean.
- The harness's built-in passes on the bead's own diff, where the harness provides them:
  `simplify` always; `code-review` and `security-review` when available. These are checks inside
  implement, not review — implement renders no verdict on its own work.
- The bead's acceptance criteria, checked one by one. What passed goes into the close reason. A
  bead with no acceptance field falls back to the plan's Hard Constraints plus the spec's
  criteria, and the close reason still records what was verified.

**Tests are part of done, not a follow-up.** So are the local scripts: a bead whose criteria name
the `start` and `update` change, or whose diff adds infrastructure, a dependency, a migration, or
generated code, changes the declared scripts in the same PR, following the local track of
`codefall-equip` as that skill's followers reference says. The bead is the confirmation; the PR
body names the change.

**A test case the criteria name is written before the code**, from those criteria and from nothing
else — never the sibling spec, the application's code, or a pull request's own text. Its format is
`../../codefall-test/reference/case-file.md` and it lands at `<root>/test-cases/<area>/<slug>.md`
under the testing root; the spec follows it where the modality calls for one. The case counts
toward done. **Running it does not** — that is `codefall-test`'s. What is checked here is that
`../../../../.codefall/shared/check-cases.sh` passes and that the runner's run-one command in
`<root>/AGENTS.md` collects the spec.

## A test case needs a harness

A bead whose criteria name a test case starts once the branch it is cut from declares a runner.
Preflight's `test=` line reads the primary checkout, which stays `unequipped` until the harness is on
the default branch, so on `unequipped` read `test.runners` on the base itself. Fetch each time you
look: the root's merges into an epic branch happen on GitHub and do not move the local ref.

```bash
git fetch origin && git show origin/<BASE_REF>:.codefall/project.json
bd list --all --title-contains "Set up the test harness" --limit 0
```

The second command finds the harness task `codefall-plan` made, by its fixed title, anywhere in the
graph and not only among the bead's blockers. The first row that fits decides:

| What is there | What happens |
| --- | --- |
| The base names a runner | The bead starts |
| The harness task is in the run's scope and open | It is built first, as any bead is, and the beads that wait on it start from a base that carries it |
| The harness task is open and outside the scope | The bead is not started; name `/codefall-implement` on the harness task, or who holds it when it is claimed |
| The harness task is closed, and its pull request, or the aggregate one of the epic branch it was merged into, is still open | The bead is not started; name that open pull request, for the person to merge |
| The harness task is closed and merged into an epic branch that has no aggregate pull request yet | The bead is not started; name `/codefall-implement` on that epic |
| No harness task, or none whose work is still on its way | The bead is not started; name `/codefall-equip test`, and for a plan's bead say that `/codefall-plan PLAN-NNN` can add the task instead. Say it at the gate on an epic, and build the rest |

A run never adds the task itself: it changes the project's settings, and only a person's approval,
of the plan or of `/codefall-equip`, covers that.

**The harness task** is built as `codefall-equip`'s followers reference says for
`codefall-implement`, and is done when the checks its criteria name pass on its branch. Its diff
holds the setup its criteria name and no feature's work.
