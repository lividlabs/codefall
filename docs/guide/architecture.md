# The architecture scaffold sets up

`/codefall-scaffold` starts a new project on one architecture and writes down why. This page
describes that architecture, the decision records that come with it, and how scaffold decides which
languages and frameworks a project can use.

## What scaffold does

Scaffold starts from a vision, the short document `/codefall-envision` writes about what you are
building and why. With a vision in hand, scaffold reads the parts of the product from it and asks you
to confirm them. Without one, it offers to write one first, and if you decline, it asks you to
describe the project in a sentence or two. It copies that description, in your words, into
`docs/decision-log.md`, and [`/codefall-specify`](specify.md) offers it back to you as the start of
the project's first spec.

Scaffold writes into the directory you give it, as in `/codefall-scaffold todo ../todo`. Without a
path, it uses the directory you are in when `codefall project init` or `codefall project create` set
that directory up, and it says so. Anywhere else, it asks where the project goes. When the directory
already holds a project, with source or build files of its own, scaffold tells you before it writes
anything. It never replaces what a file already holds.

From that description, scaffold writes the project's architecture decisions into `docs/adrs/` and an
`AGENTS.md` for each part of the project. Each decision is an *ADR* (architecture decision record): a
short document that records one hard-to-reverse choice and the reasons for it.

How much more scaffold writes is the *depth*, which it asks you to choose. The default depends on
what the directory holds:

