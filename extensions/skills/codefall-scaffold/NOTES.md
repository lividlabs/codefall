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

Since 2026-12-27 (#304, ADR-017.2) the exit is narrower, and what it leads to is a project. It is
reached only when no profile has the surface's language. What did not change: a planned profile is
still never an option, "None of these" is still the way out of the list, and the person still
decides every concern for a language codefall has no rules for. What changed is the end of that
path. It gave docs only, whatever depth the other surfaces took, so the person who answered the
most questions left with no manifest and no linter. It now takes the same depth default as any
surface, installs the tools the person named and no other, and is checked as a supported stack
is. A concern answered "Not decided" and a boundary rule the chosen tool cannot enforce are
reported as owed, which is what the old "codefall checks none of it" left unsaid.

## A language's rules serve any library, and a library of the project's own

A profile was matched as one thing, a language together with a library, so "a TypeScript plugin
for NodeBB" had two bad readings. One took it for `typescript-react` and gave it React's state ADR
and topology question. The other found no profile for "TypeScript on NodeBB" and sent it to the
own-stack interview, where a person who had picked a language codefall knows was asked to describe
dependency injection and boundary enforcement from nothing. The split was already in the profiles:
`typescript-react` fits a Node backend and skips ADR-TS-02 for it, and `go` takes its HTTP and
database ADRs only where the surface does those things. Since 2026-12-27 (#304) the split is
named. The catalog lists each profile's language and the libraries it has notes for, each
`PROFILE.md` says which of its parts are which, and step 1 matches the language first.

A stack that had a profile keeps what it had, and the first draft of this change did not hold
that. It asked what a surface is "built on", called a router and a database driver things a
surface is never built on, and so sent a Go API with PostgreSQL to the language's rules alone,
without ADR-GO-04 and ADR-GO-05. It also listed "a framework" among what a surface is built on,
which Express calls itself. The test is now who starts the program, which a description answers
the same way every time. A program its own entry point starts is a service, a worker, or a
command-line tool: it takes its profile whole, and nothing is looked up for a library it calls. A
plugin is loaded by its host and a front end is rendered by its library, so that host or library
is what gets matched. A library is started by nothing. Only a library the person named is looked
up. A surface on two libraries keeps the notes of each one the catalog names, so a Remix app
stays a React front end with ADR-TS-02, and only Remix is looked up.

The rule that nothing is written from what the model knows did not change, and the new path is
built around it. A language's rules come from its profile. A library's facts come from its own
documentation, read in the run and linked, and they are limited to what a profile would have held:
whether the library loads the code, the files it requires, how it is tested, and what it
constrains. The run shows the person those findings and where the stance already puts each one,
and writes nothing until they confirm. That is a finding from sources, not a recommendation, so
"Recommend only what an ADR supports" still holds: where the documentation offers a choice, the
options are listed flat. When the documentation cannot be reached, the run asks the person and
does not fill the gap in. The first trial met exactly that: NodeBB's documentation site was
refused by the session's network, and its documentation repository was not.

The rule covers what it protects: a decision an ADR records, and a fact about a language or a
library. It does not cover a tool a profile owes and does not name. `typescript-react` owes a
formatter, a test runner, and most of the `tsconfig`, and names none, so a run has always picked
them, and the trial picked Prettier, Vitest, and the module settings. The profile now says so:
the run picks, reports which and why, and the person can change it. Naming a house default would
need an ADR, and that is the owner's to decide.

A library's required files do not bend the stance. A host that dictates an entry file is the same
shape as a Tauri shell that only wraps operating-system calls, which the section above already
covers: the file the host loads is the project's entry and holds no logic, a function the host
calls is delivery in `presentation/`, and what the code calls in the host is a gateway. ADR-BASE-01 places each of
those without an amendment. The one gap is a required file outside the tree the boundary linter
reads, which the linter cannot check, so such a file holds one re-export and the report names it.

A surface that is itself a library is not a service that reaches little: a TypeScript service and
a Go command-line tool take their profile whole, with no confirmation and no new record. Boundary
enforcement loses nothing, because the facades and the layers are there whatever the code
reaches.

Wiring took four drafts, and the project's owner settled it. The first two dropped the
dependency-injection ADR for a library that reaches no outside system, on the reasoning that
dependency injection binds outside systems. The owner rejected that: at root it keeps layers,
components, and classes less dependent on each other, and lets a test inject what it needs, and
both hold for a library that computes from its inputs alone. The third brought the container in
with the first class that needed an injected dependency, and handed it to whoever imported the
library. The fourth gave two rules, one for a library that is a project and one for a library
inside a project that has an app, as if the two were unrelated. The owner's objection was that
they are neighbours, and a fixed rule for "a library in a project does x" breaks the day the
project around it does y.

The rule that stands is one rule, stated for the project. How classes are written is the same
everywhere: a class receives its collaborators through its constructor, as interfaces, and
creates only plain values itself, because otherwise it cannot be isolated for a unit test. Wiring
is decided once for the whole project, and everything in the project follows it. A project with
an app wires with the container, as its profile's ADR says, and nothing an app gets changed. A
project with no app starts with factories written by hand, behind the facade, and may move to the
container when its wiring grows past what one function holds comfortably, kept behind the facade.
A library in a project with an app is not a case of its own: it does what its project does. A
library that is the whole project is a project with one member.

A plugin is a library. A draft of the definition counted it as an app, because a host starts it,
and the owner corrected that. A project has an app when it holds a program that starts by its own
entry point or a front end that a browser or a device renders. A project whose code a host loads
has none, so a plugin starts with factories written by hand, and the file its host loads calls
them. An app on a framework that owns the entry point, such as Next.js or Remix, is still an app.

The owner's reasons: a container in a library that other projects import becomes a dependency of
each of them, forces its wiring on them, and makes simple use harder. Keeping it behind the
facade removes the last two, in the owner's words "Wouldn't we just hide the container behind an
interface/factory?". A small project's wiring fits one function. The owner called starting from
factories "the pragmatic approach". No number says when the wiring has outgrown one function, on
purpose: a number would be applied as a gate.

Scaffold writes no `declined` entry, which the first drafts had it do for the dropped ADR, and
`declined` is `codefall-upgrade`'s alone again.

The profile ADRs, ADR-TS-01, ADR-GO-01, and ADR-DART-01, each stated one decision, the container,
as if it held for every project. So a project with no app held a decision record that disagreed
with its own `AGENTS.md`. Since 2026-12-28 (#319) each ADR opens its Decision with the rule
above, in the same four lines, and the sentence that put the container "across all TypeScript
packages", or gave "one injector per app", now says it holds in a project with an app. Nothing
else in them changed, because everything they say about an app is still true. The templates were
edited in place, as every template revision here is: a template is not a ratified ADR. A project
that already holds the old text keeps it, and `codefall-upgrade` offers the new text as a
superseding edition, `ADR-TS-01.2` in that project, when the project's copy is untouched.

The mechanics came from a trial in TypeScript, on a project that is one library. A factory that
constructs classes from inside a component cannot sit in `src/index.ts`: ADR-TS-03 gives that
file the `root` type, which imports a component's `index.ts` and nothing deeper. It passes in the
component's `infrastructure/`, where ADR-BASE-01 lists DI wiring. The library ran with one use
case, an interface, a hand-written factory, and no container. The project then started using
Inversify inside the same factory, and the facade, the package's entry, and both tests did not
change. A consumer script that calls the factory imported nothing of Inversify. What keeping it
behind the facade does not do is keep Inversify out of the library's own inner ring, where
`@inject` sits on the use case's constructor, or out of the importing project's dependencies. Go
and Dart are written from their ADRs and were not run.

Considered and not taken: a `typescript` profile beside `typescript-react`, with the React parts
moved out. A rename is a breaking change for `codefall-upgrade`'s lineage, and the split can be
stated where the profile is. Also not taken: looking up every library the code calls, such as a
router. Such a library decides no file scaffold writes, and `go` already leaves that choice to an
ADR of the project's own. And not taken: asking codefall's tracker for notes on a library, as the
unknown-language path asks for a profile. It would add an offer to a path whose point is that the
person confirms and does not explain.

The trial that shaped this ran the TypeScript profile on a library with no dependencies. The lint
configuration worked as ADR-TS-03 gives it, and all five rules reported a deliberate import. What
failed had nothing to do with React: on a project with no source, `tsc` found no input, the test
runner found no test, and the formatter's check reported the ADRs and `AGENTS.md`. The profile's
depth notes now say what makes each pass, and a React project with nothing under `src/` gets the
same notes. The trial also showed that the linter reports nothing for an import whose path does
not resolve, so a violation has to name a file that exists. Go has the same gap: on a module that
holds only `go.mod`, `go vet` and `go test` find no package and `golangci-lint` finds no file,
and one file with a package clause makes all three pass. Dart's has not been run.

## Recommend only what an ADR supports

A "(Recommended)" label with no ADR behind it invents an opinion this project does not hold, and the
user cannot tell the difference between a considered default and one made up on the spot. Codefall
has no opinion on repo layout because no ADR covers it.

Unchanged by #304. Showing a person how a library fits is not a recommendation: each row is a fact
from the library's documentation, placed where ADR-BASE-01 already puts that kind of file. Where
the documentation offers two ways to do one thing, both are listed and neither is labelled.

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
