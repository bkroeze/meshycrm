---
title: "feat: Build local-first relationship source"
type: feat
date: 2026-06-25
origin: docs/brainstorms/2026-06-25-meshycrm-top-level-requirements.md
deepened: 2026-06-25
---

# feat: Build local-first relationship source

## Summary

Build MeshyCRM as a composable Go application with a shared domain core, local SQLite-backed source of truth, AXI-compliant CLI, Charm TUI, reviewable Markdown ingestion, permission-filtered querying, and an initial calendar projection adapter.

---

## Problem Frame

The origin requirements define MeshyCRM as a local-first relationship source of truth for solo operators whose relationship memory currently lives in Markdown notes. The implementation must turn those notes into reusable structured records without making Google Workspace, Google Calendar, or an LLM the canonical authority.

This repository is currently greenfield. `AGENTS.md` now pins Go, Charm, Just, Markdown docs, Mermaid diagrams, composability, end-to-end testing preference, and a complete CLI surface for every application feature.

---

## Requirements

**Application foundation**

- R1. The implementation must create a Go module with a maintained `Justfile` for common development, test, lint, run, and verification tasks.
- R2. The implementation must keep business behavior in composable packages that can be reused by the CLI, TUI, importers, projections, and future mesh adapters.
- R3. The CLI must expose every feature delivered by the application so agents never need to use the TUI for core workflows.

**Local source of truth**

- R4. MeshyCRM must persist people, organizations, services, notes, relationships, important dates, reminders, and provenance in a local canonical store.
- R5. MeshyCRM must preserve original Markdown note context when structured records are created from imports.
- R6. MeshyCRM must support services and local tools as contact-like records connected to authors, owners, projects, and configuration notes.

**Import and review**

- R7. Markdown import must create reviewable structured drafts before mutating canonical records.
- R8. Import review must support accepting, editing, or rejecting extracted contacts, relationships, dates, and service records.
- R9. Conflicting or uncertain extraction results must stay visible to the user instead of being silently merged.

**Agent and automation access**

- R10. The CLI must follow AXI output principles: content-first home view, compact TOON stdout, no interactive prompts, structured errors, definitive empty states, contextual help, and useful default list schemas.
- R11. Agents must be able to list, view, query, import, review, and export relationship context through non-interactive commands.
- R12. Agent-facing queries must pass through the same access policy as human-facing views.

**External surfaces**

- R13. Calendar projection must produce a portable representation of selected dates and reminders while keeping MeshyCRM canonical.
- R14. Direct Google Workspace and Google Calendar writes must stay behind adapter boundaries so they can be added without replacing the local source of truth.

**Security and mesh direction**

- R15. The local store must include data-protection boundaries for private note content, access scopes, and future at-rest encryption provider selection.
- R16. Permission filtering must be part of the initial query and export path so future mesh sharing can reuse the same policy model.

---

## Key Technical Decisions

- **Shared domain core with adapters:** Put contacts, notes, relationships, events, permissions, import drafts, and projections behind domain services used by all surfaces. This honors the composability requirement and avoids divergent CLI/TUI behavior.
- **SQLite as the local canonical store:** Use an embedded SQL store as the first source of truth because it gives local-first durability, queryability, transactions, and a single-file persistence model suited to a solo operator.
- **`database/sql` boundary over driver coupling:** Keep storage code behind repository interfaces and `database/sql` so the SQLite driver and encryption approach can be selected or changed without rewriting domain behavior.
- **Reviewable import drafts:** Treat Markdown import as a proposal workflow rather than direct mutation. This preserves narrative notes, catches uncertain extraction, and gives the user control over facts entering the source of truth.
- **AXI CLI as the primary automation surface:** Make `meshycrm` no-args output an AXI home view and put the human interface behind `meshycrm tui`. This keeps agents on structured stdout while still supporting a Charm TUI.
- **Portable calendar projection first:** Start with an iCalendar-style exporter before direct Google Calendar writes. This validates source-of-truth projection semantics without coupling the first slice to OAuth or remote API behavior.
- **Permission filtering from day one:** Apply access scopes before query and export output. Full mesh transport is deferred, but the policy shape should not be bolted on later.

