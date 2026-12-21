# ADR-TS-03: Boundary Enforcement

## Status

Accepted — <date>

## Context

TypeScript has no `package-private` / `internal` visibility. So package-by-component's `index.ts`
facades (ADR-BASE-02) are conventions the compiler will not enforce — and without enforcement,
package-by-component silently degrades into "package by feature with everything public," which is the
weaker scheme. Enforcement is what makes the boundaries real. This matters *more* in an AI-assisted
workflow, where fast code generation drifts without hard guardrails.

## Decision

### Component unit

- Components are **folders within an app**, each fronted by an `index.ts` facade. Use **packages**
  only for genuinely shared / cross-app code (shared kernel, UI kit, technical infra).
  Package-per-feature is real enforcement but heavy bookkeeping — overkill.
- A shared module lives at `src/shared/<layer>/<module>/`, under the name of the layer whose import
  rules it follows, fronted by its own `index.ts`.
- `src/shared/domain/` holds a small value that several components name, made of primitives and
  ids: who a request is from, a rate. A module there follows `domain/`'s import rules, and
  `domain/` and `application/` may import it. It never holds an entity. An entity stays in the
  component that owns it.
- `src/shared/presentation/` and `src/shared/infrastructure/` hold what the outer rings share. The
  inner rings import neither.

### Tooling

- **`eslint-plugin-boundaries`** as primary — it gives **editor-time** feedback, catching a
  violation as it's written (the guardrail that matters most for AI-assisted work).
- **`dependency-cruiser`** optional, as a CI graph-level gate if ESLint rules aren't enough.
- On the **Next.js topology**, `server-only` is an optional extra: importing a module marked with it
  from a client component becomes a build error. Useful as a safety net on backend modules, but not
  what enforces the boundary here — the real server/client boundary is the HTTP call to a route
  handler, not the module graph.

### When

- Wire it in **at the project scaffold, day one.** Deferring defeats the purpose — boundaries only
  hold if enforced from the start.

### Rules to enforce

1. **Facade-only imports** — no reaching past a component's `index.ts` into its internals.
2. **Clean layer rule** — dependencies inward only: `domain` ← `application` ← `infrastructure` /
   `presentation`; no outward or sideways imports.
3. **Cross-component only via public facades.**
4. **Shared modules can't import components** (one-way).
5. **Frontend inner rings** (`domain` / `application`) can't import the UI framework or gateways
   directly. A module under `src/shared/domain/` is held to the same rule, and it is the only
   shared module the inner rings may import. Without that, `domain/` reaches the UI framework
   through a shared module that imports it, and the linter, which checks only what a file imports
   directly, reports nothing.

### The configuration

One `boundaries/dependencies` rule holds all five rules. Its default is `disallow`: an import
passes only when a policy allows it, so a layer gains no new permission when someone adds a folder
or a package. The patterns capture the component's name, so the file is written once and a new
component needs no entry.

```js
// eslint.config.mjs
import boundaries from "eslint-plugin-boundaries";
import tseslint from "typescript-eslint";

const sameComponent = { component: "{{ from.element.captured.component }}" };
const layers = ["domain", "application", "infrastructure", "presentation"];
const inner = ["domain", "application", "shared-domain"];
const outer = ["infrastructure", "presentation", "component", "shared", "root"];
// The packages the inner rings may import. Add a library's name in the change that first imports
// it. A UI framework, or a library that reaches the network or storage, never goes here.
const innerPackages = ["inversify", "zod", "date-fns", "uuid"];
const index = "index.{ts,tsx}";

export default [
  {
    files: ["src/**/*.{ts,tsx}"],
    languageOptions: { parser: tseslint.parser },
    plugins: { boundaries },
    settings: {
      "import/resolver": { typescript: { alwaysTryTypes: true } },
      "boundaries/elements": [
        { type: "shared-domain", pattern: "src/shared/domain/*" },
        { type: "shared", pattern: "src/shared/*/*" },
        { type: "domain", pattern: "src/*/domain", capture: ["component"] },
        { type: "application", pattern: "src/*/application", capture: ["component"] },
        { type: "infrastructure", pattern: "src/*/infrastructure", capture: ["component"] },
        { type: "presentation", pattern: "src/*/presentation", capture: ["component"] },
        { type: "component", pattern: "src/*", capture: ["component"] },
        { type: "root", pattern: "src" },
      ],
      "boundaries/files": [{ pattern: "**/*.{test,spec}.{ts,tsx}", category: "test" }],
    },
    rules: {
      "boundaries/dependencies": [
        "error",
        {
          default: "disallow",
          checkAllOrigins: true,
          policies: [
            // Rule 2: inward only, inside one component.
            {
              from: { element: { type: "application" } },
              allow: { to: { element: { type: "domain", captured: sameComponent } } },
            },
            {
              from: { element: { type: ["infrastructure", "presentation"] } },
              allow: {
                to: { element: { type: ["domain", "application"], captured: sameComponent } },
              },
            },
            {
              from: { element: { type: "component" } },
              allow: { to: { element: { type: layers, captured: sameComponent } } },
            },
            // Rules 1 and 3: a component is imported through its index.ts, and never by its own
            // layers.
            {
              from: { element: { type: [...layers, "component", "root"] } },
              allow: { to: { element: { type: "component", fileInternalPath: index } } },
            },
            {
              from: { element: { type: layers } },
              disallow: { to: { element: { type: "component", captured: sameComponent } } },
            },
            // Rules 4 and 5: every file may import src/shared/domain/, and only the outer rings
            // may import the other shared modules, each through its index.ts. No policy lets a
            // shared module import a component.
            { allow: { to: { element: { type: "shared-domain", fileInternalPath: index } } } },
            {
              from: { element: { type: outer } },
              allow: { to: { element: { type: "shared", fileInternalPath: index } } },
            },
            // Rule 5: the outer rings import any package. The inner rings import the packages on
            // innerPackages and no Node module. A test file imports its test runner.
            {
              from: { element: { type: outer } },
              allow: { to: { module: { origin: ["external", "core"] } } },
            },
            {
              from: { element: { type: inner } },
              allow: { to: { module: { origin: "external", source: innerPackages } } },
            },
            {
              from: { file: { categories: "test" } },
              allow: { to: { module: { origin: ["external", "core"] } } },
            },
          ],
        },
      ],
    },
  },
];
```

