# Progress Tracker

Current state of the project. Read at the start of a task. Update at the end.

## Update rules

- Record what changed in the project, not what you did while working.
- Add an entry only for a task that is complete and passes all checks in `ai-workflow-rules.md`.
- One line per task, max 100 characters. State the outcome a user or developer now has.
- Edit only entries for your current task. Do not reword, reorder, or remove others' entries.
- Do not record: files read, commands run, attempts, debugging steps, reasoning, or file lists. Git holds those.
- Keep to the limits in each section. When Done exceeds 15 rows, delete the oldest.

| Write | Do not write |
|---|---|
| `Added password reset by email link` | `Read auth module, tried two approaches, fixed lint, ran tests` |
| `Fixed duplicate invoices on retry` | `Updated invoice.ts, retry.ts and 3 test files` |

## Now

Max 3. One owner each.

| Task | Owner | Ref |
|---|---|---|
| {task} | {name or agent} | {#issue} |

## Next

Max 5, in priority order. Humans set this list.

1. {task} ({#issue})

## Blocked

| Task | Blocked by | Needs |
|---|---|---|
| {task} | {cause} | {decision or action, and from whom} |

## Known issues

Confirmed defects not yet fixed. Max 10.

| Issue | Impact | Ref |
|---|---|---|
| `TestLegacyImport` fails where `python3` is the Windows Store stub | Windows developers running `go test ./...` | none |

## Done

Newest first. Max 15.

| Date | Change | Ref |
|---|---|---|
| 2026-12-24 | Clarifying agents wait for complete project information; workers see the owner's request | none |
| 2026-12-23 | The office CTO can be saved with SBX or Docker as its environment | none |
| 2026-12-23 | Review text is cleaned of HTML markup before it is stored or sent to an agent | none |
| 2026-12-23 | Activity logs a pull request line only when its state, decision or checks change | none |
| 2026-12-23 | Publishing accepts ssh:// GitHub origins, including SSH over port 443 | none |
| 2026-12-23 | The owner's own review comments on a pull request start a revision | none |
| 2026-12-23 | Review loop records what it sent, so each comment reaches the agent once and late comments are not lost | none |
| 2026-12-23 | Office CTO: one read-only agent that briefs the lead of every chosen project | none |
| 2026-12-23 | Optional technical spec written by the lead with each plan, published as a draft pull request | none |
| 2026-12-22 | Add a ready-made tech team of 14 agents to any project in one step | none |
| 2026-12-22 | Clarify first: an agent asks with recommendations and cannot edit until the owner answers | none |
| 2026-12-22 | Context files over 8 KiB are reported as cut to the agent and in Projects | none |
| 2026-12-22 | Agents keep every earlier answer and review comment on a task | none |
| 2026-12-22 | Optional GitHub issue for each task of an accepted plan, closed by the task's pull request | none |
| 2026-12-22 | Office-wide instructions for every agent and an office-wide review workflow | none |
