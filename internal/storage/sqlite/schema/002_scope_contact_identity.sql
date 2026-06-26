DROP INDEX IF EXISTS idx_contacts_name;

CREATE UNIQUE INDEX IF NOT EXISTS idx_contacts_name_access ON contacts(lower(name), access);
