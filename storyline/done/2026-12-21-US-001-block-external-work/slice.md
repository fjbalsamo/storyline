# Slice: US-001

## Layers touched
- UI: Storyline CLI output and assistant command templates.
- API: block and unblock commands, backlog transitions, closure guards and validation.
- Data: version 1 backlog status and blocking metadata; JSON schema.

## Design
Add `blocked` and optional reason and date fields to the backlog model and schema. Validate that blocked stories have a valid story path, a non-empty reason and a date, and that other statuses carry neither blocking field. Keep version 1 and accept existing backlogs unchanged.

Provide `storyline block <ID> --reason <reason>` and `storyline unblock <ID>` and matching assistant commands. Block only from `in-progress`; unblock only from `blocked`, restore `in-progress` and clear the metadata. Reject invalid inputs without saving. Preserve story files and task state. Enforce the status transition rules in the shared transition and command paths, including clearing metadata when discarding a blocked story. Ensure closing a blocked story fails even with `--force`.

Test the existing default selection in the apply, verify and done templates; add an explicit verification guard to verify.md and test the existing done guard, including --force. Cover the command behavior and each criterion with meaningful tests, including schema and validation boundaries. Register the new assistant commands in all adapters and regenerate golden files once, after all template changes. Document the new commands and the requirement for all collaborators to update before using blocked work in README; release notes will be written in the GitHub release.

## Not doing (yet)
- Blocked-story listing, warnings and trace visibility (US-002).
- Task-level blocks or a WIP limit.
- Backlog migration or a version bump.
