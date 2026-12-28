# Blocked work

### AC-1.1: Block and unblock a story

`storyline block <ID> --reason "<reason>"` blocks an `in-progress` story and records its non-empty reason and date in the backlog. It leaves tasks, commits and traces intact. Other statuses and missing or empty reasons are rejected. `storyline unblock <ID>` returns a blocked story to `in-progress` and removes its reason and date without confirmation, even when other stories are in progress. Unblocking any other status is rejected.

### AC-1.2: Skip blocked stories by default

Blocked stories remain open but are skipped by the next-story marker and by the default selection for apply, verify and done.

### AC-1.3: Guard verification and closure

A blocked story must be unblocked before verification or closure. `storyline done` rejects blocked stories even with `--force`.

### AC-1.4: Restrict status transitions

Use block and unblock to enter and leave `blocked`; `storyline status` cannot set `blocked` or resume a blocked story. It can discard a blocked story, clearing the blocking reason and date before any subsequent transition to `todo`.

### AC-1.5: Validate version 1 backlogs

Version 1 backlogs without blocking metadata remain valid without migration. A blocked story requires a story path, a non-empty blocking reason and a valid blocking date; stories in other statuses cannot carry blocking metadata.

### AC-2.1: List blocked stories separately

`storyline list` displays matching blocked stories only in a separate section with their IDs, blocking dates, reasons and story text. The section is omitted when no blocked stories match. `-s blocked` shows only blocked stories; a different status filter excludes the section.

### AC-2.2: Warn about blocked stories during validation

For an otherwise valid backlog, `storyline validate` writes one warning per blocked story to stderr, with the story ID, reason and elapsed calendar days. The normal stdout remains unchanged and validation exits successfully.

### AC-2.3: Trace a blocked story by ID

`storyline trace <ID>` reports which tests reference each criterion of a blocked story, using the same rules and exit codes as for other stories. Without an ID or `--all`, trace selects only in-progress stories.

### AC-2.4: Validate the location of a blocked story

A blocked story's file must be under `storyline/active/`. Validation rejects a blocked story whose file is elsewhere.
