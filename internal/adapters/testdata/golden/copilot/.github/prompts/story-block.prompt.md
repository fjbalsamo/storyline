---
description: "Mark an in-progress story blocked by an external dependency"
argument-hint: "[story-id] --reason [reason]"
agent: agent
---

Request: ${input:args:[story-id] --reason [reason]}

Identify the story ID and the reason from the request. If either is missing or the reason is empty, ask the user for it; do not invent a reason.

Run `storyline block <ID> --reason "<reason>"` with the supplied ID and reason. Pass the reason as a single shell argument, correctly quoted or escaped for the shell, including any quotes or other special characters it contains. Show the result and stop. Do not edit the backlog or story files by hand.

If a `storyline` command fails, show its error to the user and stop. Never work around it by editing `storyline/backlog.yaml` or moving story folders by hand.