---

## High-Level Technical Design

```mermaid
flowchart TB
  CLI[AXI CLI] --> APP[Application services]
  TUI[Charm TUI] --> APP
  MD[Markdown importer] --> DRAFT[Import drafts]
  DRAFT --> APP
  APP --> POLICY[Access policy]
  POLICY --> STORE[SQLite local store]
  APP --> ICAL[Calendar projection]
  APP --> FUTURE[Future mesh adapter]
```

```mermaid
flowchart TB
  N[Markdown notes] --> P[Parse and extract candidates]
  P --> D[Reviewable draft]
  D -->|accept or edit| C[Canonical records]
  D -->|reject| X[No canonical change]
  C --> Q[Permission-filtered queries]
  C --> E[Selected calendar exports]
```

---

## Output Structure

```text
.
├── Justfile
├── go.mod
├── README.md
├── docs/
│   ├── architecture.md
│   ├── cli.md
│   └── data-model.md
├── cmd/
│   └── meshycrm/
│       └── main.go
├── internal/
│   ├── app/
│   ├── cli/
│   ├── core/
│   ├── importer/
│   │   └── markdown/
│   ├── projection/
│   │   └── ical/
│   ├── query/
│   ├── storage/
│   │   └── sqlite/
│   ├── toon/
│   └── tui/
├── testdata/
│   └── markdown/
└── tests/
    └── e2e/
```

The tree is the planned starting layout. Implementation may split packages further when a boundary becomes real during execution.

---

## Implementation Units

### U1. Project scaffold and task runner

- **Goal:** Establish the Go module, command entry point, docs shell, and Just recipes that every later unit uses.
- **Requirements:** R1, R2, R3
- **Origin trace:** Supports all origin flows by establishing the shared executable and task surface.
- **Dependencies:** None
- **Files:** `go.mod`, `go.sum`, `Justfile`, `README.md`, `docs/architecture.md`, `docs/cli.md`, `docs/data-model.md`, `cmd/meshycrm/main.go`, `cmd/meshycrm/main_test.go`
- **Approach:** Create a single `meshycrm` binary with subcommands and a `tui` command rather than separate agent and human binaries. Add Just recipes for formatting, tests, e2e tests, local CLI runs, and TUI launch.
- **Patterns to follow:** Use `AGENTS.md` as the governing repo convention. Use Go module dependency tracking for external packages.
- **Test scenarios:**
  - Running the binary with no arguments returns a structured home view rather than usage-only help.
  - Running an unknown command returns a structured usage error and non-zero exit code.
  - `just --list` exposes useful project recipes without requiring readers to inspect the file.
- **Verification:** A new checkout can run the documented Just recipes and receive deterministic CLI output from the stubbed command.

### U2. Domain model and service boundaries

- **Goal:** Define the core vocabulary and service interfaces for contacts, notes, relationships, important dates, service records, permissions, import drafts, and projections.
- **Requirements:** R2, R4, R5, R6, R15, R16
- **Origin trace:** Supports origin F1, F2, F3, F4 and origin AE1, AE2, AE3, AE4, AE5.
- **Dependencies:** U1
- **Files:** `internal/core/contact.go`, `internal/core/note.go`, `internal/core/relationship.go`, `internal/core/event.go`, `internal/core/service.go`, `internal/core/permission.go`, `internal/app/services.go`, `internal/core/*_test.go`, `internal/app/*_test.go`, `docs/data-model.md`
- **Approach:** Model people, organizations, and services as contact-like records with typed relationships and provenance. Keep persistence, CLI formatting, and TUI state outside the core package.
- **Execution note:** Implement domain behavior test-first because it becomes the contract for every adapter.
- **Patterns to follow:** Prefer standard-library types for time, IDs, errors, and validation unless a well-established dependency is needed.
- **Test scenarios:**
  - A person contact can connect to an organization through teammate history and to a service through authorship or ownership.
  - A service record can carry configuration-note provenance without being treated as a separate top-level product category.
  - Important dates support birthday-like dates, follow-ups, and service renewal-like dates.
  - A private note retains source provenance and cannot be returned through a policy that lacks private scope.
