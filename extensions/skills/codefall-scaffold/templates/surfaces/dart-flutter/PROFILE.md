# Surface profile: dart-flutter

**Status:** supported.
**ADR prefix:** `DART` — this profile's ADRs are `ADR-DART-01` upward.

Flutter apps, on mobile, desktop, and the web. Covers the app as one surface whatever it talks to.

## Fits when

- A Flutter app on iOS or Android, **or**
- A Flutter app on macOS, Windows, or Linux, **or**
- A Flutter web build of either, shipped from the same package.

The app does not care what is on the other end of its gateways. Per ADR-BASE-01 a gateway is "an
interface to any external system" — an HTTP API, a platform channel, a local database, and a
WebSocket are all the same shape to a use case. A Flutter app that renders and calls an API is this
profile; so is one that decides, validates, and reconciles offline. The second needs the seam step
in `SKILL.md`, because then the domain lives on both sides.

### Platform code

Kotlin, Swift, C++, or Dart FFI under `android/`, `ios/`, `macos/`, `windows/`, and `linux/` that
is stock boilerplate plus a few channels wrapping OS APIs — the camera, secure storage,
notifications, a file dialog — is **gateway implementation**, and the app is entirely this profile.
The channel's Dart side lives in the `infrastructure/` ring of the component that needs it, behind
an interface its `application/` layer owns. A use case never imports `MethodChannel`.

Platform code that carries **real domain logic** — heavy compute, a native SDK with rules of its
own, security-sensitive work kept out of Dart — is a second surface, and its profile
(`kotlin-native`, `swift-native`) is planned, not supported. The project stops there, per the stack
question in `SKILL.md`. The test is *where domain logic lives*, and it is a question for the user:
a fresh `flutter create` ships every platform directory with code in it.

## Does not fit

Non-Flutter Dart, as a whole. A Dart server, a Dart CLI, or a package with no Flutter dependency is
a different surface with a different presentation ring. It takes this profile's language rules
alone, and *The language's rules, and the libraries'* below says how little that is.

Platform code that holds domain logic, as above.

## Visibility model

Dart has **library-private names and nothing else**. An identifier that starts with `_` is private
to its library; everything else is public to the whole package, and there is no package-private
level. The `implementation_imports` lint guards one package's `src/` from another package, and is
silent inside a package. So, as in TypeScript, a component's facade file is a convention the
compiler will not enforce, and ADR-DART-03 is built around a linter — `import_lint` — for both the
facade rule and the layer rule. The facade half can be moved onto the compiler by making each
component its own package in a pub workspace; the profile names that as the upgrade for a
repository with several apps, not the default for one.

## Layout

```
lib/
  main.dart                      composition root: configureDependencies(), ProviderScope, runApp
  main_<env>.dart                one per extra environment, differing only in the environment name
  app/
    injection.dart               @InjectableInit, configureDependencies
    injection.config.dart        generated, committed
    router.dart                  go_router configuration, built from component facades
  components/<name>/
    <name>.dart                  the facade: `export ... show ...` and nothing else
    src/
      domain/                    entities, value objects, errors
      application/               use cases + the interfaces they need
      infrastructure/            gateway implementations: retrofit services, channels, stores
      presentation/              screens, widgets, providers, notifiers, bridge providers
  shared/                        shared modules, each a facade over its own src/, grouped by layer
    domain/<module>/             small values several components name
    presentation/<module>/       what the presentation rings share
    infrastructure/<module>/     what the infrastructure rings share
```

## Toolchain

| Concern | Choice | ADR |
| --- | --- | --- |
| Dependency injection | `get_it` registered by `injectable`; `GetIt.I` in two places only | ADR-DART-01 |
| Interface granularity | One per gateway role per **component**, not per use case | ADR-DART-01 |
| App state | Riverpod 3 — async providers, `Notifier`, generator and lint on | ADR-DART-02 |
| Navigation | go_router | ADR-DART-02 |
| Local widget state | `setState`, or `flutter_hooks` | ADR-DART-02 |
| API client | `retrofit` on `dio`; `swagger_parser` writes the service when an OpenAPI document exists; `dio` directly only where `retrofit` cannot express the call | — |
| Models | `freezed` with `json_serializable`; a primary constructor when no union, `copyWith`, or JSON is needed | — |
| Code generation | `build_runner`, one command for every generator; generated files committed | — |
| Boundary enforcement | `import_lint`, severity `error`, generated per project | ADR-DART-03 |
| Lints | `flutter_lints`, `riverpod_lint` | ADR-DART-03 |
| Formatting | `dart format` | — |
| Tests | `flutter_test`, hand-written fakes, bridge-provider overrides | ADR-DART-01 |
| End-to-end runner | none in this version; `codefall-equip` refuses the `spec` modality for Flutter | — |

