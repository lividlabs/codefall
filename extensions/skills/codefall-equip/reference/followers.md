# When another verb follows this skill

`codefall-scaffold` and `codefall-implement` read `codefall-equip`'s local track and testing track
as procedures; nothing invokes this skill through the harness. What each does and skips is below.
Neither follows the agents track or the landing track.

**A test harness never goes into a feature task's pull request.** It lands in scaffold's, which is
all setup, or in the pull request of the harness task `codefall-plan` put in the graph.

## No `local` block yet

The testing track's step 6 revises the declared `update`, and Playwright needs it: `update` is what
installs its browsers. When `.codefall/project.json` declares no `local` block, follow the local
track first, in the same pull request, and ask nothing:

1. Run step 2's searches. Declare a command they find as it is when it keeps the contract.
2. Draft the one that is missing or does not keep the contract, per step 3, and reuse the steps of
   the existing script that do keep it. Leave the existing script in place.
3. Declare the block, then go on with the testing track.
4. Prove `update` by running it twice. Run `start` first only when `update` needs what it brings up.

`go test` installs nothing, so a harness that is `go test` alone needs no `update`, and a missing
`local` block is no reason to write one.

## `codefall-scaffold`

At either code tier, project files or a runnable skeleton, scaffold follows both tracks in its own
pull request. The depth the person took is the confirmation, so it asks nothing and shows no
draft. At docs-only depth it writes nothing and names `codefall-equip` in its report as owed work.

**When the target already held a project**, run step 2 of each track first.

- **Scripts.** A declared `local` block stays, and `update` gains the runner's step. With no block,
  follow [No `local` block yet](#no-local-block-yet), whichever runner the surface takes.
- **A runner.** Leave one the search finds as it is, and name `/codefall-equip test` in the report
  as what declares it. Where the search finds none, go on as on a new project.

**The local track.** On a new project nothing exists to search for; skip step 2. Draft from what
scaffold emitted — its manifest, its compose file if any, its migration tool — declare, and prove
the scripts as part of scaffold's own verification.

**The testing track**, once the local scripts are drafted. Follow steps 1 and 4 to 7 of the testing
reference beside this file. Skip steps 2 and 3 on a new project, step 4's branch, and step 8: the
branch and the report are scaffold's.

- **The runner is the one that reference's surface table gives.** A Go surface takes `go test` and
  nothing else, one that serves HTTP included, so a Go project gains no Node dependency.
- **The base URL is a guess until something serves.** Keep the example's, with a comment in the
  configuration saying that the first task to make the surface serve sets it to the address `start`
  brings up, and list it in the report.
- **A surface with no runner in this version gets none**: React Native, Tauri, Flutter, and any
  surface the table does not list. The report says so, and for the three named that agentic cases
  still run where `codefall-test` has a driver.
- **A surface in a language codefall has no profile for gets a runner only when the person named
  it as a tool.** Scaffold installs nothing they did not name for such a surface, and Playwright
  would bring Node into a project that has none. Where they named none, write no harness for that
  surface, say so in the report, and name `/codefall-equip test` as what adds one.
- **No testing root declared** means there is nothing to point a runner at. Write no harness, and
  name `/codefall-equip test` as owed once the root is declared: by `codefall project init` when
  there is no `.codefall/project.json`, by `codefall project upgrade` when the file has no `test`
  block.
- **Step 7's proof runs in scaffold's verification**, after the install.

The report lists the harness among what was set up: the runner, its configuration, and what
`update` gained.

## `codefall-implement`

**On a task that introduces infrastructure, a dependency, a migration, or generated code**, follow
the local track. The bead's acceptance criteria name the script change; the bead is the
confirmation. Read the declared scripts, revise them per step 3 of the local track for what the task
introduced, keep the contract, and change the declaration only when an entry point moved. The
change lands in the task's own pull request and is named in its body.

**On the harness task**, the bead titled `Set up the test harness`, follow steps 1, 2, and 4 to 7 of
the testing reference.

- **The bead answers step 3 and every confirmation.** Its criteria name the runner for each surface
  and whether it is set up or declared from what exists, and the person approved them with the
  plan. Ask nothing. When they include the local scripts, follow
  [No `local` block yet](#no-local-block-yet).
- **Step 2 checks the bead against the code.** A runner already there that the bead does not name
  is a failure result that says what was found.
- **The branch and the pull request are the task's own.** They carry what *What the user owes* in
  that reference lists, the local scripts when the criteria name them, and nothing else.

**On any other task**, never set a harness up. What happens to a bead that needs one is in
implement's own reference, *A test case needs a harness*.
