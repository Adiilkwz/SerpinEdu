# Contributing

## Workflow

1. Every work item has a YouTrack task (`DIP-<number>`) with an assignee, a short description, expected outcome, acceptance criteria, deadline and links (pull request, related materials).
2. Create a branch from `main` named after the task:
   `DIP-<number>-<short-description>` (e.g. `DIP-12-project-proposal`).
3. Commit with the task ID as a prefix:
   `DIP-12: Add problem statement and target users`.
4. Open a Pull Request to `main` using the PR template. The PR title starts with the task ID (`DIP-12: Write project proposal`). A draft pull request can be opened early to run the CI checks on every push.
5. Before merging, another team member reviews and approves the PR, and all CI checks pass: Backend, Frontend and API contract (see [Continuous integration](README.md#continuous-integration)).
6. Merge with **squash merge**: the PR title becomes the single commit message in `main`. Delete the branch after merging.
7. Add the PR link to the YouTrack task and close the task only when its acceptance criteria are met.

## Rules

- `main` is the reviewed baseline. Direct pushes to `main` are not allowed.
- Each team member commits from their own account with identifiable author details.
- One commit = one coherent change with a descriptive message.
- Never commit secrets or personal data. Configuration is read from environment variables; `.env.example` contains only placeholder values.
- Interview notes must be anonymized (e.g. "Respondent 1, 3rd-year student").
- Every use of a generative AI tool is recorded in [`docs/ai-usage.md`](docs/ai-usage.md) in the same pull request as its result: tool and version, purpose, document or stage, date, how the result was checked and what the team did itself.

## Submission tags

Each submission (Prob-Period-1 and every pre-defense) is marked with a Git tag. Tag names are announced by the department:

| Submission | Tag |
|---|---|
| Prob-Period-1 — approbation period | `prob-period-1` |
| Pre-defense 1 | TBD |
| Pre-defense 2 | TBD |
| Final pre-defense | TBD |

Tags are never moved or replaced.
