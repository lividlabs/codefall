# Debt issues

This file says how this verb files a *debt issue*, an issue that asks whether a new ADR leaves
technical debt in the project's code, and the epic it files beside each one. Read it at step 8, once
the pull request is open.

When the user takes a revised ADR, this verb writes a new ADR that supersedes the old one. The
project's code follows the old ADR, so it may now be out of step with the new one. This verb reads no
code. A debt issue hands that check to whoever takes the issue.

## Which ADRs get one

This verb offers a debt issue for every new ADR the run wrote to supersede an old one. Three items
produce such an ADR: an untouched revision, a revision that arrived with a rename, and an amended or
edited ADR the user named under the narrow exception. A missing template gets no debt issue, and
neither does a rename that changed no decision. No code was written under an earlier edition of
either.

## The question

This verb asks once, after it names the pull request. The question lists one debt issue for each new
ADR, and this verb files the ones the user takes. The closing report names each new ADR the user
left without one, as owed: nobody has checked the code against it.

Before it files, this verb looks for a debt issue with the same title, open or closed. Under
`tracker: github` it searches the issues and the graph. Under `tracker: beads` it searches the graph
alone. A debt issue it finds is the one to use, so a second run after a partial one files nothing
twice.

## The issue

The title names the new ADR: `investigate: does ADR-GO-02.2 leave technical debt?`. The body asks
one question and names the new ADR, the old ADR it supersedes, and the pull request that adds the
new one:

```markdown
<!-- Filed by /codefall-upgrade. -->

Do the updates to this ADR create any technical debt to be addressed?

- **ADR:** [ADR-GO-02.2](../blob/main/docs/adrs/ADR-GO-02.2-boundary-enforcement.md)
- **Supersedes:** [ADR-GO-02](../blob/main/docs/adrs/ADR-GO-02-boundary-enforcement.md)
- **Added by:** <the pull request's URL>

Read both ADRs and the difference between them, then the code that follows the old one. File each
fix the code needs as a child of the epic that carries this issue. When the code needs none, close
the epic and say so in the reason.
```

The links resolve once the pull request merges. Under `tracker: github`, this verb files the issue
on the repository that `github.issuesRepo` in `.codefall/project.json` names. It passes `-R` when
that repository is not the checkout's remote:

```bash
gh issue create -R <issuesRepo> --title "investigate: does ADR-GO-02.2 leave technical debt?" \
  --body-file <issue-body>
```

Under `tracker: beads` this verb files no issue. The epic is the only copy, and its description
carries the body.

## The epic and the investigation

This verb files an epic beside each debt issue, and files the investigation as the epic's first
child. The epic takes the ID every bead with a tracker issue takes, `<prefix>-gh-<n>`, and
`--external-ref gh-<n>`. The investigation takes the
epic's ID with `-investigate` after it. `bd create` will not take `--id` and `--parent` together, so
a second call sets the parent:

```bash
prefix=$(bd config get issue_prefix)
bd create "investigate: does ADR-GO-02.2 leave technical debt?" --id "$prefix-gh-281" \
  -t epic -p 3 --external-ref gh-281 --metadata '{"found":"upgrade"}' -d "<the issue body>"
bd create "Investigate ADR-GO-02.2 for technical debt" --id "$prefix-gh-281-investigate" \
  -t task -p 3 --metadata '{"found":"upgrade"}' -d "<the issue body>"
bd update "$prefix-gh-281-investigate" --parent "$prefix-gh-281"
bd dolt push
```

Under `tracker: beads` the epic's ID is `"$prefix-debt-adr-go-02-2"`, the new ADR's identifier in
lower case with its dot as a hyphen, and the command leaves out `--external-ref`. Both beads start
at P3, and the user may set another priority.

Whoever takes the investigation files each fix the code needs as another child of the epic. Each fix
is triaged per `.codefall/shared/triage.md` and carries a `discovered-from` edge to the investigation. When the code
needs no fix, they close the epic with `bd close <epic> -r "no technical debt: <why>"`, and under
`tracker: github` they close the issue too.

## When a tool is missing

When `gh` is not signed in, this verb gives the user the title and the body, ready to paste, and
files no bead, because the bead's ID needs the issue's number. The report names that debt issue as
owed.

When `bd` is missing, this verb files the issue and gives the user the bead commands.
