# Depth, and the boundary-enforcement obligation

Which depth is the default, and what each one emits. Read at step 3 for the default and at step 5
for the rest.

## The default follows the target

One question decides it: **is there a project here already, with source or build files of its own?**

- **No**: docs + project files. An empty directory, or one that does not exist yet, is this case.
- **Yes**: docs only. The person is adopting the stance on a project that exists. Name the project
  you found, by a file or two that shows it, before writing.

A runnable skeleton is never the default. The person asks for it, or picks it when the depth
question is asked. They may pick any of the three, whatever the target holds.

**Source or build files** are code, a package manifest or lockfile, a build, lint, or test
configuration, a compose file, and a CI workflow for the project's code.

These are not, and a directory that holds nothing else holds no project:

- What `codefall project create` commits: `README.md` and a `.gitignore` that names no stack.
- What `codefall project init` writes: `.codefall/`, the harness directories with their skills and
  hook definitions (`.claude/`, `.agents/`, `.codex/`, `.opencode/`), `AGENTS.md`, `CLAUDE.md`,
  `.ignore`, `.gitattributes`, `.beads/`, and the testing root, `test.dir` in
  `.codefall/project.json`, while it holds no test code.
- Documents: `docs/visions/` from `codefall-envision`, mockups, notes, and a licence.

Decide a file this leaves out from the question, and say which way it went. When the person names
the target in the same batch as the depth, look in it once they answer, and take the default from
what it holds unless they picked a depth.

The default is the same for every surface, whichever of the catalog's four cases it fell in. A
surface on the project's own stack gets its project files from the person's answers, per
`unsupported.md`.

## The three depths

**Docs only.** The decision layer, nothing else.

**Docs + project files.** The root scaffolding a project needs before any real code: manifest, build
config, linter **including the boundary rules**, formatter, test runner, and CI that runs all of it.

**Runnable skeleton.** The component folders from the interview, each with its facade and nested
`domain/` `application/` `infrastructure/` `presentation/`, plus one composition root per app that
starts the app end to end with no features in it. An interview that named no component leaves no
component folder: the first is made when its first feature is built.

The concrete file list for both code tiers is the profile's business — see its **Depth notes**.
Follow the profile rather than reaching for what you would reflexively pick for the language. A
surface matched by its language alone adds or leaves out files per `library.md`.

Both code tiers also write the project's local-environment scripts, `start` and `update`, and
declare them under `local` in `.codefall/project.json` when that file exists. The profile's depth
notes say what `update` does for the language. `start` exits `0` with nothing to bring up, unless
the profile's depth notes give it a service to start, and until a task adds one.

Both code tiers also set up the *test harness*, the runner for the project's test cases, on each
surface that has one in this version. It is separate from the unit test runner in the list above.
Playwright runs the cases of a browser front end, an Electron shell, or a Node HTTP API, and
`go test` those of a Go surface. React Native, Tauri, and Flutter have no runner yet. It is part of
the tier, so nothing is asked about it. One kind of surface is the exception: in a language
codefall has no profile for, a surface gets a runner only when the person named it as a tool.

The procedure for both is `codefall-equip`'s, in its followers reference. Docs only writes neither.

## The boundary-enforcement obligation

Every profile's boundary-enforcement ADR says the same thing: it is wired **at the project scaffold,
day one**. Docs-only output cannot satisfy that. When emitting docs only, say so plainly in the
report and name it as the first task the user owes the project.

The boundary config is the encoded architecture. Whenever you write it, it enforces all five rules:

1. facade-only imports;
2. inward-only layers;
3. cross-component via facades only;
4. shared modules cannot import components;
5. inner rings cannot touch the UI framework or gateways, and import no shared module but
   `shared/domain/`.

How much tooling that takes is the profile's call, because it depends on the language's visibility
model. Read the profile rather than assuming a language with real visibility needs nothing.
