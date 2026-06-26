# Data Model

MeshyCRM models relationship context around contact-like records:

- `Contact`: a person, organization, service, project, vendor, or team.
- `Note`: narrative source context attached to a contact, with provenance back to Markdown and optional private protection.
- `Relationship`: typed edges such as teammate history, authorship, ownership, reference, collaboration, and service ownership.
- `ImportantDate`: birthdays, follow-ups, anniversaries, and renewal-like reminders.
- `ImportDraft`: reviewable structured candidates extracted from Markdown, including uncertain candidates that are visible during review but skipped by acceptance.
- `Policy`: access scopes (`public`, `professional`, `private`) applied before output.

Services are contacts with service kind, so local tools and systems can connect to authors, owners, projects, and configuration notes through the same relationship model as people and organizations.

Imported records retain `Provenance` fields: source type, path, anchor, excerpt, and import timestamp. This preserves original Markdown context while making accepted facts queryable. Import draft raw Markdown and candidate JSON are protected together when any candidate or document is private, and accepted notes, relationships, and dates use stable IDs from the source fact so repeat imports are idempotent at the canonical store boundary.

The Markdown extractor recognizes simple source hints: `name:` for person notes, `service:` or `Service:` headings for service contacts, `private: true|yes|private` for private drafts, `teammate at:` for organization relationships, `github author:` and `owner:` for service relationships, and explicit `YYYY-MM-DD` dates. Birthday and anniversary dates recur annually, renewal dates are service-style reminders, and ambiguous date phrases become uncertain draft candidates rather than canonical records.

Private content is protected at the field boundary, not just at the file boundary. Private contacts protect name and summary, private notes protect title, body, and provenance, private relationships protect summaries and provenance, private dates protect source context, and private contact name lookup uses a passphrase-derived lookup key.
