# Where the run starts

Read at step 2. It says how to read what the person typed after the command, how to list the specs a
vision proposes and nobody has written, how a project's first spec starts from what `scaffold` wrote
down, and what to do when the interview shows the vision is wrong.

## Contents

- Reading the argument
- Listing the specs a vision proposes
- When there is no list to show
- A project's first spec
- When the interview shows the vision is wrong

## Reading the argument

| They typed | Do |
| --- | --- |
| A vision: `VISION-002`, its file name, or its path | Read it, say "I am working from VISION-002, shared lists", and skip the opening question. The two sections below say what to ask instead |
| A description: `add CSV export` | It is the answer to the opening question. Do not ask it again. Then offer a vision, as below |
| A vision and a description | Work from the vision, and take the description as what to build from it |
| A spec: `SPEC-003` | This is an existing spec. Go to **Other modes** in `SKILL.md` |
| Nothing | Read the live visions in `docs/visions/`, not `archive/`, before you ask anything. Work from one that lists unwritten specs; with several, show one list grouped by vision. When none does, go to **When there is no list to show** |

When no vision has the identifier they typed, say so, name the live ones, and ask which they meant.
When it is in `archive/`, say so and offer the vision its `Replaced by` line names, if it has one.

**Offering a vision for a description.** When a live vision looks like the frame for what they
described, offer it once:

> VISION-002 covers the auditing rework and looks like the frame for this. Want me to work from it?

On a yes, compare the description with the specs the vision proposes. When it matches one, say which
and go on; the person has already picked.

## Listing the specs a vision proposes

A vision may list the specs it expects, often under a **Proposed specs** heading. The vision
template has no such section, so take the list from wherever the vision holds it, under whatever
heading.

1. **Find the specs already written from this vision.** Take the identifiers on the vision's
   `Related` line, and every document in `docs/specs/` whose `Vision:` line names this vision.
   Either one is enough.
2. **Match each to an entry in the list** by its title and requirements. A `Draft` spec counts as
   written. When you cannot tell whether a spec covers an entry, keep the entry and name the spec
   beside it.
3. **Show the entries with no spec, in the vision's order**, and let the person pick one:

   > I am working from VISION-001. Three of its six proposed specs are not written yet:
   >
   > 1. Import a unit roster
   > 2. Save a battle and reopen it
   > 3. Compare two results
   >
   > Which one is this session for? You can also name something that is not on the list.

   Show every entry. When the question tool holds fewer options than the list has, print the list
   and take a number.

The entry they pick is the answer to the opening question. It names the feature and settles nothing
else, so step 5 interviews as it would for a description of one sentence.

## When there is no list to show

- **They named a vision that describes one feature.** That feature is what to build. Say what you
  take it to be, in one sentence, and go on.
- **They named a vision that describes several features and lists no specs.** Ask about the vision
  instead of asking from nothing: "Which part of VISION-002 would you like to specify first? Or I
  can make a suggestion."
- **Every proposed spec is written.** Say so, then ask the opening question.
- **They named no vision, and no live vision lists unwritten specs.** In a project with no spec yet,
  start from what `scaffold` wrote down, per **A project's first spec**. Otherwise ask the opening
  question, and treat the reply as a description: offer a vision that frames it, as above.

**When they ask for a suggestion**, offer one or two features, each with a sentence that says why.
Draw them from the visions, the README, the tracker, and the code. The person picks one or names
their own.

## A project's first spec

While `docs/specs/` and its `archive/` hold no spec, read two places in `docs/decision-log.md` before
you ask the opening question:

- **`Open`**, for the entry that begins "Scaffolded without a vision". It quotes how the person
  described the project to `scaffold`.
- **`Parking lot`**, for product detail they mentioned then and `scaffold` did not act on.

Offer what you find, in their words and each thing once, and let them confirm or correct it:

> When you scaffolded this project you described it as "a todo app my family can share, in React,
> with a Go API". You also mentioned that finished items should disappear after a week. Shall I start
> from that, or has it changed?

Their reply is the answer to the opening question; do not ask it again. Treat it as a description,
and offer a vision that frames it, as above. When it covers several features, ask which one this
spec is for. When they name something else, that is the description.

Offer whichever of the two places holds something. An entry from an earlier release records the
missing vision and quotes nothing. When neither place has product detail, or the project has no
decision log, ask the opening question. Leave the log as it is: it records what was said at the time.

## When the interview shows the vision is wrong

Do not change the vision's `Status`; `codefall-implement` records that work has started.

- **A `Draft` or `Ready` vision** is amended on this run's branch. The amendment is shown at step 11
  and committed at step 14. When the change is bigger than text, run `codefall-envision` here, on
  this branch, under the step 11 confirmation.
- **An `Active` vision** is frozen. Say so.
