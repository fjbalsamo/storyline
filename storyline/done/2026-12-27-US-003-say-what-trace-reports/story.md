# US-003: Say what trace reports

As a Storyline user, I want `storyline trace` to say that it reports which criteria have tests, not whether they are met, so that I don't take a full count as proof that the story works.

## Acceptance criteria

### AC-3.1: The count says what it counts
- Given a story with four criteria, all referenced by tests
- When the user runs `storyline trace` with its ID
- Then the last line is `4/4 criteria have tests (trace does not run them)`
- Given a story where a criterion has no tests
- When the user runs `storyline trace` with its ID
- Then the count uses the same wording, with the number of criteria that have tests
- And the lines of each criterion, the error and the exit codes are the same as before

### AC-3.2: The help explains the check mark
- Given a user who does not know what ✓ means
- When the user runs `storyline trace --help`
- Then the help says that trace does not run the tests, and that ✓ means that a criterion has tests, not that they pass or that the criterion is met
- And the short description of the command says that tests reference a criterion, not that they prove it

### AC-3.3: The documents say the same
- Given the README and the `AGENTS.md` that `storyline init` generates
- When the user reads what they say about `storyline trace`
- Then they describe it as showing which tests reference each criterion
- And the README shows the new count in its example and explains what ✓ means

## Out of scope
- Running the tests or reading their results.
- Changing which tests trace finds, or its exit codes.
- Renaming anything inside the code.