- **Verification:** Domain tests demonstrate the model supports all origin actors and flows without importing storage, CLI, or TUI packages.

### U3. SQLite persistence and data-protection boundary

- **Goal:** Persist the canonical relationship record locally with migrations, transactions, repository interfaces, and an explicit privacy boundary for sensitive content.
- **Requirements:** R4, R5, R6, R12, R15, R16
- **Origin trace:** Supports origin F1, F2, F3, F4 and origin AE1, AE2, AE3, AE4, AE5.
- **Dependencies:** U2
- **Files:** `internal/storage/sqlite/store.go`, `internal/storage/sqlite/migrations.go`, `internal/storage/sqlite/schema/*.sql`, `internal/storage/sqlite/store_test.go`, `internal/storage/sqlite/migrations_test.go`, `internal/core/repository.go`, `docs/data-model.md`
- **Approach:** Use SQLite as the local store and keep the driver behind `database/sql` repository implementations. Store provenance with imported records and require private note payloads to pass through a protection provider before persistence.
- **Execution note:** Use integration tests with temporary databases because persistence behavior is feature-bearing.
- **Patterns to follow:** Use Go's database interfaces and SQLite's transactional single-file model.
- **Test scenarios:**
  - A migrated empty database can persist and reload a person, a service, a note, a relationship, and an important date.
  - A transaction that fails while creating related records rolls back the whole draft acceptance.
  - Source provenance survives reload and points back to the imported Markdown note.
  - Private fields pass through the protection boundary before storage and after retrieval.
  - Private-note acceptance fails safely when no runtime protection provider is configured.
  - Migration tests can upgrade from an empty database to the latest schema idempotently.
- **Verification:** Storage integration tests prove canonical records survive process restart and policy-sensitive payloads do not bypass the protection boundary.

### U4. Markdown import and reviewable extraction drafts

- **Goal:** Convert existing Markdown notes into reviewable structured drafts while preserving original note context.
- **Requirements:** R5, R7, R8, R9
- **Origin trace:** Supports origin F1 and origin AE1, AE2.
- **Dependencies:** U2, U3
- **Files:** `internal/importer/markdown/parser.go`, `internal/importer/markdown/extract.go`, `internal/importer/markdown/draft.go`, `internal/importer/markdown/extract_test.go`, `testdata/markdown/*.md`
- **Approach:** Parse Markdown with a standards-compliant parser and extract conservative candidates for names, service headings, dates, and relationship phrases. Save extraction results as drafts that require explicit review before canonical mutation.
- **Execution note:** Build extractor tests from realistic Markdown fixtures before connecting the importer to CLI commands.
- **Patterns to follow:** Use `goldmark` for Markdown parsing and keep heuristic extraction isolated so future external classifiers can plug in.
- **Test scenarios:**
  - Covers origin AE1. A note about an old teammate creates a draft containing a contact candidate, source note, and teammate-history relationship.
  - Covers origin AE2. A service note with a GitHub author creates service and author candidates connected by authorship.
  - Ambiguous dates are marked uncertain and do not become canonical reminders before review.
  - Rejecting a draft leaves canonical contacts unchanged while retaining the import record.
  - Editing a draft before acceptance persists the edited fact, not the raw extractor guess.
  - Private note candidates are marked as requiring the protection provider before acceptance can persist private payloads.
- **Verification:** Import fixtures produce deterministic drafts and draft acceptance is the only path that writes canonical records.

### U5. Permission-filtered query services

