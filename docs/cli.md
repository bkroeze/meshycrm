# CLI Contract

`meshycrm` is AXI-shaped for agent use.

- No arguments show live workspace state, not usage-only help.
- Stdout contains TOON-shaped data, confirmations, empty states, and structured errors.
- Stderr is reserved for diagnostics.
- Commands do not prompt. Required values are supplied by flags or arguments.
- Usage errors exit `2`; operational errors exit `1`; success and idempotent no-ops exit `0`.
- Default list schemas stay compact and can be expanded with `--fields` where supported.
- Contextual help includes the active `--db` and `--scope` values so suggested commands keep using the same workspace.
- `meshycrm tui` is the explicit human interactive surface; `meshycrm tui --once` renders it non-interactively for automation checks.

## Commands

```text
meshycrm [--db <path>] [--scope public,professional[,private]]
meshycrm import markdown --file <path>
meshycrm drafts list [--status pending|accepted|rejected]
meshycrm draft view <id> [--full]
meshycrm draft accept <id> [--name <edited-name>]
meshycrm draft reject <id>
meshycrm contacts list [--query <text>] [--fields id,name,kind,summary,access]
meshycrm contacts view <id> [--full]
meshycrm query follow-ups|upcoming --from YYYY-MM-DD --to YYYY-MM-DD
meshycrm query search --q <text>
meshycrm export calendar|ical --from YYYY-MM-DD --to YYYY-MM-DD [--output path.ics]
meshycrm tui [--once]
```

Private Markdown drafts and private notes require `MESHYCRM_PROTECTION_PASSPHRASE` before import, draft viewing, or acceptance. The passphrase can be supplied by the process environment or by `.meshycrm/env` in `KEY=value` form. `MESHYCRM_SCOPE` can set the default scope when `--scope` is omitted. The default scope is `public,professional`; add `private` to include private records. Without a provider, private contact list rows are redacted and private draft list rows keep only non-sensitive counts, while commands that must reveal private protected payloads return a structured provider error. Private contact lookup keys are derived from the same protection secret, so private name de-duplication also requires the provider.

Markdown import recognizes simple frontmatter-like lines and list items: `name:`, `service:`, `private: true|yes|private`, `teammate at:`, `github author:`, `owner:`, and explicit `YYYY-MM-DD` dates. Birthday and anniversary lines recur annually, renewal lines become renewal reminders, and ambiguous date phrases are marked uncertain.

`query follow-ups` returns `id`, `contact_id`, `contact`, `kind`, `date`, and `label` so agents can chain directly into `contacts view <contact_id>`.

`draft accept` returns `uncertain_skipped` when accepted drafts still contain uncertain candidates that were not promoted to canonical records.

`export calendar` writes an iCalendar document to stdout as `calendar.content` and also writes it to `--output` when supplied. Private date provenance is omitted from event descriptions unless the active scope includes `private` and protected payloads can be revealed.
