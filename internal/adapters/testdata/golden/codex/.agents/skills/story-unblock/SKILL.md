---
name: story-unblock
description: "Resume a story blocked by an external dependency"
---

Request: the story id or text the user provided

Identify the story ID from the request. If it is missing, ask the user for it.

Run `storyline unblock <ID>` with the supplied ID. Show the result and stop. Do not edit the backlog or story files by hand.

If a `storyline` command fails, show its error to the user and stop. Never work around it by editing `storyline/backlog.yaml` or moving story folders by hand.