- **Goal:** Provide reusable query operations for contacts, relationships, notes, important dates, services, and upcoming follow-ups with access filtering applied before output.
- **Requirements:** R10, R11, R12, R16
- **Origin trace:** Supports origin F2, F4 and origin AE3, AE5.
- **Dependencies:** U2, U3, U4
- **Files:** `internal/query/query.go`, `internal/query/search.go`, `internal/query/query_test.go`, `internal/app/services.go`, `internal/app/services_test.go`
- **Approach:** Build query services over repositories rather than directly over CLI flags. Apply access scopes inside the query layer so CLI, TUI, projection, and future mesh adapters share the same filtering behavior.
- **Execution note:** Include permission-denial and redaction tests before adding CLI command wiring.
- **Patterns to follow:** Keep query result DTOs separate from persistence structs and CLI TOON formatting.
- **Test scenarios:**
  - Covers origin AE3. An agent-style query for upcoming follow-ups returns structured permitted records without raw Markdown parsing.
  - A query without private scope omits private note text while still returning allowed public relationship facts.
  - Empty query results return a definitive empty result object that downstream AXI output can render without ambiguity.
  - Service records appear in contact searches when they match relationship context.
  - Date-range queries include birthdays, follow-ups, and service renewal-like dates.
  - Covers origin AE5. A future mesh-like query scope receives public professional context and omits private source notes.
- **Verification:** Query tests prove policy filtering is enforced before adapter formatting.

### U6. AXI-compliant CLI surface

- **Goal:** Expose every delivered feature through non-interactive commands with TOON stdout, structured errors, content-first defaults, and contextual next steps.
- **Requirements:** R3, R10, R11, R12
- **Origin trace:** Supports origin F2 and origin AE3.
- **Dependencies:** U3, U4, U5
- **Files:** `internal/cli/root.go`, `internal/cli/import.go`, `internal/cli/review.go`, `internal/cli/contact.go`, `internal/cli/query.go`, `internal/cli/export.go`, `internal/toon/encode.go`, `internal/cli/*_test.go`, `internal/toon/*_test.go`, `tests/e2e/cli_test.go`, `docs/cli.md`
- **Approach:** Make `meshycrm` with no arguments show compact live workspace state and help hints. Add commands for importing Markdown, listing drafts, accepting/rejecting drafts, listing/viewing contacts, querying follow-ups, exporting calendar data, and launching the TUI.
- **Execution note:** Add e2e tests against a temporary workspace because CLI behavior is the primary agent contract.
- **Patterns to follow:** Apply AXI principles: minimal list fields, `--fields` expansion, `--full` for long content, structured stdout errors, non-interactive flags, idempotent no-op mutations, and concise help.
- **Test scenarios:**
  - No-args output includes binary identity, description, compact live state, and relevant next-step hints.
  - List commands default to small schemas and can include additional fields through `--fields`.
  - Detail commands truncate long note text and suggest `--full` only when truncation occurs.
  - Missing required flags return structured usage errors on stdout and exit code 2.
  - Accepting an already accepted draft exits 0 as an idempotent no-op.
  - Accepting a draft with private note content returns a structured provider-missing error when the protection provider is not configured.
  - Covers origin AE3. A scripted agent can import a fixture, accept a draft, query follow-ups, and read TOON output without prompts.
- **Verification:** E2E tests exercise the binary as an agent would and validate exit codes, stdout shape, and persisted state transitions.

### U7. Charm TUI for human review and browsing

- **Goal:** Provide a human TUI for reviewing imports, browsing contacts, inspecting relationships, and launching common projections without creating a separate state model.
- **Requirements:** R3, R7, R8, R9, R12
- **Origin trace:** Supports origin F1 and human-side review for origin AE1, AE2.
- **Dependencies:** U4, U5, U6
- **Files:** `internal/tui/model.go`, `internal/tui/update.go`, `internal/tui/view.go`, `internal/tui/review.go`, `internal/tui/model_test.go`, `internal/cli/tui.go`, `cmd/meshycrm/main.go`, `docs/cli.md`
- **Approach:** Implement `meshycrm tui` using Charm's Bubble Tea model/update/view shape. The TUI calls application services and stores no independent canonical data.
- **Execution note:** Test TUI state transitions through model/update tests, then cover launch wiring through CLI e2e tests.
- **Patterns to follow:** Follow Bubble Tea's stateful model, update, and view pattern, and keep stdout structured for non-TUI commands.
- **Test scenarios:**
  - A draft review screen can accept, edit, and reject draft facts through application services.
  - A contact browsing screen shows relationships and important dates for permitted records.
  - TUI quit and cancellation paths leave drafts and canonical records in a consistent state.
  - Empty draft and empty contact states render actionable copy without implying data loss or import failure.
  - Storage, query, and protection-provider errors render recoverable error states and leave draft/canonical data unchanged.
  - Launching `meshycrm tui` does not change the no-args AXI home view behavior.
