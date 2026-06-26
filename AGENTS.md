# Agents instructions

- Do not consider development cost when making technical decisions.
- When designing solutions, prefer composability over monolithic design.
- If the standard library can do it, use it.
- If a well-established library can do it, use it.
- Prefer end-to-end testing over unit testing.
- Build a well-maintained and up-to-date Justfile with helpful task definitions.
- Keep the cli up to date with all features of the application.
- if you see an error or missing test during a step, fix it immediately.
- Prefer markdown for output formatting and docs, use Mermaid for diagrams.

# Project invariants

- Private Markdown and import draft content is sensitive before acceptance. Keep private draft raw Markdown and candidates protected at rest, and never persist private-derived facts as non-private records.
- Agent-facing CLI suggestions must preserve the active database and scope context so follow-up commands keep operating on the same local source of truth.

# Stack

- Just - use "just" for task execution.
- Golang - use Go for backend development.
- Charm - for TUI development.
