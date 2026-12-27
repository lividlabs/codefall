# A language's rules on a library with no notes, or on none

What scaffold does for a surface whose language has a profile and whose library has no notes in
that profile, and for a surface built on no library at all. Read at step 1, when `catalog.md`'s
second or third case applies, and follow it to step 7. ADR-017.2 in codefall's repository records
the decision.

This path has been run twice, both in TypeScript: a library with no dependencies, to the project
files tier, and a NodeBB plugin, as far as the confirmation. No Go or Dart surface has been run on
it.

## Contents

- [What the profile gives](#what-the-profile-gives)
- [Look the library up](#look-the-library-up)
- [Where the library's files sit](#where-the-librarys-files-sit)
- [Show how it fits, and confirm](#show-how-it-fits-and-confirm)
- [No library](#no-library)
- [What gets written](#what-gets-written)
- [Verify](#verify)

## What the profile gives

Each `PROFILE.md` has a section, *The language's rules, and the libraries'*, that names which of
its ADRs, skeleton sections, and depth notes hold for every surface in the language. Use those as
they are written. Leave out the parts it gives to a library the surface is not built on: drop that
ADR, delete that block from the skeleton, and ask none of that library's interview questions.

An ADR is emitted whole or not at all, so that its hash still matches its template. A language ADR
may hold a paragraph about a library, as ADR-TS-01 does about Next.js. That paragraph has nothing
to act on here, as on a TypeScript backend today. An emitted ADR may also name one that was left
out, as ADR-BASE-02 names ADR-BASE-03 on a surface that can never be split. The name stays.

**Nothing is written from what you know about the language or the library.** A language's rules
come from its profile. A library's facts come from that library's own documentation, read in this
run and linked. When a project file needs something neither gives, such as a build setting or a
command the profile states only for another toolchain, look it up in the language's own
documentation the same way, or ask the person.

## Look the library up

Read the library's own documentation with WebSearch and WebFetch: its documentation site, the
repository that site is built from, its package page, and a starter project its maintainers
publish. Read a write-up from someone who maintains the library only after those. Find the facts a
profile would have held about the library, and stop when you have them:

| Fact | What to find |
| --- | --- |
| Is it built on | Whether the library loads the project's code or requires files of its own. When it does neither, the code only calls it: say so, and match the surface as built on no library |
| Required files | Each file the library requires, its name, where it must be, and what it holds |
| Loading | Which file the library loads or starts, when, and what it calls in that file |
| Testing | How the library's documentation says code built on it is tested, and how it is run locally |
| Constraints | What it fixes about layout, module format, build output, and runtime version, and whether it brings a tool a profile ADR already decides, such as a container of its own |

Record the version of the library the pages describe, as they name it, and the commit or date of
the pages when the documentation carries no version.

**A finding is something the documentation says, with a link to the page that says it.** A claim
you cannot link is not a finding. Leave it out, or put it to the person as a question.

**The lookup ends at those five facts.** It does not cover what the project will do with the
library: which hooks, routes, or screens it will have, its data, or the library's interface beyond
the entry point. It does not choose between tools. Where the documentation offers several ways to
do one thing, list them and let the person choose, with none labelled recommended.

**When the documentation does not answer**, say that it does not, and name the pages you read. Ask
the person, or put the point in the decision log's `Open` when they do not know either.

**When you cannot reach the documentation**, say so, and name what you tried. The same pages on
another host count, such as the documentation's repository when its site is refused. Otherwise ask
the person for the five facts, or for the pages as a path, a paste, or an address you can reach.
Do not fill any of them in from memory. A fact nobody supplied goes to `Open`, and a file that
depends on it is not written: the report names the file as owed.

## Where the library's files sit

The stance does not bend for a library. Its required files are the outer ring of the surface, the
same shape as a Tauri shell that only wraps operating-system calls. ADR-BASE-01 already places
each kind of file:

- **A file the library requires at a fixed path stays at that path.** A manifest holds settings
  and no logic.
- **The file the library loads is the composition root, or re-exports it.** It binds
  implementations and passes each call from the library to a component through its facade. Where
  the library lets a manifest name the file, name the composition root.
- **A function the library calls is delivery.** It is a handler in the `presentation/` ring of the
  component that owns the capability. It turns the library's arguments into a use-case call and
  holds no logic. The library's types never reach `application/` or `domain/`.
- **What the code calls in the library is a gateway.** Its interface sits in `application/` and
  its implementation in `infrastructure/`. The inner rings never import the library, and the
  library never goes on a list of packages the inner rings may import.
- **A directory the library lays out by layer holds wiring only**, such as a `controllers/`
  directory it requires. The capabilities stay in components behind facades (ADR-BASE-02).
- **A required file outside the tree the boundary linter reads** holds one re-export or one call
  and nothing else. Name each such file in the report, because the linter does not check it.

Where the library works against one of these, say where. Where it brings a tool a profile ADR
decides, name both and let the person choose: the profile's ADR as written, or that ADR amended
for the project, which provenance records.

## Show how it fits, and confirm

Show the person one message before anything is written, and ask them to confirm it or correct it.
They should not have to explain the library. Put it with step 3's questions where you can, so that
they answer once. The message holds:

- **The case**, in a line: the profile whose language rules are used, the library, and the version
  the findings hold for.
- **How the library fits**, as a table: each finding, where it sits under the stance, and its
  source.
- **What is left out** of the profile, and why.
- **What the documentation did not answer**, each as a question or as an entry for `Open`.

Each row is a fact from a source, placed by the rules above. None is a recommendation: codefall
has no stance on a library it has no notes for, and step 3's rule still holds. A correction from
the person replaces a finding, and the ADR says it came from them.

## No library

A surface built on no library has nothing to look up. Use the profile's language rules, and leave
out what has nothing to act on. A TypeScript service on Node and a Go command-line tool are
already this case, and they get what they got before. Two gates decide the rest, and each
`PROFILE.md` says what its own files lose:

- **Dependency injection needs an outside system to bind and a root to bind it in.** A library
  that reaches no outside system, and computes from its inputs alone, has neither. It drops the
  profile's dependency-injection ADR, the container, and the skeleton's section for it. An app
  keeps the ADR, as before, and so does a library that reaches an outside system.
- **A composition root needs an app.** A library has none. Its entry file takes that place in the
  layout and exports from the component facades. A library with gateways hands its bindings to
  the root of the app that imports it, the way its `PROFILE.md` says.

Boundary enforcement loses nothing. The profile's configuration is written as its ADR gives it,
with all five rules.

Say what you left out, in the one message above, and take a yes. A dependency-injection ADR that
no surface in the project takes is recorded as declined, per `provenance.md`, so
`codefall-upgrade` does not offer it until the person runs it with `adopt`. That is what they do
the day the library gains an outside system.

## What gets written

- **The inherited ADRs**: the stack-agnostic ones, by step 4's gates, and the profile's language
  ADRs that were not left out. A plugin that runs inside its host's process can never be split
  into services, so it drops ADR-BASE-03 as a library does.
- **One project ADR for the library**, from `../templates/adrs/TEMPLATE.md`, numbered after the
  seam ADR when there is one. Its Context says that codefall has no notes for the library, which
  profile's language rules the surface uses, and which version the findings hold for. Its Decision
  states the confirmed findings and where each file sits. Its Related section links every source.
  A choice the person made between ways the documentation offers takes an ADR of its own. Each is
  Accepted and dated, and the confirmation above is its showing. A surface on no library gets no
  project ADR from this path.
- **A scoped `AGENTS.md`** from the profile's skeleton, with the library's blocks deleted, the
  sections for what was left out deleted, and the project ADR linked. Its Gotchas say what was
  left out, and what the person does the day that changes.
- **Provenance**: the profile under `profiles`, and the surface under `languageRules`, per
  `provenance.md`.
- **The depth step 3 settled**, by `depth.md`'s default. The code tiers follow the profile's depth
  notes for the language, plus the files the library requires, each written from its finding.
  Install the library the way its documentation says, with the package manager, when the project
  files need it.
- **The test harness**, per `../../codefall-equip/reference/followers.md`, by what the surface is.
  The surface table it follows lists no plugin and no library, so those get no runner, except a Go
  library, which takes `go test` as every Go surface does. A front end in a browser takes
  Playwright whatever library it is built on. The report says which surface got none, and what the
  library's documentation said about testing.

## Verify

Check the result as step 6 checks a supported stack: install, lint, and tests each run, the local
scripts are proven, and each boundary rule that applies is reported on a deliberate violation.
Follow the profile's own notes on how to prove its rules.

What only the library could show is whether it loads the project. Run that when its documentation
gives a command that needs no running service. Otherwise the report says it was not run.

The report names the case each surface fell in, the library and its version, the sources, what was
left out, and each point still in `Open`.
