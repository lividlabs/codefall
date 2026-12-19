# Debt issues

A taken revision supersedes an ADR the project's code was written under. The code may now owe
something to the successor, and this verb reads no code, so it files the question instead: one
*debt issue* for each superseding ADR the run landed, on the project's own tracker, with an epic
bead beside it. Whoever takes the issue investigates. Read this at step 8, once the pull request is
open.

## Which ADRs get one

Every superseding ADR this run landed: an untouched revision, a revision that arrived with a
rename, and an amended or edited ADR the user named under the narrow exception. A missing template
taken fresh and a rename that moved no decision get none, because no code was written under an
earlier edition of either.

## The question

Propose the whole list once, beside the pull request's number: one debt issue per superseding ADR,
filed on a yes. The person may take some and leave the rest. A revision left without one is named in
the report as owed: the code written under the earlier edition has not been checked against the
successor.

Search before filing. A debt issue with the same title, open or closed, is the one to use; a rerun
after a partial run files nothing twice.

## The issue

The title names the successor: `investigate: does ADR-GO-02.2 leave technical debt?`. The body asks
one question and names three things:

```markdown
<!-- Filed by /codefall-upgrade. -->

Do the updates to this ADR create any technical debt to be addressed?

- **ADR:** [ADR-GO-02.2](../blob/main/docs/adrs/ADR-GO-02.2-boundary-enforcement.md)
- **Supersedes:** [ADR-GO-02](../blob/main/docs/adrs/ADR-GO-02-boundary-enforcement.md)
- **Landed by:** <the pull request's URL>

Read both editions and the difference between them, then the code written under the earlier one.
For each place the successor makes wrong, file a child of the epic bead that carries this issue.
When there is none, close the epic with that as its reason.
```

The links resolve once the pull request merges. Under `tracker: github`, file it on
`github.issuesRepo` from `.codefall/project.json`, with `-R` when that is not the checkout's remote:

```bash
gh issue create -R <issuesRepo> --title "investigate: does ADR-GO-02.2 leave technical debt?" \
  --body-file <issue-body>
```

Under `tracker: beads` there is no issue, and the epic below is the only copy: its description
carries the body.

## The epic and its first child

The epic is named as `../../../../.codefall/shared/triage.md` names a bead: `<prefix>-gh-<n>` with
`--external-ref gh-<n>` when an issue was filed, `<prefix>-<slug>` under `tracker: beads`. The
investigation is its first child, set in a second call because `--id` and `--parent` do not combine.

```bash
prefix=$(bd config get issue_prefix)
bd create "investigate: does ADR-GO-02.2 leave technical debt?" --id "$prefix-gh-281" \
  -t epic -p 3 --external-ref gh-281 --metadata '{"found":"upgrade"}' -d "<the issue body>"
bd create "Investigate ADR-GO-02.2 for technical debt" --id "$prefix-gh-281-investigate" \
  -t task -p 3 --metadata '{"found":"upgrade"}' -d "<the issue body>"
bd update "$prefix-gh-281-investigate" --parent "$prefix-gh-281"
bd dolt push
```

Under `tracker: beads` the epic is `"$prefix-debt-adr-go-02-2"`, the child takes `-investigate`
after it, and `--external-ref` is left out. Priority is P3 unless the person sets another.

A fix the investigation finds becomes another child of the epic, triaged per `triage.md` with a
`discovered-from` edge to the investigation. When the investigation finds none, the epic closes with
that as its reason: `bd close <epic> -r "no technical debt: <why>"`. Under `tracker: github` the
issue closes with it.

## When a tool is missing

`gh` unauthenticated: hand the person the title and body, ready to paste, file no bead, and name it
in the report as owed. `bd` missing: file the issue, and hand the person the bead commands.
