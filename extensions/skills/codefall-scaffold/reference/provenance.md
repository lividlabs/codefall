# Provenance: `.codefall/scaffold.json`

Written every time, at every depth, and committed. Machine-owned: nobody hand-edits it, and editing
it lies about history rather than changing a setting. Read at step 4.

```json
{
  "pluginVersion": "0.4.0",
  "scaffoldedAt": "2026-08-18",
  "profiles": ["typescript-react"],
  "languageRules": {
    "plugin": { "profile": "typescript-react", "library": "NodeBB 4.x", "adrs": ["ADR-004"] },
    "odds": { "profile": "typescript-react" }
  },
  "ownStack": {
    "api": { "stack": "Python 3.13, FastAPI", "adrs": ["ADR-001", "ADR-002", "ADR-003"] }
  },
  "decisions": {
    "topology": { "typescript-react": "nextjs" },
    "depth": "docs-only"
  },
  "adrs": [
    { "id": "ADR-BASE-01", "file": "docs/adrs/ADR-BASE-01-clean-architecture.md",
      "amended": false, "sha256": "…" }
  ]
}
```

## Fields

- `pluginVersion` — the codefall version that scaffolded the project. Read it from
  `.codefall/manifest.json`, which `codefall project init` writes: the `version` under the harness
  this session runs in. Write `unknown` only when that file is missing or holds no version. Do not
  guess it.
- `profiles` — the supported profiles matched, one per surface that matched one, whole or by its
  language alone.
- `languageRules` — one entry per surface that takes a profile's language rules alone, keyed by
  the surface's name, per `library.md`: one built on a host or a rendering library the profile has
  no notes for, and one that is itself a library. `profile` names the profile, which `profiles`
  lists too. `library` is the library the surface is built on, as the person named it, with the
  version the findings hold for. `adrs` lists the project ADRs that record the library. A surface
  that is itself a library has neither `library` nor `adrs`. A surface of a kind its profile
  covers is never listed here, whatever it calls. Omitted when no surface is matched this way.
- `ownStack` — one entry per surface on the project's own stack, keyed by the surface's name, with
  the stack as the person named it and the project ADRs that record it, per `unsupported.md`.
  Omitted when no surface is on its own stack.
- `topology` — one entry per React surface, `spa`, `spa-api`, or `nextjs`; omitted where a profile
  has no topologies.
- `depth` — `docs-only`, `project-files`, or `runnable-skeleton`.
- `shape` and `architecture` — written by earlier releases, when scaffold chose between two
  layouts. Not written now: every project takes package-by-component. A file that holds them keeps
  them.
- `adrs` — one entry per ADR emitted, with `id`, `file` relative to the project root, `amended`, and
  `sha256`.
- `declined` — one entry per template the person declined, with `id` and `date`, so that
  `codefall-upgrade` does not offer it again until it is run with `adopt`. `codefall-upgrade`
  writes it. This skill writes an entry in one case: a profile's language ADR that the person
  confirmed leaving out and that no surface in the project takes, such as dependency injection
  on a surface that is itself a library and reaches no outside system, per `library.md`. A file that holds `declined` and
  no `adrs` belongs to a project that was never scaffolded.

## `amended` and `sha256`

`amended` is true only for an ADR the interview changed, and only this step can record it. `sha256`
catches an ADR hand-edited after scaffolding. Together they separate *untouched*, *amended during
the interview*, and *edited since*; only the first is safe for a later tool to update automatically.

A project ADR this version writes, `ADR-NNN`, is listed under `adrs` like any other, with
`amended` false. No template stands behind one, so `codefall-upgrade` never compares or
supersedes it. An inherited ADR this version writes carries a prefix, `ADR-BASE-` or a profile's.
A project scaffolded by 0.2.x holds inherited ADRs under plain numbers, such as
`ADR-003-dependency-injection.md`, and `codefall-upgrade`'s lineage is what tells those from a
project's own. `languageRules` and `ownStack` say which surface a project ADR records, where one
of them lists it.

**Never invent a hash.** Compute it with `shasum -a 256 <file>` after the file is written.

## The decision log lines

`docs/decision-log.md` opens `Locked` with one line — "scaffolded with codefall `<version>` on
`<date>`" — so provenance is visible to someone reading docs. `scaffold.json` stays authoritative;
that line is for humans.

After a run without a vision, `Open` gets one more entry, which holds the person's description:

```markdown
- Scaffolded without a vision on 2026-08-18. Surfaces taken from this description: "a todo app my
  family can share, in React, with a Go API"
```

Quote what they typed, whole and unedited, however long it is. When they described the project
before being asked, quote that. `codefall-specify` offers this description as the start of the
project's first spec, so a summary would lose what the person said. Do not ask for more to fill it.
