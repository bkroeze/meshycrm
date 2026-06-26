# MeshyCRM

MeshyCRM is a local-first relationship source of truth for people, organizations, services, notes, important dates, and agent-accessible relationship context.

It keeps SQLite as the canonical local store, turns Markdown into reviewable drafts before mutating canonical records, filters all query and export output through access policy, and exposes the full feature set through an AXI-shaped CLI. The Charm TUI is a human review and browsing surface over the same application services.

## Quick Start

```sh
just test
just run
just run import markdown --file testdata/markdown/teammate.md
just run drafts list
```

By default the CLI stores data in `.meshycrm/meshycrm.sqlite`. Set `MESHYCRM_DB` or pass `--db <path>` to use another store. Set `MESHYCRM_SCOPE` or pass `--scope public,professional[,private]` to choose an access policy. Private Markdown import and private note acceptance require `MESHYCRM_PROTECTION_PASSPHRASE`; without it, private content fails before drafts or canonical records are written. The passphrase may come from the process environment or from `.meshycrm/env`.

## CLI Shape

The CLI is the primary automation surface:

```text
meshycrm
meshycrm import markdown --file <path>
meshycrm drafts list
meshycrm draft view <id> [--full]
meshycrm draft accept <id> [--name <edited-name>]
meshycrm draft reject <id>
meshycrm contacts list [--query <text>] [--fields id,name,kind]
meshycrm contacts view <id> [--full]
meshycrm query follow-ups --from YYYY-MM-DD --to YYYY-MM-DD
meshycrm query search --q <text>
meshycrm export calendar --from YYYY-MM-DD --to YYYY-MM-DD [--output calendar.ics]
meshycrm tui
```

Stdout uses compact TOON-shaped output for data, confirmations, and structured errors. Commands never prompt interactively; missing required inputs return structured usage errors on stdout.

## Development

```sh
just --list
just fmt
just test
just e2e
just lint
just verify
```
