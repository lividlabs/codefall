# codefall-scaffold — where it came from

Why `SKILL.md` looks the way it does. None of this is instruction — the skill is the instruction.
This exists so nobody re-adds something that was removed on purpose.

## A vision comes first

Guessing a default in the absence of information is this skill's worst failure mode, and it is why
step 1 will not run without offering the vision step. With a vision, most of the questions are
answered before the session starts, so there are fewer of them and the answers are better. The user
can still decline; the override is recorded in the decision log because it is a decision made
without enough information, which is exactly what `Open` is for.

Since 2026-12-27 (#300) that entry quotes the person's description. `scaffold` had used the sentence
to match a profile and dropped it, so `codefall-specify`, usually run in a new session, asked for it
again. The quotation sits in `Open` because the entry there already says what the surfaces were
taken from, and one entry now holds both the fact and the source. It is not in the Parking lot,
which holds detail `scaffold` heard and did not act on; it did act on the description. It is not in
`scaffold.json`, which is for tools that compare files. Writing it down gives `scaffold` no new
question and no new decision.

## The target is where `init` ran

Step 3 once asked where the project goes in every run, because the working directory alone does not
show that the person chose it. The question keeps `scaffold` from writing into the wrong place. A
person who ran `codefall project create` and opened a session in the new directory had already
chosen, and was asked again. Since 2026-12-27 (#305) a directory `init` set up is the target.
`scaffold` still names it, so a person in the wrong directory sees that before anything is written.

The sign is `.codefall/manifest.json`. `init` writes it last, once every step has succeeded, and
`init` and `upgrade` read the same file to tell whether a project is set up (ADR-010).
`.codefall/project.json` is weaker evidence: it holds the person's answers, and a run that failed
partway can leave it behind. A project set up before the manifest existed has none, so `scaffold`
asks there, as it does in any other directory.

## The depth default follows the target

Docs only was once the default in every directory. It was written for adopting the stance on a
project that exists, where the manifest and the linter are already the project's own. On a new
project it left the next step to nobody. No verb but `scaffold` reads a profile's depth notes, and
`scaffold` has no path for a second run that adds the project files. `codefall-upgrade` does not
touch source, build config, or lint rules, and `codefall-equip` drafts `start` and `update` from
what the repository holds, which was nothing. So the first worker in `codefall-implement` wrote the
manifest and the lint configuration from the ADRs alone. Every profile's boundary-enforcement ADR
also says enforcement is wired at the scaffold, on day one, and docs only cannot meet that.

Since 2026-12-27 (#302) a target with no project in it defaults to project files. The project's
owner kept application code out of the default, so the skeleton stays a request.

The test is whether a project is there, and not whether any file is. `create` commits a `README.md`
and a `.gitignore`, `init` writes several more, and `codefall-envision` adds a vision, so a test
for any other file would find one in every new project. Step 3 uses the one test twice: for the
default, and for telling the person what is there before anything is written.

## The test harness comes with the project files

Scaffold set up the local scripts and left the harness to `codefall-equip`, so a new project's first
epic stopped at the first task with a test case (#303). Since 2026-12-27 both code tiers set the
harness up as well. The rule that a harness has a pull request of its own protects the reviewer of a
feature, and the scaffold pull request holds no feature. It costs no question: the surface decides
the runner, and the person already chose the depth. The proof runs on a project with no application
and no cases, so nothing has to be written to show the harness works. A Go surface that serves HTTP
matches two rows of equip's table, and takes `go test`, because Playwright would bring a
`package.json` into a Go project.

## One layout for every project

Step 1 once judged a project's shape, one cohesive domain or several separable
capabilities, and sent the cohesive ones, and the ones whose boundaries nobody knew, to
ports-and-adapters. It was removed for three reasons. Nobody can tell that a second capability will
never be added, and moving from one layout to the other moves every file. No document said what
ports-and-adapters looks like on disk, so each agent invented it. And every profile's sample lint
config is written for package-by-component: on the invented layout, ADR-TS-03's config reported
correct imports and passed `react` imported from `domain/`. A project with one capability is one
component. A project with none named yet starts with no component folder. Names are colour: they
seed folder names when offered and change nothing else.

## A surface is where domain logic lives

A language that only implements gateways is not a surface; it is the outer ring of a surface that
already has a profile. A Tauri `src-tauri/` of stock boilerplate plus thin commands wrapping OS APIs
is the `infrastructure/` ring of the TypeScript surface, per ADR-BASE-01, and the app is plain
`typescript-react`. Rust being present does not make it a Rust surface, any more than a Postgres
driver makes SQL one. The same reasoning covers an Electron main process, a React Native native
module, and a thin native wrapper around a web view. Two processes are not two domains, and one
process is never two.

## Planned profiles are exits, not options

An option annotated "this is unsupported, I would have to stop" is not a choice — it is a trap with
extra steps. Offering a planned profile and then refusing spends the user's choice on nothing. The
"None of these" option is the deliberate exit: the user picks it knowing what it means, rather than
discovering it after choosing something that looked available. And an improvised profile is worse
than none, because it produces ADRs marked Accepted that nobody actually decided.

Stopping at that exit turned away people who would have used the stance on a stack codefall has no
profile for. Since ADR-017 the exit leads to the project's own stack: the person describes the
architecture and practices for their stack, a search of the stack's own documentation is offered,
and the decisions become project ADRs, `ADR-001` upward, that say they are the project's and not
codefall's. Those ADRs are decided by a person, so the objection above does not reach them. What is
still never done is writing a stack's decisions from what the model knows about the language. The
same exit searches codefall's tracker for an existing request, and offers a reaction and a comment
on one it finds, so demand for a profile is counted on one issue instead of spread over duplicates.

## Recommend only what an ADR supports

A "(Recommended)" label with no ADR behind it invents an opinion this project does not hold, and the
user cannot tell the difference between a considered default and one made up on the spot. Codefall
has no opinion on repo layout because no ADR covers it.

## `amended` is the field that earns the provenance file

Only the scaffold step can record it accurately, because the scaffold step is doing the amending.
Reconstructing it later would mean diffing against the exact template version that emitted the
file, which means keeping every historical version reachable. `sha256` covers the other case, an
ADR hand-edited months after scaffolding. Together they separate *untouched*, *amended during the
interview*, and *edited since*, and only the first is ever safe for a later tool to update
automatically. A plausible-looking wrong hash is worse than none: it marks an untouched file as
edited, or an edited one as pristine.

## Boundary enforcement is per-profile

How much tooling the five boundary rules take depends on the language's visibility model.
TypeScript needs a linter because it has no `package-private`. Kotlin `internal`, Rust
`pub(crate)`, and Go's `internal/` packages do part of the job in the compiler — part, not all: Go
rejects import cycles but not outward ones, so the facade rules come free and the layer rule still
needs a linter. That is why the boundary-enforcement ADR lives in the profile, and why a language
with real visibility is not assumed to need nothing.

## The doc workflow this seeds

Discuss → decision-log → ADR → scoped `AGENTS.md` → code. The decision-log holds detail while a
decision is moving; the ADR holds the settled decision and its why; `AGENTS.md` holds the terse
operative rules and links back. `codefall-plan` picks up from there.
