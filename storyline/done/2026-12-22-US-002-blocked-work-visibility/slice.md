# Slice: US-002

## Layers touched
- UI: `storyline list` output and `storyline validate` warnings.
- API: CLI listing, validation and trace behavior; story location checks.
- Data: existing `blocked_reason`, `blocked_date` and story path in version 1 backlogs; no schema changes.

## Design
Render blocked stories in a separate list section with ID, reason and date, without repeating them in the main list. Apply existing status, ref and all filters before splitting the rows; omit the section when no blocked rows match. Preserve backlog priority within each section and the next-story marker for eligible stories.

After successful backlog, story and config validation, write one warning per blocked story to stderr with its ID, reason and days since `blocked_date`; preserve the existing success messages on stdout and return success. Calculate elapsed calendar days using the current local date and the stored date, injecting a now func() time.Time clock for deterministic tests. Keep validation errors as failures.

Trace by ID already ignores status; add a CLI-level regression test for a blocked story and the existing coverage/exit-code behavior. Leave trace without arguments scoped to in-progress stories. Require blocked stories to use `storyline/active/`, matching ready and in-progress stories. Document the list and warning behavior in README.

## Not doing (yet)
- Changing block/unblock behavior, backlog version or schema.
- Changing the default scope of trace.