- **Three packages make the config run**: `eslint-plugin-boundaries` 7 or later,
  `eslint-import-resolver-typescript`, and `typescript-eslint` for the parser. The resolver reads a
  `tsconfig` path alias such as `@/orders`. Without the `import/resolver` setting the plugin takes
  an alias for a package, and `presentation/` importing `@/orders/infrastructure` passes, because
  the outer rings may import any package.
- **`checkAllOrigins` makes the rule check packages and Node's own modules.** Without it,
  `domain/` importing `react` passes.
- **A file takes the first element type whose pattern matches**, so `src/shared/domain/*` comes
  before `src/shared/*/*`, and the four layers before `src/*`. A file directly in a component's
  folder, its `index.ts` among them, is a `component`. A file directly in `src/`, such as the
  composition root, is `root`. A Next.js `src/app/` is a component with no layers.
- **The last policy that matches decides.** The policy that denies a layer its own component's
  `index.ts` comes after the policy that allows an `index.ts`. Without it, `domain/` reaches
  `infrastructure/` through the facade that re-exports it.
- **The inner rings import the packages on `innerPackages`**, and no Node module. The list starts
  with Inversify, which ADR-TS-01 puts in `application/`, and three libraries that draw nothing and
  reach nothing: `zod`, `date-fns`, and `uuid`. It is the project's own list. A change that first
  imports another library into the inner rings adds its name there, and nobody has to ask. A UI
  framework, or a library that reaches the network or storage, never goes on it, and review reads
  the list for one.
- **A shared module is imported through its `index.ts`**, as a component is. An import of a file
  deeper in the module fails `eslint`.
- **A test file imports any package**, in every layer, because it imports its test runner. A test
  file is one named `*.test.ts` or `*.spec.ts`, or the same with `.tsx`.
- **A component's DI tokens sit in its `application/`**, as `application/types.ts`, beside the
  interfaces they name (ADR-TS-01). A layer cannot import a file directly in its component's
  folder or directly in `src/`, so a `types.ts` in either place fails `eslint` at its first use.

## Consequences

- Setup + CI cost, and editor squiggles as you work — which is the point.
- Without this, the entire package-by-component choice is cosmetic.
- The lint config *is* the encoded architecture; keep it in review scope.
- A setting left out of the config fails silently: the rule reports nothing for the imports it no
  longer checks, and `eslint` exits `0`. Prove the config with deliberate imports that `eslint`
  must report: `react` from a `domain/` file, and `@/<component>/infrastructure` from a
  `presentation/` file.
- `src/shared/domain/` takes an element type of its own in the lint config, listed before the type
  for the other shared modules. `eslint-plugin-boundaries` gives a file the first type whose
  pattern matches, and a pattern for `src/shared/*/*` listed first would take every module there.
- `src/shared/domain/` can be imported from every layer, so code drifts into it. Before adding to
  it, ask whether every component would define the thing the same way.

## Related

- ADR-BASE-02 — Package-by-component (the boundaries being enforced)
- ADR-BASE-01 — Clean Architecture (the layer rule at #2)