The API client is a toolchain default rather than an ADR because the gateway interface already
contains it: swapping `retrofit` for a hand-written `dio` call touches one class in
`infrastructure/` and nothing inward. Chopper remains a reasonable generator on `package:http` for a
team already on it, and is not the default here because the `dio` ecosystem is several times
larger, which is what agents draw on.

**State management is the one override this profile offers.** The interview says *we will use
Riverpod for state management unless you want to override that decision now*, proposes nothing
else, and an override amends ADR-DART-02 for the project. ADR-DART-01's bridge changes shape with
it; nothing inward does.

## ADRs this profile supplies

- `adrs/ADR-DART-01-dependency-injection.md`
- `adrs/ADR-DART-02-app-state.md`
- `adrs/ADR-DART-03-boundary-enforcement.md`

Shared ADR-BASE-01 and ADR-BASE-02 come from `templates/adrs/` and apply here. **ADR-BASE-03 is
dropped**: a Flutter app is a surface that could never be split into services, which is the one
case that gate names. The skeleton carries no link to it and no extraction-readiness section.

## The language's rules, and the libraries'

This profile holds rules for one language, Dart, and notes for one library, Flutter. Most of it
is Flutter's.

**A Flutter app takes this profile whole, as before.** Nothing in this section changes what it
gets.

A Dart surface with no Flutter dependency takes the language's rules alone, per the skill's
`reference/library.md`: a server or a command-line tool, which no part of this profile covers, a
surface a host loads, and a surface that is itself a library, which Dart calls a package. The
language's rules are few:

| Part | The language's | Flutter's |
| --- | --- | --- |
| ADRs | ADR-DART-03, and ADR-DART-01 less its locator boundary | ADR-DART-02, and ADR-DART-01's locator boundary, which names a Riverpod bridge and `runApp` |
| This file | Visibility model | Platform code, the Layout as an app's, the `flutter` commands in the depth notes, `flutter_lints`, `riverpod_lint`, and `flutter_test` |
| The skeleton | Structure, Layer rules, DI less its bridge provider, Enforcement, Workflow | State, Network and models, and each `flutter` command |
| The interview | — | The state-management override |

**The depth notes give no toolchain for Dart without Flutter.** The commands that fetch packages,
analyze, and test are `flutter` commands, and the lint sets and the test runner are Flutter's.
`dart run build_runner` and `dart run import_lint` are the two that are not. Do not turn a
`flutter` command into a `dart` one from memory. Look up the manifest, the lint set, the test
runner, and the commands for a package with no Flutter dependency in Dart's own documentation, as
a library's facts are looked up, and confirm them with the person.

**ADR-DART-03 keeps its five rules.** Rule 5 takes one `inner_rings_not_<package>` rule for each
forbidden package the project depends on, so the rules for `package:flutter`, `flutter_riverpod`,
`riverpod_annotation`, and `go_router` are left out with nothing to forbid.

**A surface that is itself a library keeps the pattern and starts without the container.** The
pattern is required: a class receives its collaborators through its constructor, typed as an
`abstract interface class` declared in `application/`, and creates only plain values itself. The
skill's `reference/library.md` has the rule and its reasons. In Dart it comes to this:

- **The layout.** There is no `lib/main.dart` and no `lib/app/`. The package's entry is the
  library file under `lib/` that exports from the component facades.
- **The factory.** Each component has one top-level factory function under its
  `src/infrastructure/`, where ADR-BASE-01 lists DI wiring. ADR-DART-03's rules let
  `infrastructure/` import `application/` and `domain/`, and no rule lets `application/` import
  `infrastructure/`. The function builds the component's objects and passes each what it needs
  through its constructor, and it is the only place that names a concrete class.
- **The facade.** The component's facade file exports the factory and the types its callers
  name, with `show`, and no concrete class.
- **Tests** pass hand-written fakes to the same constructors, as ADR-DART-01's test seam has it.
- **At the start** the surface has ADR-DART-01 in `docs/adrs/`, and no `get_it`, no `injectable`,
  and no generated registration.

**When the wiring outgrows one function, take `get_it` with `injectable` inside it.** ADR-DART-01
gives the annotations and the generator. It does not give what a library needs to keep the
container hidden. Its locator is `GetIt.I`, one instance for the whole process, which the app
that imports the library may be using too. Look up in `get_it`'s own documentation how a package
keeps an instance of its own, or ask the person, before taking the container. The factory's
signature does not change, and the facade exports nothing of `get_it`.

**In the skeleton**, a surface with no Flutter dependency changes these lines:

