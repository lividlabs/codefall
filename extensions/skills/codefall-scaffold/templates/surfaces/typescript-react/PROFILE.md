# Surface profile: typescript-react

**Status:** supported.
**ADR prefix:** `TS` — this profile's ADRs are `ADR-TS-01` upward.

TypeScript on Node, and React web frontends. Covers either surface alone or both together.

## Fits when

- A backend or service written in TypeScript on Node, **or**
- A React frontend — web or **React Native** — regardless of what it talks to, **or**
- A **Tauri or Electron desktop app whose shell is only wiring** — the whole app, not half of it.

The frontend does not care what is on the other end of its gateways. Per ADR-BASE-01 a gateway is "an
interface to any external system" — an HTTP API, a Tauri `invoke` command, an Electron IPC channel,
and a WebSocket are all the same shape to a use case. A React frontend is this profile whether it is
served over HTTP or embedded in a native shell.

### Render targets

React is the component model; the renderer is an outer-ring detail. The same domain, use cases,
gateways, DI, and boundary rules serve React DOM and React Native alike — ADR-TS-02's three-tier split
is unchanged, since TanStack Query, Zustand, and `useState` all run on React Native. What varies is
toolchain:

| Target | Delta |
| --- | --- |
| React DOM (web) | The baseline. Topology varies — see below. |
| React Native | Metro transpiles with Babel, not `tsc`. Harmless under this profile's explicit-token rule; see the trap below for why. |

**The decorator-metadata trap, and why this profile sidesteps it.** Implicit Inversify resolution
reads `design:paramtypes`. That metadata records *runtime* types, and a TypeScript interface has
none — it erases to `Object`. Since ADR-TS-01 requires every dependency to be typed as an interface,
implicit resolution cannot work **under any toolchain, `tsc` included**. It is not a bundler problem.

Toolchain differences make it worse rather than causing it. Next.js detects `emitDecoratorMetadata`
in tsconfig and turns on SWC's transform, while Metro strips types with Babel and emits nothing
unless `babel-plugin-transform-typescript-metadata` is added. So a class-typed parameter with a
forgotten `@inject` resolves on Next and fails on React Native — the same code, two behaviours.

ADR-TS-01 makes `@inject(TYPES.Thing)` mandatory on every constructor parameter, which needs no
metadata at all. One rule, every renderer and every bundler, nothing to configure.

Verify it the way step 6 requires: resolve one decorated class from the container in a smoke test. A
container that fails only on the first real injection is the failure mode here, and it is the one
thing a type-check will never catch.

### App topologies

React DOM projects come in three shapes, and the choice changes the composition root and the lifetime
of the client-side libraries. It does **not** change the layering, the DI container, or the state
split.

| Topology | Shape | Pick it when |
| --- | --- | --- |
| **SPA alone** | A React bundle served statically, with no server of its own: what it keeps, it keeps in the browser | The product has no backend |
| **SPA + API** | A React bundle served statically, talking to a separate Node service over HTTP | No route needs *both* public reach and indexing |
| **Next.js SSR shell** | One app: `app/api/**/route.ts` holds the backend, client components hold the UI | Some routes must be **publicly reachable and worth indexing** |

The deciding question is *publicly reachable and worth indexing*, not static-versus-dynamic and not
first-party-versus-user-generated. A user-authored deck list at `/decks/must-have-cards-for-twin-suns`
is dynamic, user-generated, and exactly the thing that needs server rendering. A logged-in
collection page is none of those and can stay client-only.

**Keep the split.** Next.js here is an SSR shell over a conventional frontend/backend division, not
an invitation to server-component-first architecture. The backend lives behind route handlers; the
UI is client components calling them. Server Actions are not used — they blur the boundary this
stance exists to keep. In practice that means a lot of `'use client'` and no `'use server'`, which is
the correct smell for this topology.

Server rendering is then applied per route: public routes prefetch on the server and hydrate the
query cache (ADR-TS-02); authenticated routes fetch client-side as usual. That prefetch runs in a
server-component page, which is the **second and last** container-aware file kind alongside a route
handler — see ADR-TS-01. It resolves a use case and prefetches with it directly; it does not call the
app's own HTTP API, which would mean absolute URLs and forwarded cookies for no gain.

