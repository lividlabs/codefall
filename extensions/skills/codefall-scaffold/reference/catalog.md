# Bundled templates and the surface catalog

What ships with this skill, which languages and libraries it has rules for, and the four cases a
surface is matched by. Read at step 1, before the stack question. Paths are relative to this
file's directory.

## Contents

- Stack-agnostic templates
- Surface profiles, and the one override a profile may offer
- Consulting before the stack question
- ADR identifiers
- Surface catalog
- Matching a surface: four cases

## Stack-agnostic templates

Every project gets these:

| Path | What it is |
| --- | --- |
| `../templates/adrs/ADR-BASE-01-clean-architecture.md` | The dependency rule and the four layers |
| `../templates/adrs/ADR-BASE-02-package-by-component.md` | Top-level organization: package-by-component for every project |
| `../templates/adrs/ADR-BASE-03-extraction-readiness.md` | Keeping components cheap to split out later — **surfaces that can never be split skip this one** |
| `../templates/adrs/TEMPLATE.md` | Thin ADR template for new decisions |

## Surface profiles

Per surface, under `../templates/surfaces/<name>/` — a `PROFILE.md`, an `AGENTS.md.skeleton`, and
the profile's own ADRs.

- `typescript-react` supplies DI (Inversify), frontend state (TanStack Query / Zustand /
  `useState`), and boundary enforcement (`eslint-plugin-boundaries`).
- `go` supplies DI (`samber/do`), boundary enforcement (`internal/` packages plus `depguard`),
  optional values (`samber/mo`'s `Option`), for a surface that serves HTTP, HTTP delivery (`chi`
  with handlers that return their errors), and, for a surface with a database, data access (`sqlc`
  on `pgx`, with goose for migrations).
- `dart-flutter` supplies DI (`get_it` registered by `injectable`), app state (Riverpod 3 and
  go_router, the one decision a project may override at the interview), and boundary enforcement
  (`import_lint`). It drops ADR-BASE-03: a Flutter app can never be split into services.

### Profile overrides

A profile may offer **one decision of its own** for the user to override at the interview, and its
`PROFILE.md` says so. `dart-flutter` offers state management: say *we will use Riverpod for state
management unless you want to override that decision now*. `go` offers the database, on a surface
that has one: say *this will use PostgreSQL unless you want a different database now*. Propose
nothing else. On an override, amend the profile's ADR for the project — `ADR-DART-02`, or
`ADR-GO-05` as its `PROFILE.md` describes — with Context and Decision rewritten for the tool chosen,
and report it as an amendment, which provenance records. `typescript-react` offers none.

## Consulting before the stack question

When the description genuinely leaves a surface's stack open and the directory is not empty — a
repository with files but no answer in the description — consult once before asking with the full
list, per *Consulting* in `../../../../.codefall/shared/running-agents.md`. Render `../../../../.codefall/shared/consult-prompt.md`: `QUESTION` is
which supported profile the surface takes; `FILES` are the manifests, lockfiles, and entry points
the directory holds, and the vision's **Environment & constraints** when one frames the project;
`CONTEXT` is the surface as described; `OPTIONS` are the supported profiles from this catalog, and
"none of these"; `SCHEMA` is `../../../../.codefall/shared/consult.schema.json`. Run the entry's `consult` list with
`../../../../.codefall/shared/run-agent.sh`.

The answer changes the question, not the decision. A `high` or `medium` answer naming a supported
profile becomes the proposed option — "the lockfile and `go.mod` say `go`; I'd match that surface to
`go`, consulting `codex` agrees" — and the user confirms or picks otherwise from the same list.
`low`, `cannotSettle`, or no answer asks the question as it would have been asked. A consult never
picks a profile, never proposes a planned one, and is never asked when the description already
decided.

## ADR identifiers

Three separate namespaces that never interact:

| Namespace | Who owns it | Examples |
| --- | --- | --- |
| `ADR-BASE-NN` | the stack-agnostic core in `templates/adrs/` | `ADR-BASE-01`, `ADR-BASE-02` |
| `ADR-<PREFIX>-NN` | a surface profile, prefix declared in its `PROFILE.md` | `ADR-TS-01`, `ADR-GO-02` |
| `ADR-NNN` | **this project's own** decisions, starting at `ADR-001` | `ADR-001` seam ADR |

Numbering restarts at 01 inside each profile, so a project matching two profiles gets `ADR-TS-01`
and `ADR-GO-01` side by side. A profile that has no use for a concern does not ship that ADR; there
is no gap to explain. Project ADRs are a separate sequence starting at `ADR-001`, never a
continuation of the inherited ones.

The inherited ADRs ship **Accepted** with a real date. Amend one only when the interview requires
it; if you amend, edit the Context and Decision so the file reads as a decision made for this
project, and say what you changed in the final report.

## Surface catalog

Profiles are scoped to a **surface**, not to a kind of product. A project composes as many profiles
as it has surfaces. "Desktop app" is not a profile — depending on where its domain logic lives, it
is either one web surface or a web surface plus a native one.

| Surface profile | Language | Libraries it has notes for | Covers | Status |
| --- | --- | --- | --- | --- |
| `typescript-react` | TypeScript | React on the DOM and on React Native; Next.js; a Tauri or Electron shell that is only wiring | TypeScript/Node backends; React frontends, web and Native — including Tauri, Electron, and RN apps whose native side is only wiring | **supported** |
| `go` | Go | `chi`, for a surface that serves HTTP; `sqlc` on `pgx` with goose, for one with a relational database | Go services, APIs, workers, daemons, and CLIs that hold domain logic | **supported** |
| `dart-flutter` | Dart | Flutter | Flutter apps on mobile, desktop, and the web, whose platform code is only wiring | **supported** |
| `rust-native` | — | — | Rust services, and Tauri shells that hold domain logic | planned |
| `kotlin-native` · `swift-native` | — | — | Android, iOS — including Flutter platform code that holds domain logic | planned |
| `python` · `java` | — | — | backends and services | planned |

