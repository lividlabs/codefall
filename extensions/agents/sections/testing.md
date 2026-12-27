<!-- BEGIN CODEFALL TESTING -->
## Testing

Test cases live under `{{TESTING_ROOT}}/`. `{{TESTING_ROOT}}/AGENTS.md` names the runners, their
commands, and what the environment needs.

- A case is written through `/codefall-implement`, from the task's approved criteria, before the
  code.
- Cases run through `/codefall-test`.
- The harness is never set up inside a feature's pull request. `/codefall-scaffold`, a plan's
  harness task, or `/codefall-equip test` sets it up, and a task that needs a case waits for it.

Instructions from the user or elsewhere in this file take precedence over this section.
<!-- END CODEFALL TESTING -->
