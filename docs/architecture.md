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

Private draft payloads and private note payloads must pass through a protection provider before persistence. The first runtime provider uses `MESHYCRM_PROTECTION_PASSPHRASE`; if it is absent, private import or note acceptance fails safely.

Direct Google Calendar, Google Workspace writes, and mesh transport remain adapter seams outside the first slice.
