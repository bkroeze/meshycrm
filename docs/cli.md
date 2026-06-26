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
meshycrm query follow-ups --from YYYY-MM-DD --to YYYY-MM-DD
meshycrm query search --q <text>
meshycrm export calendar --from YYYY-MM-DD --to YYYY-MM-DD [--output path.ics]
meshycrm tui [--once]
```

Private Markdown drafts and private notes require `MESHYCRM_PROTECTION_PASSPHRASE` before import, review, or acceptance. The passphrase can be supplied by the process environment or by `.meshycrm/env` in `KEY=value` form. `MESHYCRM_SCOPE` can set the default scope when `--scope` is omitted. Query and export paths omit private content unless `--scope` includes `private` and the provider can reveal it. Private contact lookup keys are derived from the same protection secret, so private name de-duplication also requires the provider.

`query follow-ups` returns `id`, `contact_id`, `contact`, `kind`, `date`, and `label` so agents can chain directly into `contacts view <contact_id>`.

`draft accept` returns `uncertain_skipped` when accepted drafts still contain uncertain candidates that were not promoted to canonical records.