| Section | Line | What happens to it |
| --- | --- | --- |
| Applicable ADRs | The ADR-DART-02 link | Deleted |
| Structure | "App wiring under `lib/app/`", naming `injection.dart`, `router.dart`, and `lib/main.dart` | Deleted on a surface that is itself a library, and replaced by its entry file. Rewritten without `router.dart` otherwise |
| Layer rules | The packages `domain/` and `application/` may not import | Rewritten to name only the forbidden packages the project depends on |
| Layer rules | "Widgets and notifiers are thin" | Deleted |
| DI | The bridge provider, and the line about notifier and widget tests | Deleted: both are Flutter's |
| DI | On a surface that is itself a library, the bullets that name `get_it`, `injectable`, and `GetIt.I` | Replaced by the three bullets below. The bullets on constructor injection, naming, and tests with fakes stay |
| State; Network and models | Both sections | Deleted |
| Enforcement; Workflow | Each `flutter` command | Rewritten with the command that was looked up |
| Gotchas | On a surface that is itself a library, the `GetIt.I` note | Deleted until the surface takes `get_it` |

```markdown
- A class never creates its collaborators. It receives them through its constructor, typed as
  interfaces. It may create a plain value itself: a date, an amount, an error.
- Each component is wired by one hand-written factory function under its `src/infrastructure/`,
  exported by its facade. Nothing else names a concrete class.
- No container yet. Take `get_it` with `injectable`, as ADR-DART-01 gives them, once the wiring
  outgrows one function. Build it inside the factory and keep it behind the facade.
```

None of this was run in Dart. It is written from ADR-DART-01 and ADR-DART-03.

Not run: no Dart surface has been scaffolded without Flutter. `import_lint` was run with the
Flutter SDK only, and whether it runs under the Dart SDK alone is not known. Whether the project
files tier passes its commands on a package with no source has not been run either, with Flutter
or without. `flutter test` is the command to check first: a test runner that finds no test is
what failed in TypeScript and in Go.

## Depth notes

Beyond docs, this profile's **project files** tier owes: `pubspec.yaml`, `analysis_options.yaml`
carrying `flutter_lints`, `riverpod_lint`, and the generated `import_lint` rules (ADR-DART-03),
`build.yaml` when a generator needs options, and CI running `flutter pub get`,
`dart run build_runner build --delete-conflicting-outputs` followed by `git diff --exit-code`,
`flutter analyze`, `dart run import_lint`, and `flutter test`.

**Add this stack's entries to `.gitignore`.** `codefall project create` writes that file for no
stack in particular. Append the ones `flutter create` writes for its own projects: `.dart_tool/`,
`build/`, `coverage/`, `.flutter-plugins-dependencies`, `.pub-cache/`, and `.pub/`.

**Add every dependency with the package manager** — `flutter pub add <name>`,
`flutter pub add --dev <name>` — never by writing a version into `pubspec.yaml` by hand. The
package manager resolves the current release and writes the lockfile to match it; a version written
from memory is whatever was current when the model was trained. The toolchain needs the current
stable Flutter: `import_lint` wants Dart 3.10 or later and primary constructors arrived in 3.13.

**`analysis_options.yaml` is generated, not copied.** The facade rules name each component, so the
file cannot exist until the component names and the package name are known. Emit the wildcarded
layer rules, one `inner_rings_not_<package>` rule per package rule 5 forbids, and one facade rule
per component; ADR-DART-03 has the shape. Write `from` as one pattern and `except` as a list on
every rule: `import_lint` stops with an error on any other form.

The local scripts at either code tier: `update` runs `flutter pub get` and then the `build_runner`
command above, and `mise install` first when the project pins a toolchain; `start` exits `0` with
nothing to bring up. They are two scripts under `tool/`, `tool/local-update.sh` and
`tool/local-start.sh`, declared by those paths.

The **runnable skeleton** tier adds `lib/main.dart` and `lib/app/` wiring the composition root end
to end with no features in it — `configureDependencies`, a `ProviderScope`, a go_router with one
route — plus each component directory with its facade file and the four nested layer folders.

Verify the boundary rules the way step 6 requires, and note that this profile's rules fail in one
place: a deliberate cross-component reach-around and a deliberate outward layer import must **each**
fail `dart run import_lint` while `flutter analyze` is otherwise clean. Check both, because a rule
whose `target` glob matches nothing reports nothing and exits `0`. Prove the shared half of the
inner rules from a throwaway module under `lib/shared/domain/` that imports `package:flutter`.
Resolve one use case from the container in a smoke test as well: a binding left out of the graph
fails at first resolution and nowhere earlier.