- **Verification:** TUI tests prove the human review workflow shares the same domain and storage behavior as CLI review.

### U8. Calendar projection adapter

- **Goal:** Export selected dates and reminders into a portable calendar representation while MeshyCRM remains canonical.
- **Requirements:** R13, R14, R16
- **Origin trace:** Supports origin F3 and origin AE4.
- **Dependencies:** U3, U5, U6
- **Files:** `internal/projection/ical/exporter.go`, `internal/projection/ical/mapper.go`, `internal/projection/ical/exporter_test.go`, `internal/cli/export.go`, `tests/e2e/cli_test.go`, `docs/cli.md`
- **Approach:** Map permitted MeshyCRM dates and reminders to an iCalendar-style export with stable identifiers derived from local records. Keep direct Google Calendar writes out of the first adapter and document the adapter seam.
- **Execution note:** Use e2e tests that import fixtures, accept dates, and export calendar data from the CLI.
- **Patterns to follow:** Follow RFC 5545 concepts for calendar objects, events, unique identifiers, timestamps, and descriptions.
- **Test scenarios:**
  - Covers origin AE4. A birthday accepted from a Markdown note exports as a selected calendar item while MeshyCRM remains canonical.
  - Private notes are not included in exported descriptions unless the projection policy allows them.
  - Re-exporting the same local date produces the same stable calendar identifier.
  - Empty export windows produce a definitive empty-state response instead of an empty file with ambiguous success.
  - Export tests validate the presence of required calendar object and event fields for supported records.
- **Verification:** Calendar export tests prove selected dates can leave MeshyCRM without making the external calendar authoritative.

---

## Acceptance Examples

- AE1. Given a Markdown note about an old teammate, when the user imports and accepts a draft, then MeshyCRM stores the contact, original note provenance, and teammate-history relationship.
- AE2. Given a local service note with configuration context and a GitHub author, when the user imports and accepts a draft, then MeshyCRM stores the service as a contact-like record connected to the author.
- AE3. Given an agent queries upcoming follow-ups through the CLI, when matching records exist, then the CLI returns compact TOON with only permitted context.
- AE4. Given the user projects birthdays to a calendar export, when selected dates exist, then the export includes stable event identifiers and MeshyCRM remains canonical.
- AE5. Given a future mesh adapter calls the query layer with limited scope, when private notes exist, then permission filtering omits disallowed private source data.

---

## Scope Boundaries

### Deferred for later

- Direct Google Workspace and Google Calendar API writes, OAuth consent, and remote sync reconciliation.
- Mesh-to-mesh transport, peer discovery, and cross-instance conflict resolution.
- Team CRM collaboration, shared sales pipelines, team assignment, and multi-user admin roles.
- Automated enrichment from third-party services beyond user-approved imports or local automation hooks.
- Full-text encrypted search beyond the first local storage protection boundary.

### Outside this product's identity

- MeshyCRM is not an LLM chat interface for relationship questions.
- MeshyCRM is not a cloud-first CRM where the hosted service owns the primary record.
- MeshyCRM is not a generic note app that leaves all relationship structure implicit.

### Deferred to Follow-Up Work

- Session-start agent hooks and an installable skill can follow once the CLI home view is stable.
- Direct Google projection adapters can follow after the iCalendar adapter proves selection, identity, and permission semantics.
- Mesh sharing can follow after local permission-filtered query output is exercised by agents and projections.

---

