CREATE TABLE IF NOT EXISTS contacts (
  id TEXT PRIMARY KEY,
  kind TEXT NOT NULL,
  name TEXT NOT NULL,
  summary TEXT NOT NULL DEFAULT '',
  access TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_contacts_name_access ON contacts(lower(name), access);

CREATE TABLE IF NOT EXISTS notes (
  id TEXT PRIMARY KEY,
  contact_id TEXT NOT NULL REFERENCES contacts(id) ON DELETE CASCADE,
  title TEXT NOT NULL DEFAULT '',
  body TEXT NOT NULL DEFAULT '',
  private INTEGER NOT NULL DEFAULT 0,
  access TEXT NOT NULL,
  source_type TEXT NOT NULL DEFAULT '',
  source_path TEXT NOT NULL DEFAULT '',
  source_anchor TEXT NOT NULL DEFAULT '',
  source_excerpt TEXT NOT NULL DEFAULT '',
  imported_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_notes_contact_created ON notes(contact_id, created_at);

CREATE TABLE IF NOT EXISTS relationships (
  id TEXT PRIMARY KEY,
  from_contact_id TEXT NOT NULL REFERENCES contacts(id) ON DELETE CASCADE,
  to_contact_id TEXT NOT NULL REFERENCES contacts(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,
  summary TEXT NOT NULL DEFAULT '',
  access TEXT NOT NULL,
  source_type TEXT NOT NULL DEFAULT '',
  source_path TEXT NOT NULL DEFAULT '',
  source_anchor TEXT NOT NULL DEFAULT '',
  source_excerpt TEXT NOT NULL DEFAULT '',
  imported_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_relationships_from ON relationships(from_contact_id);
CREATE INDEX IF NOT EXISTS idx_relationships_to ON relationships(to_contact_id);

CREATE TABLE IF NOT EXISTS important_dates (
  id TEXT PRIMARY KEY,
  contact_id TEXT NOT NULL REFERENCES contacts(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,
  label TEXT NOT NULL DEFAULT '',
  date_value TEXT NOT NULL,
  recurs_annually INTEGER NOT NULL DEFAULT 0,
  access TEXT NOT NULL,
  private_context INTEGER NOT NULL DEFAULT 0,
  context_note_title TEXT NOT NULL DEFAULT '',
  source_type TEXT NOT NULL DEFAULT '',
  source_path TEXT NOT NULL DEFAULT '',
  source_anchor TEXT NOT NULL DEFAULT '',
  source_excerpt TEXT NOT NULL DEFAULT '',
  imported_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_important_dates_contact ON important_dates(contact_id);
CREATE INDEX IF NOT EXISTS idx_important_dates_date ON important_dates(date_value);

CREATE TABLE IF NOT EXISTS drafts (
  id TEXT PRIMARY KEY,
  source_path TEXT NOT NULL,
  source_title TEXT NOT NULL DEFAULT '',
  raw_markdown TEXT NOT NULL DEFAULT '',
  private INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL,
  candidates_json TEXT NOT NULL DEFAULT '[]',
  candidate_count INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_drafts_status ON drafts(status);
