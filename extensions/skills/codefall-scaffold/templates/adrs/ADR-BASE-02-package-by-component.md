# ADR-BASE-02: Package-by-Component

## Status

Accepted — <date>

## Context

Clean Architecture's rings (ADR-BASE-01) are conceptual, not a directory layout — so we still need to
choose how code is organized at the top level.

Simon Brown's "The Missing Chapter" (in *Clean Architecture*) evaluates four schemes: **package by
layer**, **package by feature**, **ports and adapters**, and **package by component**. Package-by-
layer and package-by-feature are the weaker two (they don't enforce boundaries — code can bypass a
layer or reach into a feature's internals). The two sound ones are **ports-and-adapters** and
**package-by-component**. Uncle Bob's *Screaming Architecture* adds the guiding principle: the top
level should reflect the **domain**, not the framework or the layers.

This baseline chooses **package-by-component** for every project, with one capability or with
several.

## Decision

### Organize by component (capability), not by layer

- **Top-level = capabilities** (components), each a folder that bundles its own Clean layers
  (`domain/` `application/` `infrastructure/` `presentation/`) *inside* it.
- Each component exposes **one public API via a facade**; everything else is internal. The facade is
  whatever the language gives you — an `index.ts` barrel in TypeScript, a module with `internal` /
  `pub(crate)` / lowercase-unexported members elsewhere. The surface profile's **boundary-enforcement**
  ADR names it.
- Cross-cutting technical capabilities live in a **library of small, focused shared modules** (each
  with its own facade) — not duplicated per component, and **not** dumped into one god "kernel."
- The top level *screams* the domain (`orders/`, `billing/`, …), not the framework.

### Per surface

- Applies to backend and frontend alike. On a **frontend**, a "component" is a **feature module** —
  not a UI/React component (name collision). The shared UI / design system is its own package.
- On a frontend, the Clean inner rings still hold (framework-agnostic domain + use cases); the UI
  framework and gateways are the outer edge (see the profile's frontend-state ADR, where it has one).

### One capability, or none named yet

- **A product with one capability is one component.** Nobody can tell that a second capability will
  never be added. With one layout for every project, a second capability is a new folder beside the
  first. With a second layout for small projects, it is a move of every file.
- **A capability nobody can name yet gets no folder.** The project starts with no component, and the
  first is made when its first feature is built.
- **Ports-and-adapters is not used here**, for a cohesive domain or for boundaries nobody knows yet.
  It organizes code as a framework-free core with adapters around it, and says nothing about where
  a second capability goes.

**Not having a service-extraction goal is not a reason to choose another layout.** The payoff here
is encapsulation, not deployment: without an enforced boundary, package-by-component degrades into
package-by-feature with everything public, and that degradation is just as bad in a CLI that will
never be split as in a platform that will. A tool with three separable capabilities and no intention
of ever deploying them apart still gets a screaming domain, per-capability facades, local reasoning,
and a contained blast radius. Extraction readiness (ADR-BASE-03) is what becomes moot when nothing
will ever be extracted — the layout does not.

## Consequences

- The structure screams the domain, and component boundaries double as extraction (microservice)
  seams — but only if ADR-BASE-03's rules hold. Clean imports alone do not make a component
  extractable.
- It asks you to commit to capability boundaries — **start coarse and split** as the domain
  clarifies; re-slicing an existing boundary is the expensive case.
- Cross-component workflows go through facades / app-layer coordination rather than reaching across.
- **Enforcement is mandatory** (the profile's boundary-enforcement ADR): without it,
  package-by-component silently degrades into
  package-by-feature with everything public.

## Related

- ADR-BASE-01 — Clean Architecture (the layers that nest inside each component)
- ADR-BASE-03 — Extraction readiness (what makes the extraction-seam claim above true)
- The matched profile's **boundary-enforcement** ADR (what makes the facades real)
- Simon Brown, "The Missing Chapter"; R. C. Martin, "Screaming Architecture"
