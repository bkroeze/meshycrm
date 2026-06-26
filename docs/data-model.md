# Data Model

MeshyCRM models relationship context around contact-like records:

- `Contact`: a person, organization, service, project, vendor, or team.
- `Note`: narrative source context attached to a contact, with provenance back to Markdown and optional private protection.
- `Relationship`: typed edges such as teammate history, authorship, ownership, reference, collaboration, and service ownership.
- `ImportantDate`: birthdays, follow-ups, anniversaries, and renewal-like reminders.
- `ImportDraft`: reviewable structured candidates extracted from Markdown.
- `Policy`: access scopes (`public`, `professional`, `private`) applied before output.

Services are contacts with service kind, so local tools and systems can connect to authors, owners, projects, and configuration notes through the same relationship model as people and organizations.

Imported records retain `Provenance` fields: source type, path, anchor, excerpt, and import timestamp. This preserves original Markdown context while making accepted facts queryable. Import draft raw Markdown and candidate JSON are protected together when any candidate or document is private, and accepted notes, relationships, and dates use stable IDs from the source fact so repeat imports are idempotent at the canonical store boundary.