A profile is **supported** only when `../templates/surfaces/<name>/PROFILE.md` is complete. Nothing
else counts — not a language this skill mentions, not one you know well, not one that is "basically
the same as" a supported profile. A planned profile has rules for no language yet.

A Tauri desktop app, a React Native mobile app, or a Flutter app is scaffoldable today when its
native side is a thin shell; none is when that side carries domain logic. That is a question for
the user, not a guess from the directory listing — React Native ships `android/` and `ios/` empty,
and `flutter create` ships every platform directory with code in it.

## Matching a surface: four cases

A *stack* is a language plus what the surface is built on: a framework, a host that loads it, or a
library. A surface can also be a library itself, as an odds calculator is.

A profile holds two kinds of rules. Its *language rules* hold for every surface written in its
language. Its *library notes* hold for a library the table above names, and for no other. Each
`PROFILE.md` says which of its parts are which.

Match the language first, then what the surface is:

| The language | The surface | What scaffold does |
| --- | --- | --- |
| A supported profile has it | A kind the profile covers, by the table above | Applies the profile whole, as before: the same ADRs and the same questions |
| A supported profile has it | Loaded by a host, or rendered by a library, that the profile has no notes for | Uses the profile's language rules, looks that library up in its own documentation, and writes the project once the person confirms how it fits. Follow `library.md` |
| A supported profile has it | Itself a library: nothing starts it, and other code imports it | Uses the profile's language rules and leaves out the parts with nothing to act on. Follow `library.md` |
| No supported profile has it | Anything | Asks the person to describe the stack, then writes the project from their answers. Follow `unsupported.md` |

**The language decides the profile, and the library never does.** "A TypeScript plugin for NodeBB"
is TypeScript, so it takes `typescript-react`'s language rules. It is not sent to `unsupported.md`
because NodeBB is unknown, and it does not get React's notes because the profile is named for
React.

**A kind the profile covers gets the profile whole.** Nothing in the other three cases changes it.
Its conditional ADRs follow what the surface does, as its `PROFILE.md` says: a Go API with a
PostgreSQL database takes ADR-GO-04 and ADR-GO-05, and a TypeScript backend skips ADR-TS-02. Such
a surface is not recorded under `languageRules`, gets no extra confirmation, and has no library
it calls looked up.

**What the surface is turns on who starts the program**, and the description says which:

| Who starts it | The kinds of surface | The case |
| --- | --- | --- |
| The project's own entry point | A service, an API, a worker, a daemon, a command-line tool | The first, in Go and in TypeScript, whose profiles cover these kinds. A server that answers requests is a service, whatever the library it uses calls itself |
| A browser or a device, which renders it | A front end, a mobile or desktop app | The first when the catalog names the library that renders it: React, or Flutter. The second when it names none: Vue, Svelte |
| A host program, which loads the project's code | A plugin, an extension, a theme, or a module for that host; an app on a framework that owns the entry point and loads the project's files by its own layout | The second when the profile has no notes for the host. The first when it has, as for Next.js |
| Nothing | A library that other code imports | The third |

**A service, a worker, or a command-line tool in a profile's language is never looked up for a
library it calls.** A web framework such as Express, a router, an ORM that keeps a schema file, a
database driver, and a queue client are all called from the project's own entry point. Each is
delivery in `presentation/` or a gateway implementation in `infrastructure/` (ADR-BASE-01). A
library the profile has notes for brings them by the profile's own condition. For any other, the
project records its choice in an ADR of its own when it makes one, as the `go` profile says.

**A library has notes only when the table names it.** A library you know well has none, and
neither does one that is "basically the same as" a named one: Preact is not React. Without notes,
nothing the profile gives to its named library applies: for TypeScript on NodeBB, no ADR-TS-02, no
topology question, and no `<frontend only>` block. Where a profile says one of its libraries may
be exchanged for another, as `go` does for its router, follow the profile.

**A surface on two libraries takes the notes of each one the table names, and only a library with
none is looked up.** A Remix app and an Expo app are rendered by React, so each is a React front
end: the first case, the profile whole, ADR-TS-02 kept. Remix or Expo is then looked up per
`library.md` for the files it requires, and gets a project ADR. Say that the framework is built on
React when you confirm the match, and let the lookup's first fact check it. A Tauri app in Svelte
keeps the profile's notes on a shell that is only wiring. Svelte renders it, so it is the second
case, and Svelte is looked up.

**Only a library the person named is looked up.** A build tool or a package the description does
not name is not searched for.

**A Dart server or command-line tool is the one kind no profile covers in a language a profile
has.** `dart-flutter` covers Flutter apps and nothing else. Such a surface takes Dart's language
rules per `library.md`, as the second case does, with no host to look up and its composition root
kept.

Say which case each surface fell in when you confirm the match, in a line: "This is TypeScript on
NodeBB. I have rules for TypeScript and no notes for NodeBB, so I will use the TypeScript rules
and read NodeBB's documentation for how a plugin is laid out."

**When the person answers "None of these"**, ask which language the surface is written in and
what it is built on, and match again by this table. Only a language no supported profile has
reaches `unsupported.md`.

A surface this table did not foresee is decided from what the cases are for: a kind a profile
covers is handled as it always was, a language's rules are used wherever codefall has them, and
no decision or fact about a stack is written from what the run knows. Say what you decided and
carry on.
