# US-002: See blocked work

As a Storyline user, I want to see and trace stories blocked by external dependencies, so that I can keep track of work awaiting resolution.

## Acceptance criteria

### AC-2.1: List blocked stories separately
- Given a backlog with one or more blocked stories
- When the user runs `storyline list`
- Then blocked stories appear only in a separate section with their IDs, reasons and blocking dates, without duplication in the main list
- Given no blocked stories match the listing
- When the user runs `storyline list`
- Then no blocked section is shown
- When the user runs `storyline list -s blocked`
- Then only blocked stories are shown
- When the user filters by another status
- Then no blocked section is shown

### AC-2.2: Warn about blocked stories during validation
- Given an otherwise valid backlog containing one or more blocked stories
- When the user runs `storyline validate`
- Then it reports one warning per blocked story, identifying the story and showing its reason and the number of days since its blocking date
- And warnings are written to stderr while stdout remains unchanged
- And validation exits with code 0

### AC-2.3: Trace a blocked story by ID
- Given a blocked story with a story file
- When the user runs `storyline trace` with its ID
- Then trace reports its criterion-to-test mapping using the same coverage and exit-code rules as for other stories

### AC-2.4: Validate the location of a blocked story
- Given a blocked story with a valid story file under `storyline/active/`
- When the user validates an otherwise valid backlog
- Then the story location is accepted
- Given a blocked story whose story file is outside `storyline/active/`
- When the user validates the backlog
- Then validation fails and identifies the invalid story location

## Out of scope
- Blocking or unblocking stories; these are covered by US-001.
- Changing the default scope of `storyline trace`: without an ID or `--all`, it continues to trace only `in-progress` stories.