| Depth | What it adds to the documents | When it is the default |
| --- | --- | --- |
| Docs only | Nothing | The directory already has source or build files of its own |
| Docs and project files | The package manifest, a linter with the rules that enforce the architecture, a formatter, a unit test runner, CI, the `start` and `update` scripts, and the [runner for test cases](test.md#how-does-a-project-get-a-test-runner) where one exists for that part of the project, with no application code | The directory has none, as after `codefall project create` |
| Runnable skeleton | The project files, a folder for each component you named, and an app that starts with no features in it | Never; you ask for it |

The files `create` and `init` write do not count as the project's own, and neither do documents such
as a vision. After a docs-only run, wiring the lint rules is the first task you owe the project.

## The architecture

Scaffold uses Clean Architecture, organized by component, with the boundaries checked by tools and
components that stay cheap to split out later.

### Clean Architecture

*Clean Architecture* keeps the business rules independent of frameworks, databases, and user
interfaces. Code sits in four rings, and dependencies point inward only:

| Ring | Holds |
| --- | --- |
| `domain/` | entities, value objects, and domain errors, with no framework and no I/O |
| `application/` | use cases, and the interfaces those use cases need |
| `infrastructure/` | implementations of those interfaces: databases, external services, and other *gateways* |
| `presentation/` | handlers, commands, and the UI |

A *gateway* is an interface to any external system. A database repository, an HTTP client, and a
desktop shell's native command are all gateways.

Scaffold uses the strict form of Clean Architecture: the interfaces a use case needs live with the
use case in `application/`, never in `domain/`. The domain holds only business objects.

### Package-by-component

The top level of the code is organized by *component*: one capability of the application, such as
orders or billing, with its own code and its own data. Each component holds its own Clean rings and
exposes one public API, its *facade*. Everything behind the facade is private to the component. Each
app has one *composition root*, the only place that names which implementation fills each interface.

In a Go project, one component looks like this:

```
cmd/<app>/main.go              composition root: the only place naming implementations
internal/<component>/          the facade: exported API only
  <component>.go
  internal/
    domain/                    entities, value objects, errors
    application/               use cases and the interfaces they need
    infrastructure/            gateway implementations
    presentation/              handlers, commands
internal/shared/               shared modules, grouped by layer
  domain/<module>/             small values several components name
  presentation/<module>/       what the presentation layers share
  infrastructure/<module>/     what the infrastructure layers share
```

In TypeScript, the facade is the component's `index.ts`. On a front end, a component is a feature
module, not a React component.

In every profile, a shared module sits under the name of the layer whose import rules it follows.
A value that several components name, such as who a request is from, lives in `shared/domain/`, and
every component's `domain/` and `application/` may import it. That saves each component from
declaring its own copy. The inner layers may import no other shared module, so they cannot reach a
framework through one.

The boundaries are checked by tools, not left to discipline. Without that check, any file could
import any other, and the components would stop being separate. Each profile's boundary-enforcement
ADR names the tools: the compiler's `internal/` rule and `depguard` for Go, and
`eslint-plugin-boundaries` for TypeScript. Each ADR carries a sample config for its tool. Codefall
runs every sample against a small project in its own CI, with one forbidden import per rule, so a
sample that does not load or lets an import through does not ship.

Every project takes this layout, with one capability or with several. A product with one capability
is one component, and a second capability is a new folder beside it. Scaffold makes no component
folder until someone names one.

### A monolith that is cheap to split

The result is one deployable application, with no network calls between use cases. Scaffold also
keeps each component ready to become its own service later:

- Each component owns its own data.
- No transaction spans two components.
- What crosses a facade is a contract, not one of the component's entities.
- No shared module holds what a component stores or how it stores it.

With those rules in place, moving a component into its own service is a deployment change rather
than a redesign.

## The decision records scaffold writes

Scaffold writes two kinds of ADRs into the new project:

| ADRs | Apply to | Decide |
| --- | --- | --- |
| `ADR-BASE-01` to `ADR-BASE-03` | every project | Clean Architecture, package-by-component, and keeping components cheap to split |
| `ADR-TS-01` and up | `typescript-react` projects | Inversify for dependency injection; TanStack Query, Zustand, and `useState` for front-end state; `eslint-plugin-boundaries` for boundaries |
| `ADR-GO-01` and up | `go` projects | `samber/do` for dependency injection; `internal/` packages and `depguard` for boundaries; `samber/mo`'s `Option` for optional values; `chi` with handlers that return their errors, for a part that serves HTTP; `sqlc` on `pgx` with goose migrations, for a part with a database, PostgreSQL unless you choose another |
| `ADR-DART-01` and up | `dart-flutter` projects | `get_it` with `injectable` for dependency injection; Riverpod and go_router for app state; `import_lint` for boundaries |

The base ADRs are in
[`extensions/skills/codefall-scaffold/templates/adrs/`](../../extensions/skills/codefall-scaffold/templates/adrs/).
`ADR-BASE-03`, on keeping components cheap to split, is left out for a part that could never be
split into services, such as a command-line tool, a desktop or mobile app, a browser app with no
server, or a library.

Each profile numbers its ADRs from 01 under its own prefix, so two profiles never collide. The
project's own decisions form a third sequence, starting at `ADR-001`.

## Surfaces and profiles

Scaffold divides a project into *surfaces* and applies one *profile* to each. A surface is one part
of the product that holds its own domain logic, such as a web front end or a Go API. A profile is the
set of templates and ADRs scaffold applies to one kind of surface. A project uses as many profiles as
it has surfaces.

A profile holds rules for one language, and notes for the libraries it names. The language's rules
apply to anything written in that language. The notes apply only to the library they name.

A surface is defined by where the domain logic lives, not by which languages appear in the
repository. A language that only implements gateways belongs to the outer ring of a surface that
already has a profile.

| Profile | Language | Libraries it has notes for | Covers | Status |
| --- | --- | --- | --- | --- |
| `typescript-react` | TypeScript | React on the web and React Native; Next.js; Tauri and Electron shells that are only wiring | TypeScript and Node backends; React front ends for the web and React Native, including Tauri, Electron, and React Native apps whose native side is only wiring | supported |
| `go` | Go | `chi` for HTTP; `sqlc` on `pgx` with goose for a database | Go services, APIs, workers, daemons, and command-line tools that hold domain logic | supported |
| `dart-flutter` | Dart | Flutter | Flutter apps on mobile, desktop, and the web, whose platform code is only wiring | supported |
| `rust-native` | | | Rust services, and Tauri shells that hold domain logic | planned |
| `kotlin-native`, `swift-native` | | | Android and iOS, including Flutter platform code that holds domain logic | planned |
| `python`, `java` | | | backends and services | planned |

A profile counts as supported only once its `templates/surfaces/<name>/PROFILE.md` is complete.

### Desktop and mobile apps

You can scaffold a Tauri desktop app, a React Native mobile app, or a Flutter app today, as a
whole, when its native side is boilerplate plus a few commands that wrap operating-system APIs.
Those commands are gateways in the `infrastructure/` ring. As `ADR-BASE-01` puts it, a Tauri
`invoke`, a native bridge call, an HTTP request, and a platform channel are all gateways, and the
use case never learns which one it got. Rust or Kotlin in the repository does not make a native
surface, just as a Postgres driver does not make SQL a surface.

The app becomes two surfaces only when the native side holds real domain logic, such as heavy
computation or security-sensitive work that must not run in the web view. Then the native side needs
its own profile, plus a *seam ADR* in the project's own sequence that decides which side owns the
domain. Scaffold asks you directly whether the native side holds business logic, because the file
listing cannot tell it: React Native ships its `android/` and `ios/` directories empty, and
`flutter create` ships every platform directory with code in it.

### Flutter

The `dart-flutter` profile covers a Flutter app on iOS, Android, macOS, Windows, Linux, and the
web as one surface. It is the first profile with a decision the user may override at the interview:
scaffold says it will use Riverpod for state management unless you want to override that now, and
proposes nothing else. Dependency injection is `get_it` registered by `injectable`, with the locator
called in two places only, so a different state tool changes the state ADR and nothing inward.
Dart has no package-private visibility, so, as in TypeScript, both the facade rule and the layer
rule are enforced by a linter, `import_lint`. Flutter projects drop `ADR-BASE-03`, because an app
can never be split into services. `codefall-equip` still has no end-to-end runner for Flutter; see
[Test](test.md).

### React on the web and on mobile

React DOM and React Native share the `typescript-react` profile. React is the component model, and
the renderer is a detail of the outer ring, so the domain, use cases, gateways, dependency
injection, and boundary rules are the same on both.

The toolchains differ, and the profile is written so the difference does not matter. Metro, React
Native's bundler, compiles TypeScript with Babel rather than `tsc` and emits no decorator metadata
unless a Babel plugin adds it. Inversify can only resolve a dependency without an explicit token by
reading that metadata, so code that relies on it can work on the web and fail on React Native.
`ADR-TS-01` avoids the problem by requiring an explicit `@inject(TYPES.Thing)` token on every
constructor parameter, and the profile tells you not to set `emitDecoratorMetadata`. No metadata
plugin is needed on any target.

## How scaffold matches a project to profiles

Scaffold reads your vision, or your description if you declined one, and splits the project into
surfaces. It then matches each surface to a profile:

- When the description names a stack, such as "a React app" or "a CLI in Go", scaffold names the
  matching profile and asks you to confirm it.
- When the description leaves a surface's stack open, such as "an API" with no language named,
  scaffold asks you to pick from the supported profiles or "none of these". It never offers a planned
  profile.

A *stack* is a language plus what the surface is built on: a framework, a host that loads it, or
a library. Scaffold matches the language first, then what the surface is, and one of four things
follows:

| What you are building | What scaffold does |
| --- | --- |
| Something a profile covers: a service, an API, a worker, or a command-line tool in Go or TypeScript, a React front end, a Flutter app | Applies the profile, as it always has, with the same ADRs and the same questions |
| A language a profile has, loaded by a host or rendered by a library it has no notes for, such as a TypeScript plugin for NodeBB or a front end in Vue | Uses the language's rules and looks that library up |
| A library of your own in a language a profile has, such as a TypeScript odds calculator | Uses the language's rules and leaves out the parts with nothing to act on |
| A language no profile has, such as PHP | Asks you to describe your stack, then writes the project from your answers |

What decides between the first two is who starts the program. A program that its own entry point
starts is a service, a worker, or a command-line tool, and scaffold looks nothing up for a library
it calls: Express, a router, an ORM, and a database driver are all called from the project's own
code. A plugin is loaded by its host, and a front end is rendered by its library, so that host or
library is what scaffold matches. React and Flutter have notes. A library without notes is looked
up, and only a library you named.

A surface on two libraries takes the notes of each one a profile names. A Remix app is a React
front end, so it gets the profile whole, front-end state ADR included, and scaffold looks up only
Remix. If you answer "none of these" to the list of profiles, scaffold asks which language the
surface is written in and matches again.

Every case takes the same depth: project files in a new directory, docs only where a project
already exists, and a runnable skeleton when you ask. When scaffold writes project files it checks
them the same way in every case: install, lint, and tests each run, and each boundary rule is
reported on a deliberate violation.

### A library scaffold has no notes for

Scaffold reads the library's own documentation and looks for what a profile would have held: the
files the library requires and where they go, how it loads or starts your code, how code built on
it is tested, and what it fixes about layout and build. It shows you each finding with its source,
and where that file sits under the architecture. You confirm or correct it, and nothing is written
before you do. The confirmed findings become an ADR of the project's own, with the sources linked.

A library's required files do not change the architecture. The file the library loads is the
project's entry and holds no logic, a function the library calls is a thin handler in
`presentation/`, and what your code calls in the library is a gateway. The project's logic stays
in components.

Scaffold writes none of this from what it knows about the library. When the documentation does not
answer a point, or scaffold cannot reach it, it tells you and asks.

### A library of your own

A project that is itself a library, such as an odds calculator, takes the language's rules.
Boundary enforcement is never left out.

How its classes are written is the same as everywhere: a class receives its collaborators through
its constructor, as interfaces, and does not create them, so a test can build it with fakes.

How it is wired follows the project, because wiring is decided once for the whole project. A
project has an app when it holds a program that starts by its own entry point, such as a service
or a command-line tool, or a front end that a browser or a device renders. A plugin is not an
app: its host loads it, so it is a library.

A project with an app wires with the container its profile's ADR names, such as Inversify, and a
library or a plugin in that project does the same. A project with no app, such as one that is a
single library or a single plugin, starts with factories written by hand behind the facade: a
function builds the objects and hands each what it needs. In a plugin, the file its host loads
calls those factories. Such a project may move to the container when its wiring grows past what
one function holds comfortably. The container then stays behind the facade, and everything in
the project follows. Each profile's dependency-injection ADR states this rule.

A service or a command-line tool is not this case: it keeps its profile whole.

### A language scaffold has no rules for

When no supported profile has a surface's language, scaffold says so and names what is supported.
It does not substitute the nearest supported profile or write a stack's decisions from what it
knows about the language. It does two things instead:

1. It searches [codefall's issues](https://github.com/lividlabs/codefall/issues) for a request for
   your stack. When one is open, it offers to add a 👍 and a comment to it on your account, and
   shows the comment first. When none exists, it gives you the issue text to file yourself. The
   comment names the stack, the kind of surface, and your codefall version, and nothing about your
   product.
2. It offers to scaffold that surface on your own stack. You describe the architecture and the
   practices your stack follows: the layout, dependency injection, how boundaries are enforced,
   errors, tests, and client state. Scaffold can search the stack's documentation for how Clean
   Architecture fits it, and you decide each point. Your decisions become the project's own ADRs,
   numbered from `ADR-001`. Scaffold then writes the project from your answers: it installs the
   tools you named and no other, a test harness included. Its report lists what you still owe,
   which is each point you answered "not decided" and each boundary rule your tool could not
   enforce.

If you decline both, scaffold stops, and it can still emit the stack-agnostic core when you ask
for it.

When a surface's stack is open and the directory already holds files, scaffold first consults the
project's agents once, the same agents [Configuration](configuration.md) describes for questions of
fact. They read the files, such as `go.mod` or a lockfile, and a confident answer becomes the
proposed option in the question. You still pick, and a planned profile is never proposed.