### The Next.js per-request trap

**Module-global is correct for stateless wiring and a data-leak bug for anything holding request
state.** One principle, two opposite conclusions, and getting either backwards is a real defect
rather than a style question.

The Inversify container **should** be a module-scoped singleton, cached on `globalThis` so dev
hot-reload does not rebuild it per request. It holds bindings, not data.

The `QueryClient` and every Zustand store **must not** be. A Next.js server handles concurrent
requests, so a module-level store or query cache is shared across users. TanStack Query's SSR guide
prescribes a fresh `QueryClient` per request on the server "to prevent data leakage between
requests," and Zustand's Next.js guide is blunter:

> **No global stores** — Because the store should not be shared across requests, it should not be
> defined as a global variable. Instead, the store should be created per request.

Zustand additionally forbids Server Components reading or writing stores at all, since RSCs cannot
use hooks or context. That falls out of the topology above anyway: state lives in client components.

This is the Next.js sibling of the React Native decorator trap — it looks correct, passes review, and
fails only under concurrency, where the symptom is one user seeing another's data.

### Thin-shell desktop and mobile apps

When `src-tauri/`, the Electron main process, or a React Native **native module** is stock
boilerplate plus a few commands wrapping OS APIs — file dialogs, notifications, the tray, the camera,
secure storage — those commands are **gateway implementations**, and the app is entirely this
profile. Kotlin or Swift in `android/` and `ios/` no more makes it a native surface than a Postgres
driver makes SQL one.

Concretely: the `invoke` call or bridge module lives in the `infrastructure/` ring of whichever
component needs it, behind an interface owned by that component's `application/` layer. Use cases
never import Tauri or `NativeModules`, and ADR-TS-03 rule 5 already forbids it. Swapping the desktop
shell for a web deployment, or Android for iOS, then touches one gateway implementation and nothing
else.

## Does not fit

A backend in another language.

A TypeScript surface that a host loads or a library renders, when this profile has no notes for
it, takes the language's rules alone: a front end that is not React, or a plugin for a host
program. So does a TypeScript surface that is itself a library. *The language's rules, and the
libraries'* below says which rules those are.

A shell or native module that carries **real domain logic** — heavy compute, native integrations with
their own rules, security-sensitive work kept out of the JS thread — is a second surface, not wiring.
It needs its own profile, and the project needs a seam ADR deciding which side owns the domain.
ADR-TS-01 anticipates this: non-TS layers use idiomatic constructor injection and trait objects, not
Inversify.

The test is **where domain logic lives**, and it is a question for the user. Do not infer it from the
presence of a `src-tauri/` or `android/` directory — React Native ships those empty.

## Visibility model

