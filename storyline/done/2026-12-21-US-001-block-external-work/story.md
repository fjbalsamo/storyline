# US-001: Block work on an external dependency

As a Storyline user, I want to mark a story as blocked by an external dependency and unblock it when the dependency is resolved, so that I can continue other work without losing track of the unfinished story.

## Acceptance criteria

### AC-1.1: Block and unblock a story
- Given a story is `in-progress`
- When the user blocks it with a non-empty reason
- Then its status becomes `blocked` and its reason and blocking date are recorded in the backlog
- And its tasks, commits and traces remain unchanged
- When the reason is missing or empty, or the story is not `in-progress`
- Then the block command fails without changing the backlog and explains the applicable requirement
- Given a blocked story, regardless of whether other stories are `in-progress`
- When the user unblocks it
- Then its status becomes `in-progress`, its blocking reason and date are removed, and no confirmation is required
- Given a story that is not `blocked`
- When the user attempts to unblock it
- Then the command fails without changing the backlog

### AC-1.2: Skip blocked stories by default
- Given a blocked story and other eligible stories
- When the user runs apply, verify or done without a story ID
- Then the blocked story is skipped when selecting a story by default

### AC-1.3: Guard verification and closure
- Given a blocked story
- When the user attempts to verify or close it
- Then the operation is refused until the story is unblocked, including closure with `--force`

### AC-1.4: Restrict status transitions
- Given a story in any status
- When the user attempts to move it to `blocked` using `storyline status`
- Then the command fails without changing the backlog; blocking uses the dedicated block command
- Given a blocked story
- When the user attempts to change its status using `storyline status`
- Then only the transition to `discarded` is allowed; unblocking uses the dedicated unblock command
- When the blocked story is discarded
- Then its blocking reason and date are removed, so they are not retained if it later returns to `todo`

### AC-1.5: Validate version 1 backlogs
- Given a version 1 backlog with no blocked stories
- When the updated Storyline loads and validates it
- Then it succeeds without changing the backlog or requiring migration
- Given a version 1 backlog containing a blocked story
- When the blocked story has a story path, a non-empty blocking reason and a blocking date
- Then the backlog validates if it is otherwise valid
- When a blocked story lacks a reason or date, or a story that is not blocked has a blocking reason or date
- Then validation fails

## Out of scope
- Blocking individual tasks or changing their completion state.
- Limiting the number of stories that can be `in-progress`.
- Listing, validation warnings and tracing for blocked stories; these are covered by US-002.
