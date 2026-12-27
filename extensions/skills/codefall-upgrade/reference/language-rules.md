# A surface matched by its language alone

What this verb does for a surface that takes a profile's language rules and not the profile
whole. Read at step 4, when `scaffold.json` holds `languageRules`, and at adoption, when step 2
finds a surface in a language a profile has that the profile does not cover.

## Which surfaces these are

`codefall-scaffold`'s catalog decides, and this verb applies it without a rule of its own. A
surface of a kind its profile covers takes the profile whole: a service, an API, a worker, a
command-line tool, a React front end, a Flutter app, whatever it calls. Two kinds take the
language's rules alone:

- A surface that a host loads or a library renders, when the profile has no notes for it: a
  plugin for a host program, a front end in Vue.
- A surface that is itself a library: nothing starts it, and other code imports it.

In a provenanced project, `languageRules` lists them. At adoption, detect each from the
repository and confirm it with the person, as step 2 confirms every surface: a `package.json`
with `vue` in it and no `react` is not a React front end.

## The applicable set

Such a surface takes:

- The stack-agnostic templates, by `codefall-scaffold`'s gates. A plugin, and a surface that is
  itself a library, can never be split into services, so each skips ADR-BASE-03.
- The ADRs its `PROFILE.md` calls the language's, in the section *The language's rules, and the
  libraries'*.
- The ADR of a library the profile names, only where the surface uses that library, by the
  profile's own gate: ADR-GO-04 where it answers HTTP. ADR-TS-02 is React's, and no surface here
  is rendered by React, so it is never offered for one.

One more gate applies, and it is `codefall-scaffold`'s: **a surface that is itself a library, and
reaches no outside system, skips its profile's dependency-injection ADR.** A provenanced project
answers it already, because scaffold recorded that ADR under `declined`. At adoption, ask it with
the other gates, once. On the person's word that the surface reaches no database, network, file
system, or clock, leave the ADR out of the offer and record it under `declined`, per
`declined.md`.

## Writing `scaffold.json` at adoption

Where step 6 writes the file fresh, record each such surface under `languageRules`, keyed by its
name, with `profile` naming the profile, which `profiles` lists too. Add `library`, as the person
named it, for a surface built on a host or a rendering library. Leave `adrs` out: this verb does
not look a library up and writes no ADR for one. Without the entry, the next run reads the
surface as a whole-profile match and offers it the library's ADRs.

Say in the report that the library has no ADR, and that writing one is the person's: this verb
moves documents and reads no code, so it cannot say how the library's files sit under the stance.
