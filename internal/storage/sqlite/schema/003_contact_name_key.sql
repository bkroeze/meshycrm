ALTER TABLE contacts ADD COLUMN name_key TEXT NOT NULL DEFAULT '';

UPDATE contacts SET name_key = lower(name) WHERE name_key = '';

CREATE UNIQUE INDEX IF NOT EXISTS idx_contacts_name_key_access ON contacts(name_key, access);
