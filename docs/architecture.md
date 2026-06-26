# Architecture

MeshyCRM is a composable Go application with a shared domain core and adapter surfaces.

```mermaid
flowchart TB
  CLI[AXI CLI] --> APP[Application services]
  TUI[Charm TUI] --> APP
  MD[Markdown importer] --> DRAFT[Review drafts]
  DRAFT --> APP
  APP --> REPO[Repository interfaces]
  QUERY[Query services] --> REPO
  QUERY --> POLICY[Access policy]
  POLICY --> STORE[SQLite store]
  QUERY --> ICAL[iCalendar projection]
```

The SQLite database is canonical. Markdown imports create drafts only; accepting a draft is the path that writes contacts, notes, relationships, and dates. Accepted record IDs are derived from the source fact, so accepting the same Markdown again updates the same canonical facts instead of multiplying duplicates. The query layer applies access policy before CLI, TUI, calendar export, or future mesh adapters see data.

Private draft payloads, private notes, private contact fields, private relationship summaries, date context metadata, and private provenance fields must pass through a protection provider before persistence. Private contact lookup keys are keyed by the same provider so private-derived facts do not leak through stable public digests. The first runtime provider uses `MESHYCRM_PROTECTION_PASSPHRASE`; if it is absent, private import or private canonical writes fail safely, and list views that can avoid revealing private payloads redact them instead.

Direct Google Calendar, Google Workspace writes, and mesh transport remain adapter seams outside the first slice.
