# Provenance: `.codefall/scaffold.json`

Written every time, at every depth, and committed. Machine-owned: nobody hand-edits it, and editing
it lies about history rather than changing a setting. Read at step 4.

```json
{
  "pluginVersion": "0.4.0",
  "scaffoldedAt": "2026-08-18",
  "profiles": ["typescript-react"],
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
- `profiles` — the supported profiles matched, one per surface that matched one.
- `ownStack` — one entry per surface on the project's own stack, keyed by the surface's name, with
  the stack as the person named it and the project ADRs that record it, per `unsupported.md`.
  Omitted when every surface matched a profile.
- `topology` — one entry per React surface, `spa`, `spa-api`, or `nextjs`; omitted where a profile
  has no topologies.
- `depth` — `docs-only`, `project-files`, or `runnable-skeleton`.
- `shape` and `architecture` — written by earlier releases, when scaffold chose between two
  layouts. Not written now: every project takes package-by-component. A file that holds them keeps
  them.
- `adrs` — one entry per ADR emitted, with `id`, `file` relative to the project root, `amended`, and
  `sha256`.
- `declined` — written by `codefall-upgrade`, never by this skill: one entry per missing template
  the user declined, with `id` and `date`, so later runs do not offer it again. A file that holds
  `declined` and no `adrs` belongs to a project that was never scaffolded.

## `amended` and `sha256`

`amended` is true only for an ADR the interview changed, and only this step can record it. `sha256`
catches an ADR hand-edited after scaffolding. Together they separate *untouched*, *amended during
the interview*, and *edited since*; only the first is safe for a later tool to update automatically.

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