## Alternative Approaches Considered

- **Markdown or JSON as the canonical store:** Rejected because the origin problem is repeated inefficient parsing and weak queryability.
- **Direct Google Calendar first:** Rejected because it would make remote API behavior part of the first source-of-truth proof before local projection semantics are stable.
- **Separate CLI and TUI backends:** Rejected because it would create parity risk between the agent surface and human review surface.
- **Mesh transport in the first slice:** Rejected because local permission-filtered query behavior must be proven before another instance can rely on it.

---

## System-Wide Impact

- **Data lifecycle:** Markdown notes become provenance-bearing canonical records only after review, which makes import drafts a permanent lifecycle concept.
- **Agent parity:** Every user-visible feature must have a CLI path because AXI is the primary agent surface.
- **Privacy boundary:** Query and projection behavior must go through access policy before formatting, TUI rendering, or export.
- **Future mesh readiness:** The first local policy model should be reusable by future peer-sharing adapters.

---

## Risks & Dependencies

- **Markdown ambiguity:** Existing notes may not follow predictable formats. Mitigation: extraction produces reviewable drafts and fixture-backed tests rather than canonical mutations.
- **Data protection:** The first provider uses `MESHYCRM_PROTECTION_PASSPHRASE` for protected private payloads and private lookup keys. Mitigation: private payload writes fail safely when no provider is configured, and list views redact private values when they can avoid revealing protected content.
- **AXI output drift:** Agents depend on structured stdout and exit codes. Mitigation: CLI e2e tests treat TOON output, errors, empty states, and idempotent no-ops as contracts.
- **TUI/CLI divergence:** Human review and agent workflows can drift if they own separate behavior. Mitigation: both surfaces call the same application services.
- **Calendar semantics:** Recurring dates, all-day events, and stable identifiers can create projection bugs. Mitigation: projection tests use RFC-shaped fixtures and verify stable local identifiers.
- **SQLite migration safety:** Local user data should survive schema evolution. Mitigation: migration tests cover empty databases, current schemas, and idempotent upgrades.

---

## Implementation-Time Decisions

- The Go module path is `github.com/bkroeze/meshycrm`.
- SQLite uses the pure-Go `modernc.org/sqlite` driver behind the repository interface.
- The first protection provider is passphrase-based and configured with `MESHYCRM_PROTECTION_PASSPHRASE`, with optional `.meshycrm/env` loading for local runs.
- Markdown extraction starts with conservative line hints (`name:`, `service:`, `private:`, `teammate at:`, `github author:`, `owner:`) and explicit `YYYY-MM-DD` dates; ambiguous dates remain uncertain draft candidates.
- Calendar projection emits stable iCalendar events with UID, DTSTAMP, all-day DTSTART, SUMMARY, and DESCRIPTION. Private provenance is omitted from descriptions unless private scope and a protection provider allow reveal.

---

## Documentation / Operational Notes

- Update `README.md` with the product shape, local-first data posture, CLI examples, TUI launch, and Just recipes.
- Keep `docs/cli.md` as the CLI contract for humans and agents.
- Keep `docs/data-model.md` synchronized with domain vocabulary and storage concepts.
- Keep `docs/architecture.md` focused on source-of-truth, adapter, and permission boundaries.

---

## Sources / Research

- Origin requirements: `docs/brainstorms/2026-06-25-meshycrm-top-level-requirements.md`
- Project constraints: `AGENTS.md`
- Original product seed: `IDEA.md`
- AXI guidance: https://github.com/kunchenguid/axi
- TOON specification: https://toonformat.dev/reference/spec
- Go module dependency management: https://go.dev/doc/modules/managing-dependencies
- Go testing conventions: https://go.dev/doc/tutorial/add-a-test
- Bubble Tea documentation: https://github.com/charmbracelet/bubbletea
- goldmark Markdown parser: https://github.com/yuin/goldmark
- SQLite local storage characteristics: https://www.sqlite.org/about.html
- iCalendar standard: https://www.rfc-editor.org/rfc/rfc5545