TypeScript has **no `package-private`**, so component facades are unenforceable by the compiler. This
is the fact ADR-TS-03 is built around, and it is why this profile requires a boundary linter rather
than merely recommending one. Profiles for languages that *do* have real visibility (Kotlin
`internal`, Rust `pub(crate)`, Go's `internal/` packages, Java modules) need a much lighter
boundary-enforcement ADR of their own — do not copy this one across. `ADR-GO-02` is the worked
example: the compiler covers the facade rules outright, and only the layer rule needs a linter.

## Toolchain

| Concern | Choice | ADR |
| --- | --- | --- |
| DI container | Inversify, one composition root per app; explicit `@inject` tokens always | ADR-TS-01 |
| App topology | SPA alone, SPA + separate API, or Next.js SSR shell | — |
| Next.js lifetimes | Container module-global; `QueryClient` and stores per request | ADR-TS-01, ADR-TS-02 |
| Server state | TanStack Query | ADR-TS-02 |
| Shared client state | Zustand | ADR-TS-02 |
| Local UI state | `useState` / `useReducer` | ADR-TS-02 |
| Boundary enforcement | `eslint-plugin-boundaries`, `dependency-cruiser` optional | ADR-TS-03 |

## ADRs this profile supplies

- `adrs/ADR-TS-01-dependency-injection.md`
- `adrs/ADR-TS-02-frontend-state.md` — **backend-only projects skip this one.**
- `adrs/ADR-TS-03-boundary-enforcement.md`

Shared ADR-BASE-01 through ADR-BASE-03 come from `templates/adrs/` and apply to every profile.
ADR-BASE-03 is dropped only for a surface that could never be split into services at all — a CLI,
a desktop or mobile app, a browser app with no server, a library, a plugin — not for one that
merely has no current plan to split.

## The language's rules, and the libraries'

This profile holds rules for one language, TypeScript, and notes for the libraries it names: React
on the DOM and on React Native, Next.js, and a Tauri or Electron shell that is only wiring.

**A surface of a kind this profile covers takes it whole, as before**: a backend, a service, a
worker, or a command-line tool on Node, whatever it calls, and a React front end, whatever serves
it. Nothing in this section changes what such a surface gets. A React front end on a framework
this profile does not name, such as Remix, is still a React front end and keeps ADR-TS-02; only
that framework is looked up.

Two kinds of surface take the language's rules alone, per the skill's `reference/library.md`: one
that a host loads or a library renders, when this profile has no notes for it, such as a plugin
for a host program or a front end that is not React; and a surface that is itself a library.

| Part | The language's | A library's |
| --- | --- | --- |
| ADRs | ADR-TS-01, ADR-TS-03 | ADR-TS-02, which is React's |
| This file | Visibility model, and the depth notes | Render targets, App topologies, the Next.js per-request trap, and Thin-shell desktop and mobile apps; in the depth notes, `.next/` and the Next.js topology |
| The skeleton | Structure, Layer rules, the first bullet of DI, Enforcement, Workflow | The `<frontend only>` blocks |
| The interview | — | The topology question, and the rendering signal step 1 notes |

ADR-TS-01 and ADR-TS-03 each hold a few lines about Next.js, and ADR-TS-01 a section on the
frontend boundary. They have nothing to act on without React, and the ADR is emitted whole, as on
a backend.

**A surface that is itself a library keeps the pattern and starts without the container.** The
pattern is required: a class receives its collaborators through its constructor, typed as
interfaces, and creates only plain values itself. The skill's `reference/library.md` has the rule
and its reasons. In TypeScript it comes to this:

- **The factory.** Each component has one factory function in its `infrastructure/`, where
  ADR-BASE-01 lists DI wiring. It builds the component's objects and passes each what it needs
  through its constructor, and it is the only place that names a concrete class. ADR-TS-03's
  configuration passes it there and in the component's own folder. It reports it in
  `application/`, and in a file directly in `src/`, whose `root` type may import a component's
  `index.ts` and nothing deeper.
- **The facade.** The component's `index.ts` exports the factory and the types its callers name,
  and no concrete class. `src/index.ts` is the package's entry and exports from the component
  facades. With more than one component, the entry holds the function that calls each
  component's factory and passes one's result to another that needs it.
- **Tests.** A use case's test builds it with a fake through its constructor. It needs no
  container.
- **At the start** the surface has ADR-TS-01 in `docs/adrs/` and none of what that ADR installs:
  no Inversify, no `reflect-metadata`, no `experimentalDecorators` in the `tsconfig`, no
  `application/types.ts`, and no container smoke test.

**When the wiring outgrows one function, take Inversify inside the factory.** ADR-TS-01 gives
what that adds: `inversify` and `reflect-metadata`, added with the package manager;
`experimentalDecorators`; the component's tokens in `application/types.ts`;
`@inject(TYPES.Thing)` on each constructor parameter; and a `ContainerModule` in
`infrastructure/` that names the concrete classes. The factory then builds a `Container`, loads
the module, and returns what it returned before. Its signature does not change, the facade
exports nothing new, and neither the module nor the tokens leave the component. From that day
`inversify` is a dependency of the package and of every project that imports it, which is the
reason not to take it sooner.

**A library package inside a project that has an app is a different case**, and it is the one
ADR-TS-01 describes: the package exports a `ContainerModule`, and the app's root loads it into
the app's one container.

**In the skeleton**, a surface that is itself a library rewrites the DI section to read:

```markdown
## DI

- A class never creates its collaborators. It receives them through its constructor, typed as
  interfaces, with `Thing` / `<Qualifier>Thing` naming. It may create a plain value itself: a
  date, an amount, an error. A test builds the class with fakes.
- Each component is wired by one hand-written factory in its `infrastructure/`, exported through
  `index.ts`. Nothing else names a concrete class, and callers get the factory, never a class.
- No container yet. Take Inversify, as ADR-TS-01 gives it, once the wiring outgrows one function.
  Build it inside the factory and keep it behind the facade: the factory's signature stays, and
  nothing of Inversify is exported.
```

It also deletes the Layer rules line about controllers and handlers, which it has none of. It
drops ADR-BASE-03 and the Extraction readiness section, as a plugin does: neither can ever be
split into services.

**ADR-TS-03 loses nothing.** Its `eslint.config.mjs` is taken as written on every TypeScript
surface, with all five rules. `innerPackages` keeps its starting entries: it is the project's own
list, and a name on it installs nothing.

**A fact these notes do not give is looked up or asked, never written from memory**: what a host
requires, or how a runtime other than Node runs the code. A tool they owe and do not name is the
run's to pick, as *Depth notes* says.

Run on 2026-12-28, with npm, on a surface that is itself a library, in two stages. First, one use
case that depends on an interface, wired by a hand-written factory, with no container installed.
Then Inversify 8 taken inside the same factory, with the facade, the entry, and both tests
unchanged, and a consumer script that calls the factory and imports nothing of Inversify. Lint,
the format check, the type-check, and the tests passed at both stages, and the boundary rules
reported a deliberate import for each of the five rules. Not run: a library with more than one
component, a packed and installed build of the library, a surface on a library with no notes past
the confirmation, and the runnable skeleton.

## Depth notes

Beyond docs, this profile's **project files** tier owes: `package.json`, a `tsconfig` with
`experimentalDecorators`, ESLint including the `eslint-plugin-boundaries` rules, formatter, test
runner, and CI running all of it.

**This profile owes a formatter, a test runner, and the rest of the `tsconfig`, and names none of
them.** The run picks each, as it always has. It says in its report which it picked and why, and
the person can change any of them: a reversible choice with a reason is applied and reported, not
asked. No ADR records the pick, and it is not a house default.

**Add this stack's entries to `.gitignore`.** `codefall project create` writes that file for no
stack in particular, so it does not keep the installed packages out of a commit. Append
`node_modules/`, `dist/`, and `coverage/`, and `.next/` on the Next.js topology.

**The boundary rules are ADR-TS-03's `eslint.config.mjs`, taken as written.** Its patterns capture
the component's name, so it needs no entry per component. Install what it imports with the package
manager: `eslint`, `eslint-plugin-boundaries`, `eslint-import-resolver-typescript`, and
`typescript-eslint`. Then run the project's formatter on the file: the ADR's block is laid out for
a line width of 100, and a formatter with any other setting fails its check on the file as copied.
Add the project's other ESLint rules beside it, not inside it. Prove it with
two deliberate imports that `eslint` must report: `react` from a `domain/` file, and
`@/<component>/infrastructure` from a `presentation/` file. The first fails without
`checkAllOrigins`, and the second without the resolver. Put each component's DI tokens in its
`application/types.ts`: a layer cannot import a `types.ts` from its component's folder or from
`src/`.

**The project files tier holds no source, and each of its commands must still pass.** On a project
with nothing under `src/`, three of them fail until the tier does these:

- `tsc --noEmit` stops with `TS18003`, because `include` matches no file. Write one file directly
  in `src/` that holds `export {};`: the package's entry on a surface that is itself a library,
  the file the composition root will be otherwise.
- The test runner exits non-zero when it finds no test file. Give the test script the runner's
  flag for that, such as Vitest's `--passWithNoTests`.
- The formatter's check reports files codefall wrote: the ADRs under `docs/`, which are copied as
  their templates have them, `.codefall/scaffold.json`, and `AGENTS.md`. Keep the formatter off
  what codefall writes, in its ignore file: `docs/`, `.codefall/`, the harness directories `init`
  installed, `.beads/`, the Markdown files under the testing root that `test.dir` names in
  `.codefall/project.json`, `AGENTS.md`, and `CLAUDE.md`. Do not reformat any of them. A
  reformatted ADR no longer matches its template, and `init` owns its sections of `AGENTS.md` and
  what it wrote under the testing root.

**Prove the boundary rules on a throwaway component**, since this tier writes none: two component
folders with their layers and a shared module, each import pointing at a file that exists. The
plugin reports nothing for an import whose path does not resolve, so a violation aimed at a
missing file passes. Delete the throwaway files once each rule has been reported.

**Add every dependency with the package manager** — `npm install -D <name>`, `pnpm add -D <name>`,
`yarn add -D <name>` — never by writing a version into `package.json` by hand. The package manager
resolves the current release and writes the lockfile to match it; a version written from memory is
whatever was current when the model was trained.

**Do not set `emitDecoratorMetadata`.** Nothing here needs it, and enabling it lets a forgotten
`@inject` on a class-typed parameter resolve on some toolchains and not others — a portability bug
that the explicit-token rule exists to make impossible. No metadata plugin is needed on any target
for the same reason.

On the **Next.js topology**, add `next.config.ts`, the `app/` tree with at least one
`app/api/**/route.ts`, and the container module described in ADR-TS-01. Wire the `QueryClient` and
any Zustand provider as per-request instances from the start — retrofitting that after the fact means
auditing every store for cross-request leakage.

The **runnable skeleton** tier adds the component folders with their `index.ts` facades and nested
Clean layers, plus one Inversify composition root per app that boots with no features in it.

The local scripts at either code tier: `update` runs the package manager's frozen install for the
lockfile the tier wrote — `npm ci`, `pnpm install --frozen-lockfile`, `yarn install --immutable`
— and `mise install` first when the project pins a runtime; `start` exits `0` with nothing to bring
up. They are two `package.json` scripts, `local:start` and `local:update`, declared as
`npm run local:start` and `npm run local:update` in the package manager's own form.

**Guard `npm ci`.** It removes `node_modules` and installs every package again on each run, and
`update` has to be cheap when nothing changed. Run it only when `package-lock.json` has changed
since the last install, with a stamp kept in `node_modules/`:

```json
"local:update": "lock=$(git hash-object package-lock.json); [ \"$lock\" = \"$(cat node_modules/.codefall-lock 2>/dev/null)\" ] || { npm ci && echo \"$lock\" > node_modules/.codefall-lock; }"
```

pnpm's and Yarn's frozen installs need no guard: each does nothing when nothing changed.

---

## Adding a new profile

Copy this file's shape. A profile is complete when it states: an **ADR prefix**, what it fits, what it
explicitly does not, its **visibility model** (which determines how much its boundary-enforcement ADR
has to do), its toolchain choices, the ADRs it supplies, an `AGENTS.md.skeleton`, and its depth notes.
It also states which of its rules are the language's and which are a library's, and the catalog
names the language and those libraries. Until all of that exists, the surface stays `planned` in
the catalog, and a surface in that language follows `reference/unsupported.md`.

**A profile's sample lint config is run before it ships.** Codefall's
`extensions/scripts/profile-lint.sh` takes the config out of the boundary-enforcement ADR, writes it
into a fixture project, and proves each rule with a deliberate import. A new profile adds a fixture
and its violations there.

**Pick a short uppercase ADR prefix** — `TS`, `GO` — and check that no existing profile has claimed
it. Numbering restarts at 01 inside each profile, so `ADR-<PREFIX>-01` is simply the first ADR this
profile supplies and nothing has to be coordinated with any other profile. Two profiles in one
project never collide, and a profile with no use for a given concern just doesn't ship that ADR —
there is no gap to explain and nothing to renumber.

Scope a profile to **one surface**, not to one kind of product. "Desktop app" is not a profile — it
is a web surface plus a native shell, and each of those is reusable on its own. Profiles that
describe products rather than surfaces duplicate each other and rot.
